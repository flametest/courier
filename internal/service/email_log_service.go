package service

import (
	"context"

	"github.com/flametest/courier/internal/container"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/courier/internal/infra/repository"
)

type EmailLogService interface {
	CreateLog(ctx context.Context, log *model.EmailLog) error
	GetLog(ctx context.Context, id string) (*model.EmailLog, error)
	ListLogs(ctx context.Context, filter repository.EmailLogFilter, page, pageSize int) ([]*model.EmailLog, int64, error)
}

type emailLogServiceImpl struct {
	container container.Container
}

func NewEmailLogService(c container.Container) EmailLogService {
	return &emailLogServiceImpl{container: c}
}

func (s *emailLogServiceImpl) CreateLog(ctx context.Context, log *model.EmailLog) error {
	return s.container.GetRepository().GetEmailLogRepo().Create(ctx, log)
}

func (s *emailLogServiceImpl) GetLog(ctx context.Context, id string) (*model.EmailLog, error) {
	return s.container.GetRepository().GetEmailLogRepo().GetById(ctx, id)
}

func (s *emailLogServiceImpl) ListLogs(ctx context.Context, filter repository.EmailLogFilter, page, pageSize int) ([]*model.EmailLog, int64, error) {
	limit, offset := pageToLimitOffset(page, pageSize)
	repo := s.container.GetRepository().GetEmailLogRepo()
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
