package model

import (
	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/vita/vgorm"
)

// EmailLog is one send attempt (including validation failures). Rows start in
// init when the send is accepted; the rendered content is stored until the row
// reaches a terminal state, then cleared so OTP-style payloads do not linger.
type EmailLog struct {
	vgorm.BasePostgres
	Status            enum.EmailLogStatus `gorm:"column:status;type:varchar(32);not null;default:'init'"`
	TemplateID        *string             `gorm:"column:template_id;type:uuid"`
	TemplateName      string              `gorm:"column:template_name;type:varchar(255);not null;default:''"`
	ProviderID        *string             `gorm:"column:provider_id;type:uuid"`
	ProviderName      string              `gorm:"column:provider_name;type:varchar(255);not null;default:''"`
	FromEmail         string              `gorm:"column:from_email;type:varchar(255);not null;default:''"`
	FromName          string              `gorm:"column:from_name;type:varchar(255);not null;default:''"`
	ToEmails          []string            `gorm:"column:to_emails;type:jsonb;serializer:json;not null"`
	CcEmails          []string            `gorm:"column:cc_emails;type:jsonb;serializer:json"`
	BccEmails         []string            `gorm:"column:bcc_emails;type:jsonb;serializer:json"`
	Subject           string              `gorm:"column:subject;type:text;not null;default:''"`
	Content           string              `gorm:"column:content;type:text;not null;default:''"`
	ContentType       enum.ContentType    `gorm:"column:content_type;type:varchar(16);not null;default:'html'"`
	TaskID            string              `gorm:"column:task_id;type:varchar(64);not null;default:''"`
	ProviderMessageID string              `gorm:"column:provider_message_id;type:varchar(255);not null;default:''"`
	// AttemptCount counts real delivery attempts (incremented on transient
	// send failures; deferrals like quota/inactive do not count).
	AttemptCount int    `gorm:"column:attempt_count;type:integer;not null;default:0"`
	ErrorCode    string `gorm:"column:error_code;type:varchar(64);not null;default:''"`
	ErrorMessage string `gorm:"column:error_message;type:text;not null;default:''"`
	// LastError* snapshot the most recent real failure and survive a later
	// success (current error fields are cleared on success).
	LastErrorCode    string `gorm:"column:last_error_code;type:varchar(64);not null;default:''"`
	LastErrorMessage string `gorm:"column:last_error_message;type:text;not null;default:''"`
	ServiceName      string `gorm:"column:service_name;type:varchar(64);not null;default:''"`
}

func (EmailLog) TableName() string { return "email_log" }

// RecipientCount is the number of recipients a row occupies against the
// provider hourly quota (to + cc + bcc).
func (l *EmailLog) RecipientCount() int {
	return len(l.ToEmails) + len(l.CcEmails) + len(l.BccEmails)
}
