package service

import (
	"context"
	"errors"
	"fmt"
	"math/rand"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/container"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/courier/internal/infra/repository"
	"github.com/flametest/courier/internal/service/sender"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	"gorm.io/gorm"
)

type EmailProviderService interface {
	CreateProvider(ctx context.Context, body *dto.SaveEmailProviderBody) (*model.EmailProvider, error)
	GetProvider(ctx context.Context, id string) (*model.EmailProvider, error)
	ListProviders(ctx context.Context, filter repository.EmailProviderFilter, page, pageSize int) ([]*model.EmailProvider, int64, error)
	EditProvider(ctx context.Context, id string, body *dto.EditEmailProviderBody) (*model.EmailProvider, error)
	DeleteProvider(ctx context.Context, id string) error
	// SenderFor returns the sender implementation for a provider row.
	SenderFor(provider *model.EmailProvider) (sender.EmailSender, error)
	// PickSender resolves the outbound provider for a send: the explicit
	// providerID when given (must be active), otherwise a random active one.
	PickSender(ctx context.Context, providerID string) (sender.EmailSender, *model.EmailProvider, error)
}

type emailProviderServiceImpl struct {
	container container.Container
}

func NewEmailProviderService(c container.Container) EmailProviderService {
	return &emailProviderServiceImpl{container: c}
}

func (s *emailProviderServiceImpl) CreateProvider(ctx context.Context, body *dto.SaveEmailProviderBody) (*model.EmailProvider, error) {
	provider := &model.EmailProvider{
		Name:        body.Name,
		Provider:    enum.ProviderType(body.Provider),
		FromEmail:   body.FromEmail,
		FromName:    body.FromName,
		ReplyTo:     body.ReplyTo,
		APIKey:      body.APIKey,
		Credentials: body.Credentials,
		Status:      enum.ProviderStatus(body.Status),
		HourlyQuota: body.HourlyQuota,
	}
	if provider.Status == "" {
		provider.Status = enum.ProviderStatusActive
	}
	if err := s.container.GetRepository().GetEmailProviderRepo().Create(ctx, provider); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, verrors.ConflictError("email provider name \"" + body.Name + "\" already exists")
		}
		return nil, err
	}
	return provider, nil
}

func (s *emailProviderServiceImpl) GetProvider(ctx context.Context, id string) (*model.EmailProvider, error) {
	provider, err := s.container.GetRepository().GetEmailProviderRepo().GetById(ctx, id)
	if err != nil {
		return nil, mapNotFoundError(err, "email provider %s not found", id)
	}
	return provider, nil
}

func (s *emailProviderServiceImpl) ListProviders(ctx context.Context, filter repository.EmailProviderFilter, page, pageSize int) ([]*model.EmailProvider, int64, error) {
	limit, offset := pageToLimitOffset(page, pageSize)
	repo := s.container.GetRepository().GetEmailProviderRepo()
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

// EditProvider applies the full field set. APIKey/Credentials are write-only:
// an empty key or nil credentials keep the stored values. HourlyQuota follows
// nil = keep, 0 = clear, n = set.
func (s *emailProviderServiceImpl) EditProvider(ctx context.Context, id string, body *dto.EditEmailProviderBody) (*model.EmailProvider, error) {
	repo := s.container.GetRepository().GetEmailProviderRepo()
	existing, err := repo.GetById(ctx, id)
	if err != nil {
		return nil, mapNotFoundError(err, "email provider %s not found", id)
	}
	if uint64(existing.Version.Int64) != body.Version {
		return nil, verrors.ConflictError(fmt.Sprintf(
			"email provider %s version conflict, current version: %d", id, uint64(existing.Version.Int64)))
	}
	existing.Name = body.Name
	existing.Provider = enum.ProviderType(body.Provider)
	existing.FromEmail = body.FromEmail
	existing.FromName = body.FromName
	existing.ReplyTo = body.ReplyTo
	existing.Status = enum.ProviderStatus(body.Status)
	if existing.Status == "" {
		existing.Status = enum.ProviderStatusActive
	}
	if body.APIKey != "" {
		existing.APIKey = body.APIKey
	}
	if body.Credentials != nil {
		existing.Credentials = body.Credentials
	}
	if body.HourlyQuota != nil {
		if *body.HourlyQuota <= 0 {
			existing.HourlyQuota = nil
		} else {
			existing.HourlyQuota = body.HourlyQuota
		}
	}
	if err := repo.Update(ctx, existing); err != nil {
		return nil, mapOptimisticLock(err, "email provider")
	}
	return existing, nil
}

func (s *emailProviderServiceImpl) DeleteProvider(ctx context.Context, id string) error {
	return s.container.GetRepository().GetEmailProviderRepo().Delete(ctx, id)
}

func (s *emailProviderServiceImpl) SenderFor(provider *model.EmailProvider) (sender.EmailSender, error) {
	senderImpl, err := sender.RouterGet(provider.Provider)
	if err != nil {
		return nil, err
	}
	return senderImpl, nil
}

func (s *emailProviderServiceImpl) PickSender(ctx context.Context, providerID string) (sender.EmailSender, *model.EmailProvider, error) {
	repo := s.container.GetRepository().GetEmailProviderRepo()
	var provider *model.EmailProvider
	if providerID != "" {
		p, err := repo.GetById(ctx, providerID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil, verrors.NotFoundError(fmt.Sprintf("email provider %s not found", providerID))
			}
			return nil, nil, err
		}
		if p.Status != enum.ProviderStatusActive {
			return nil, nil, verrors.ConflictError(fmt.Sprintf("email provider %s is not active", providerID))
		}
		provider = p
	} else {
		active, err := repo.ListActive(ctx)
		if err != nil {
			return nil, nil, err
		}
		if len(active) == 0 {
			return nil, nil, verrors.ConflictError("no active email provider configured")
		}
		provider = active[rand.Intn(len(active))]
	}
	senderImpl, err := sender.RouterGet(provider.Provider)
	if err != nil {
		return nil, nil, err
	}
	return senderImpl, provider, nil
}
