package dto

// SendEmailReq wraps SendEmailBody in the standard {"body": {...}} envelope.
type SendEmailReq struct {
	Body SendEmailBody `json:"body"`
}

type SendEmailBody struct {
	TemplateID  string         `json:"template_id" validate:"required,uuid"`
	ProviderID  string         `json:"provider_id" validate:"omitempty,uuid"`
	ToEmails    []string       `json:"to_emails" validate:"required,min=1,max=50,dive,max=254"`
	CcEmails    []string       `json:"cc_emails" validate:"omitempty,max=50,dive,max=254"`
	BccEmails   []string       `json:"bcc_emails" validate:"omitempty,max=50,dive,max=254"`
	Params      map[string]any `json:"params"`
	ContentType string         `json:"content_type" validate:"omitempty,oneof=html text"`
	ServiceName string         `json:"service_name" validate:"omitempty,max=64"`
}

type SendEmailResp struct {
	LogID             string `json:"log_id"`
	Status            string `json:"status"`
	ProviderMessageID string `json:"provider_message_id,omitempty"`
}

// ExecuteEmailBody is the raw request body taskd POSTs to the execute callback
// (it is the task's params object, no {"body": ...} envelope).
type ExecuteEmailBody struct {
	LogID string `json:"log_id" validate:"required,uuid"`
	// Token mirrors Taskd.CallbackToken when one is configured; the handler
	// rejects callbacks that do not match.
	Token string `json:"token"`
}
