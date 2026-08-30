package repository

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/vita/verrors"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/plugin/optimisticlock"
)

const (
	defaultListLimit = 20
	maxListLimit     = 100
)

// EmailProviderFilter narrows List/Count. Search matches name or from_email.
type EmailProviderFilter struct {
	Status *enum.ProviderStatus
	Search string
}

type EmailProviderRepository interface {
	Create(ctx context.Context, provider *model.EmailProvider) error
	GetById(ctx context.Context, id string) (*model.EmailProvider, error)
	List(ctx context.Context, filter EmailProviderFilter, limit, offset int) ([]*model.EmailProvider, error)
	Count(ctx context.Context, filter EmailProviderFilter) (int64, error)
	ListActive(ctx context.Context) ([]*model.EmailProvider, error)
	// Update persists all fields of provider; the vgorm optimistic-lock plugin
	// adds WHERE version = current and bumps the version, failing with
	// verrors.ErrOptimisticLock when the row changed concurrently.
	Update(ctx context.Context, provider *model.EmailProvider) error
	Delete(ctx context.Context, id string) error
}

type emailProviderRepositoryImpl struct {
	db *gorm.DB
}

func NewEmailProviderRepository(db *gorm.DB) EmailProviderRepository {
	return &emailProviderRepositoryImpl{db: db}
}

func (r *emailProviderRepositoryImpl) Create(ctx context.Context, provider *model.EmailProvider) error {
	return r.db.WithContext(ctx).Create(provider).Error
}

func (r *emailProviderRepositoryImpl) GetById(ctx context.Context, id string) (*model.EmailProvider, error) {
	var provider model.EmailProvider
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&provider).Error; err != nil {
		return nil, err
	}
	return &provider, nil
}

func (r *emailProviderRepositoryImpl) List(ctx context.Context, filter EmailProviderFilter, limit, offset int) ([]*model.EmailProvider, error) {
	limit, offset = clampPaging(limit, offset)
	q := applyProviderFilter(r.db.WithContext(ctx), filter).
		Order("created_at DESC").Limit(limit).Offset(offset)
	var out []*model.EmailProvider
	return out, q.Find(&out).Error
}

func (r *emailProviderRepositoryImpl) Count(ctx context.Context, filter EmailProviderFilter) (int64, error) {
	q := applyProviderFilter(r.db.WithContext(ctx).Model(&model.EmailProvider{}), filter)
	var n int64
	return n, q.Count(&n).Error
}

func (r *emailProviderRepositoryImpl) ListActive(ctx context.Context) ([]*model.EmailProvider, error) {
	var out []*model.EmailProvider
	err := r.db.WithContext(ctx).
		Where("status = ?", enum.ProviderStatusActive).
		Order("created_at ASC").
		Find(&out).Error
	return out, err
}

// Update persists the provider with an explicit optimistic-lock CAS (see
// email_template_repository.Update for why this is a map update, not Save).
// Credentials are marshaled to datatypes.JSON because map updates bypass the
// field serializer.
func (r *emailProviderRepositoryImpl) Update(ctx context.Context, provider *model.EmailProvider) error {
	current := uint64(provider.Version.Int64)
	credentials := datatypes.JSON([]byte("null"))
	if provider.Credentials != nil {
		raw, err := json.Marshal(provider.Credentials)
		if err != nil {
			return err
		}
		credentials = datatypes.JSON(raw)
	}
	res := r.db.WithContext(ctx).Model(&model.EmailProvider{}).
		Where("id = ? AND version = ?", provider.Id, current).
		Updates(map[string]interface{}{
			"name":         provider.Name,
			"provider":     provider.Provider,
			"from_email":   provider.FromEmail,
			"from_name":    provider.FromName,
			"reply_to":     provider.ReplyTo,
			"api_key":      provider.APIKey,
			"credentials":  credentials,
			"status":       provider.Status,
			"hourly_quota": provider.HourlyQuota,
			"version":      current + 1,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return verrors.ErrOptimisticLock
	}
	provider.Version = optimisticlock.Version{Int64: int64(current + 1), Valid: true}
	return nil
}

func (r *emailProviderRepositoryImpl) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&model.EmailProvider{}, "id = ?", id).Error
}

func applyProviderFilter(q *gorm.DB, f EmailProviderFilter) *gorm.DB {
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where("LOWER(name) LIKE ? OR LOWER(from_email) LIKE ?", like, like)
	}
	return q
}

func clampPaging(limit, offset int) (int, int) {
	if limit <= 0 || limit > maxListLimit {
		limit = defaultListLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
