package repository

import (
	"github.com/flametest/vita/vgorm"
	"gorm.io/gorm"
)

// Repository aggregates all courier repositories. Passing a vgorm.Tx swaps the
// underlying *gorm.DB for the transaction, mirroring taskd's repository set.
type Repository interface {
	GetEmailProviderRepo(tx ...vgorm.Tx) EmailProviderRepository
	GetEmailTemplateRepo(tx ...vgorm.Tx) EmailTemplateRepository
	GetEmailLogRepo(tx ...vgorm.Tx) EmailLogRepository
}

type repositoryImpl struct {
	providerRepo EmailProviderRepository
	templateRepo EmailTemplateRepository
	logRepo      EmailLogRepository
}

func (r repositoryImpl) GetEmailProviderRepo(tx ...vgorm.Tx) EmailProviderRepository {
	if len(tx) == 0 || tx[0] == nil {
		return r.providerRepo
	}
	return NewEmailProviderRepository(tx[0].DB())
}

func (r repositoryImpl) GetEmailTemplateRepo(tx ...vgorm.Tx) EmailTemplateRepository {
	if len(tx) == 0 || tx[0] == nil {
		return r.templateRepo
	}
	return NewEmailTemplateRepository(tx[0].DB())
}

func (r repositoryImpl) GetEmailLogRepo(tx ...vgorm.Tx) EmailLogRepository {
	if len(tx) == 0 || tx[0] == nil {
		return r.logRepo
	}
	return NewEmailLogRepository(tx[0].DB())
}

func NewRepository(db *gorm.DB) Repository {
	return &repositoryImpl{
		providerRepo: NewEmailProviderRepository(db),
		templateRepo: NewEmailTemplateRepository(db),
		logRepo:      NewEmailLogRepository(db),
	}
}
