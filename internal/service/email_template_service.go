package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"text/template"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/container"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/courier/internal/infra/repository"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"gorm.io/gorm"
)

type EmailTemplateService interface {
	CreateTemplate(ctx context.Context, body *dto.SaveEmailTemplateBody) (*model.EmailTemplate, error)
	GetTemplate(ctx context.Context, id string) (*model.EmailTemplate, error)
	ListTemplates(ctx context.Context, filter repository.EmailTemplateFilter, page, pageSize int) ([]*model.EmailTemplate, int64, error)
	EditTemplate(ctx context.Context, id string, body *dto.EditEmailTemplateBody) (*model.EmailTemplate, error)
	ActivateTemplate(ctx context.Context, id string) (*model.EmailTemplate, error)
	DeactivateTemplate(ctx context.Context, id string) (*model.EmailTemplate, error)
	DeleteTemplate(ctx context.Context, id string) error
	PreviewTemplate(ctx context.Context, body *dto.PreviewEmailTemplateBody) (*dto.EmailTemplatePreview, error)
	// RenderSubjectContent compiles both template sources and executes them
	// against params. A missing variable is an error (missingkey=error), so a
	// bad render can never silently produce "<no value>" emails.
	RenderSubjectContent(ctx context.Context, subjectTemplate, contentTemplate string, params map[string]any) (string, string, error)
}

type emailTemplateServiceImpl struct {
	container container.Container
}

func NewEmailTemplateService(c container.Container) EmailTemplateService {
	return &emailTemplateServiceImpl{container: c}
}

func (s *emailTemplateServiceImpl) CreateTemplate(ctx context.Context, body *dto.SaveEmailTemplateBody) (*model.EmailTemplate, error) {
	if err := compileCheck(body.SubjectTemplate, body.ContentTemplate); err != nil {
		return nil, verrors.BadRequestError("template compile check failed: " + err.Error())
	}
	tpl := &model.EmailTemplate{
		Name:            body.Name,
		Description:     body.Description,
		AppCode:         body.AppCode,
		SubjectTemplate: body.SubjectTemplate,
		ContentTemplate: body.ContentTemplate,
		TemplateType:    enum.TemplateType(body.TemplateType),
		Status:          enum.TemplateStatusDraft,
		Note:            body.Note,
	}
	applyTemplateDefaults(tpl)
	if err := s.container.GetRepository().GetEmailTemplateRepo().Create(ctx, tpl); err != nil {
		return nil, mapTemplateRepoError(err, body.Name)
	}
	return tpl, nil
}

func (s *emailTemplateServiceImpl) GetTemplate(ctx context.Context, id string) (*model.EmailTemplate, error) {
	tpl, err := s.container.GetRepository().GetEmailTemplateRepo().GetById(ctx, id)
	if err != nil {
		return nil, mapNotFoundError(err, "email template %s not found", id)
	}
	return tpl, nil
}

func (s *emailTemplateServiceImpl) ListTemplates(ctx context.Context, filter repository.EmailTemplateFilter, page, pageSize int) ([]*model.EmailTemplate, int64, error) {
	limit, offset := pageToLimitOffset(page, pageSize)
	repo := s.container.GetRepository().GetEmailTemplateRepo()
	records, err := repo.List(ctx, filter, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	total, err := repo.Count(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return records, total, nil
}

func (s *emailTemplateServiceImpl) EditTemplate(ctx context.Context, id string, body *dto.EditEmailTemplateBody) (*model.EmailTemplate, error) {
	if err := compileCheck(body.SubjectTemplate, body.ContentTemplate); err != nil {
		return nil, verrors.BadRequestError("template compile check failed: " + err.Error())
	}
	repo := s.container.GetRepository().GetEmailTemplateRepo()
	existing, err := repo.GetById(ctx, id)
	if err != nil {
		return nil, mapNotFoundError(err, "email template %s not found", id)
	}
	if uint64(existing.Version.Int64) != body.Version {
		return nil, verrors.ConflictError(fmt.Sprintf(
			"email template %s version conflict, current version: %d", id, uint64(existing.Version.Int64)))
	}
	existing.Name = body.Name
	existing.Description = body.Description
	existing.AppCode = body.AppCode
	existing.SubjectTemplate = body.SubjectTemplate
	existing.ContentTemplate = body.ContentTemplate
	applyTemplateType(existing, body.TemplateType)
	existing.Note = body.Note
	if err := repo.Update(ctx, existing); err != nil {
		return nil, mapOptimisticLock(err, "email template")
	}
	return existing, nil
}

func (s *emailTemplateServiceImpl) ActivateTemplate(ctx context.Context, id string) (*model.EmailTemplate, error) {
	return s.transition(ctx, id, enum.TemplateStatusActive)
}

func (s *emailTemplateServiceImpl) DeactivateTemplate(ctx context.Context, id string) (*model.EmailTemplate, error) {
	return s.transition(ctx, id, enum.TemplateStatusInactive)
}

// transition moves a template between statuses. Activating re-runs the compile
// check so a template edited into a broken state can never go live.
func (s *emailTemplateServiceImpl) transition(ctx context.Context, id string, target enum.TemplateStatus) (*model.EmailTemplate, error) {
	repo := s.container.GetRepository().GetEmailTemplateRepo()
	tpl, err := repo.GetById(ctx, id)
	if err != nil {
		return nil, mapNotFoundError(err, "email template %s not found", id)
	}
	if tpl.Status == target {
		return tpl, nil
	}
	if target == enum.TemplateStatusActive {
		if err := compileCheck(tpl.SubjectTemplate, tpl.ContentTemplate); err != nil {
			return nil, verrors.BadRequestError("template compile check failed: " + err.Error())
		}
	}
	tpl.Status = target
	if err := repo.Update(ctx, tpl); err != nil {
		return nil, mapOptimisticLock(err, "email template")
	}
	return tpl, nil
}

func (s *emailTemplateServiceImpl) DeleteTemplate(ctx context.Context, id string) error {
	return s.container.GetRepository().GetEmailTemplateRepo().Delete(ctx, id)
}

func (s *emailTemplateServiceImpl) PreviewTemplate(ctx context.Context, body *dto.PreviewEmailTemplateBody) (*dto.EmailTemplatePreview, error) {
	subject, content, err := s.RenderSubjectContent(ctx, body.SubjectTemplate, body.ContentTemplate, body.Params)
	if err != nil {
		return nil, verrors.BadRequestError("render failed: " + err.Error())
	}
	return &dto.EmailTemplatePreview{Subject: subject, Content: content}, nil
}

func (s *emailTemplateServiceImpl) RenderSubjectContent(ctx context.Context, subjectTemplate, contentTemplate string, params map[string]any) (string, string, error) {
	subject, err := renderTemplate("subject", subjectTemplate, params)
	if err != nil {
		return "", "", err
	}
	content, err := renderTemplate("content", contentTemplate, params)
	if err != nil {
		return "", "", err
	}
	return subject, content, nil
}

// renderTemplate parses and executes one template. text/template is used for
// both subject and content: template authors write raw HTML themselves, so the
// engine must not escape the document.
func renderTemplate(name, src string, params map[string]any) (string, error) {
	tmpl, err := template.New(name).Option("missingkey=error").Parse(src)
	if err != nil {
		return "", err
	}
	if params == nil {
		params = map[string]any{}
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, params); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func compileCheck(subjectTemplate, contentTemplate string) error {
	if _, err := template.New("subject").Option("missingkey=error").Parse(subjectTemplate); err != nil {
		return fmt.Errorf("subject: %w", err)
	}
	if _, err := template.New("content").Option("missingkey=error").Parse(contentTemplate); err != nil {
		return fmt.Errorf("content: %w", err)
	}
	return nil
}

func applyTemplateDefaults(tpl *model.EmailTemplate) {
	if tpl.TemplateType == "" {
		tpl.TemplateType = enum.TemplateTypeExternal
	}
	if tpl.AppCode == "" {
		tpl.AppCode = "default"
	}
}

func applyTemplateType(tpl *model.EmailTemplate, templateType string) {
	if templateType == "" {
		return
	}
	tpl.TemplateType = enum.TemplateType(templateType)
}

func mapTemplateRepoError(err error, name string) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return verrors.ConflictError("email template name \"" + name + "\" already exists")
	}
	return err
}

// --- shared service helpers ---

func mapNotFoundError(err error, format string, args ...any) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return verrors.NotFoundError(fmt.Sprintf(format, args...))
	}
	return err
}

func mapOptimisticLock(err error, resource string) error {
	if errors.Is(err, verrors.ErrOptimisticLock) {
		return verrors.ConflictError(resource + " was modified concurrently, please retry with the latest version")
	}
	return err
}

func pageToLimitOffset(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	return pageSize, (page - 1) * pageSize
}
