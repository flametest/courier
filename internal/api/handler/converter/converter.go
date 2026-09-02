package converter

import (
	"time"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/courier/internal/infra/repository"
	"github.com/flametest/courier/pkg/dto"
)

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ToProviderDTO never serializes APIKey/Credentials: they are write-only.
func ToProviderDTO(p *model.EmailProvider) *dto.EmailProviderDTO {
	return &dto.EmailProviderDTO{
		ID:          p.Id,
		Name:        p.Name,
		Provider:    string(p.Provider),
		FromEmail:   p.FromEmail,
		FromName:    p.FromName,
		ReplyTo:     p.ReplyTo,
		Status:      string(p.Status),
		HourlyQuota: p.HourlyQuota,
		Version:     uint64(p.Version.Int64),
		CreatedAt:   formatTime(p.CreatedAt),
		UpdatedAt:   formatTime(p.UpdatedAt),
	}
}

func ToProviderDTOs(rows []*model.EmailProvider) []*dto.EmailProviderDTO {
	out := make([]*dto.EmailProviderDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, ToProviderDTO(p))
	}
	return out
}

func ToTemplateDTO(t *model.EmailTemplate) *dto.EmailTemplateDTO {
	return &dto.EmailTemplateDTO{
		ID:              t.Id,
		Name:            t.Name,
		Description:     t.Description,
		AppCode:         t.AppCode,
		SubjectTemplate: t.SubjectTemplate,
		ContentTemplate: t.ContentTemplate,
		TemplateType:    string(t.TemplateType),
		Status:          string(t.Status),
		Note:            t.Note,
		Version:         uint64(t.Version.Int64),
		CreatedAt:       formatTime(t.CreatedAt),
		UpdatedAt:       formatTime(t.UpdatedAt),
	}
}

func ToTemplateDTOs(rows []*model.EmailTemplate) []*dto.EmailTemplateDTO {
	out := make([]*dto.EmailTemplateDTO, 0, len(rows))
	for _, t := range rows {
		out = append(out, ToTemplateDTO(t))
	}
	return out
}

func ToLogDTO(l *model.EmailLog) *dto.EmailLogDTO {
	return &dto.EmailLogDTO{
		ID:                l.Id,
		Status:            string(l.Status),
		TemplateID:        l.TemplateID,
		TemplateName:      l.TemplateName,
		ProviderID:        l.ProviderID,
		ProviderName:      l.ProviderName,
		FromEmail:         l.FromEmail,
		FromName:          l.FromName,
		ToEmails:          l.ToEmails,
		CcEmails:          l.CcEmails,
		BccEmails:         l.BccEmails,
		Subject:           l.Subject,
		ContentType:       string(l.ContentType),
		TaskID:            l.TaskID,
		ProviderMessageID: l.ProviderMessageID,
		AttemptCount:      l.AttemptCount,
		ErrorCode:         l.ErrorCode,
		ErrorMessage:      l.ErrorMessage,
		LastErrorCode:     l.LastErrorCode,
		LastErrorMessage:  l.LastErrorMessage,
		ServiceName:       l.ServiceName,
		CreatedAt:         formatTime(l.CreatedAt),
		UpdatedAt:         formatTime(l.UpdatedAt),
	}
}

func ToLogDTOs(rows []*model.EmailLog) []*dto.EmailLogDTO {
	out := make([]*dto.EmailLogDTO, 0, len(rows))
	for _, l := range rows {
		out = append(out, ToLogDTO(l))
	}
	return out
}

func ToLogDetailDTO(l *model.EmailLog) *dto.EmailLogDetailDTO {
	return &dto.EmailLogDetailDTO{
		EmailLogDTO: *ToLogDTO(l),
		Content:     l.Content,
	}
}

func ProviderFilter(body *dto.ListEmailProvidersBody) repository.EmailProviderFilter {
	filter := repository.EmailProviderFilter{Search: body.SearchKey}
	if body.Status != "" {
		status := enum.ProviderStatus(body.Status)
		filter.Status = &status
	}
	return filter
}

func TemplateFilter(body *dto.ListEmailTemplatesBody) repository.EmailTemplateFilter {
	filter := repository.EmailTemplateFilter{Search: body.SearchKey}
	if body.AppCode != "" {
		appCode := body.AppCode
		filter.AppCode = &appCode
	}
	if body.Status != "" {
		status := enum.TemplateStatus(body.Status)
		filter.Status = &status
	}
	return filter
}

func LogFilter(body *dto.ListEmailLogsBody) repository.EmailLogFilter {
	filter := repository.EmailLogFilter{
		Search:      body.SearchKey,
		CreatedFrom: body.CreatedFrom,
		CreatedTo:   body.CreatedTo,
	}
	if body.Status != "" {
		status := enum.EmailLogStatus(body.Status)
		filter.Status = &status
	}
	if body.TemplateID != "" {
		templateID := body.TemplateID
		filter.TemplateID = &templateID
	}
	return filter
}
