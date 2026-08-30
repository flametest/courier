package model

import (
	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/vita/vgorm"
)

// EmailProvider is an outbound email account. APIKey and Credentials are
// write-only: handlers never echo them back, and Edit keeps the stored values
// when the request leaves them empty.
type EmailProvider struct {
	vgorm.BasePostgres
	Name        string              `gorm:"column:name;type:varchar(255);not null"`
	Provider    enum.ProviderType   `gorm:"column:provider;type:varchar(32);not null"`
	FromEmail   string              `gorm:"column:from_email;type:varchar(255);not null"`
	FromName    string              `gorm:"column:from_name;type:varchar(255)"`
	ReplyTo     string              `gorm:"column:reply_to;type:varchar(255)"`
	APIKey      string              `gorm:"column:api_key;type:varchar(512)"`
	Credentials map[string]string   `gorm:"column:credentials;type:jsonb;serializer:json"`
	Status      enum.ProviderStatus `gorm:"column:status;type:varchar(32);not null;default:'active'"`
	// HourlyQuota caps recipients (to+cc+bcc) per rolling hour; nil = unlimited.
	HourlyQuota *int `gorm:"column:hourly_quota;type:integer"`
}

func (EmailProvider) TableName() string { return "email_provider" }
