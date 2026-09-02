package dto

import "time"

type EmailLogDTO struct {
	ID                string   `json:"id"`
	Status            string   `json:"status"`
	TemplateID        *string  `json:"template_id"`
	TemplateName      string   `json:"template_name"`
	ProviderID        *string  `json:"provider_id"`
	ProviderName      string   `json:"provider_name"`
	FromEmail         string   `json:"from_email"`
	FromName          string   `json:"from_name"`
	ToEmails          []string `json:"to_emails"`
	CcEmails          []string `json:"cc_emails"`
	BccEmails         []string `json:"bcc_emails"`
	Subject           string   `json:"subject"`
	ContentType       string   `json:"content_type"`
	TaskID            string   `json:"task_id"`
	ProviderMessageID string   `json:"provider_message_id"`
	/** Real delivery attempts made (transient send failures). */
	AttemptCount int    `json:"attempt_count"`
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
	/** Last failure snapshot; survives a later success. */
	LastErrorCode    string `json:"last_error_code"`
	LastErrorMessage string `json:"last_error_message"`
	ServiceName      string `json:"service_name"`
	CreatedAt        string `json:"created_at"`
	UpdatedAt        string `json:"updated_at"`
}

// EmailLogDetailDTO adds the rendered body, which is only returned by the
// single-log endpoint (list responses stay lean).
type EmailLogDetailDTO struct {
	EmailLogDTO
	Content string `json:"content"`
}

type ListEmailLogsReq struct {
	Body ListEmailLogsBody `json:"body"`
}

type ListEmailLogsBody struct {
	Page        int        `json:"page" validate:"omitempty,gt=0"`
	PageSize    int        `json:"page_size" validate:"omitempty,gt=0,lte=100"`
	SearchKey   string     `json:"search_key" validate:"omitempty,max=255"`
	Status      string     `json:"status" validate:"omitempty,oneof=init success fail"`
	TemplateID  string     `json:"template_id" validate:"omitempty,uuid"`
	CreatedFrom *time.Time `json:"created_from"`
	CreatedTo   *time.Time `json:"created_to"`
}

type ListEmailLogsResp struct {
	Records  []*EmailLogDTO `json:"records"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}
