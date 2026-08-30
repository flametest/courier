package repository

import (
	"context"
	"strings"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/vita/verrors"
	"gorm.io/gorm"
	"gorm.io/plugin/optimisticlock"
)

// EmailTemplateFilter narrows List/Count. Search matches name or description.
type EmailTemplateFilter struct {
	AppCode *string
	Status  *enum.TemplateStatus
	Search  string
}

type EmailTemplateRepository interface {
	Create(ctx context.Context, template *model.EmailTemplate) error
	GetById(ctx context.Context, id string) (*model.EmailTemplate, error)
	List(ctx context.Context, filter EmailTemplateFilter, limit, offset int) ([]*model.EmailTemplate, error)
	Count(ctx context.Context, filter EmailTemplateFilter) (int64, error)
	Update(ctx context.Context, template *model.EmailTemplate) error
	Delete(ctx context.Context, id string) error
}

type emailTemplateRepositoryImpl struct {
	db *gorm.DB
}

func NewEmailTemplateRepository(db *gorm.DB) EmailTemplateRepository {
	return &emailTemplateRepositoryImpl{db: db}
}

func (r *emailTemplateRepositoryImpl) Create(ctx context.Context, template *model.EmailTemplate) error {
	return r.db.WithContext(ctx).Create(template).Error
}

func (r *emailTemplateRepositoryImpl) GetById(ctx context.Context, id string) (*model.EmailTemplate, error) {
	var template model.EmailTemplate
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&template).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

func (r *emailTemplateRepositoryImpl) List(ctx context.Context, filter EmailTemplateFilter, limit, offset int) ([]*model.EmailTemplate, error) {
	limit, offset = clampPaging(limit, offset)
	q := applyTemplateFilter(r.db.WithContext(ctx), filter).
		Order("created_at DESC").Limit(limit).Offset(offset)
	var out []*model.EmailTemplate
	return out, q.Find(&out).Error
}

func (r *emailTemplateRepositoryImpl) Count(ctx context.Context, filter EmailTemplateFilter) (int64, error) {
	q := applyTemplateFilter(r.db.WithContext(ctx).Model(&model.EmailTemplate{}), filter)
	var n int64
	return n, q.Count(&n).Error
}

// Update persists the template with an explicit optimistic-lock CAS:
// WHERE id = ? AND version = current, SET version = version + 1. A map update
// is used on purpose — the vita OptimisticLockPlugin panics on struct updates
// whose Version field is optimisticlock.Version (it asserts uint64), and zero
// Model structs make the plugin skip the row entirely.
func (r *emailTemplateRepositoryImpl) Update(ctx context.Context, template *model.EmailTemplate) error {
	current := uint64(template.Version.Int64)
	res := r.db.WithContext(ctx).Model(&model.EmailTemplate{}).
		Where("id = ? AND version = ?", template.Id, current).
		Updates(map[string]interface{}{
			"name":             template.Name,
			"description":      template.Description,
			"app_code":         template.AppCode,
			"subject_template": template.SubjectTemplate,
			"content_template": template.ContentTemplate,
			"template_type":    template.TemplateType,
			"status":           template.Status,
			"note":             template.Note,
			"version":          current + 1,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return verrors.ErrOptimisticLock
	}
	template.Version = optimisticlock.Version{Int64: int64(current + 1), Valid: true}
	return nil
}

func (r *emailTemplateRepositoryImpl) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.EmailTemplate{}, "id = ?", id).Error
}

func applyTemplateFilter(q *gorm.DB, f EmailTemplateFilter) *gorm.DB {
	if f.AppCode != nil && *f.AppCode != "" {
		q = q.Where("app_code = ?", *f.AppCode)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", like, like)
	}
	return q
}
