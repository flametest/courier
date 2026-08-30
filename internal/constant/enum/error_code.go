package enum

// Error codes recorded on email_log.error_code. They make the send-logs page
// actionable: the caller can tell a template problem from a provider outage
// without digging through error messages.
const (
	ErrCodeInvalidRecipient    = "invalid_recipient"
	ErrCodeTemplateNotFound    = "template_not_found"
	ErrCodeTemplateNotActive   = "template_not_active"
	ErrCodeRenderFailed        = "render_failed"
	ErrCodeProviderNotFound    = "provider_not_found"
	ErrCodeProviderUnavailable = "provider_unavailable"
	ErrCodeProviderUnsupported = "provider_unsupported"
	ErrCodeProviderDeleted     = "provider_deleted"
	ErrCodeQuotaExceeded       = "quota_exceeded"
	ErrCodeTaskdRegisterFailed = "taskd_register_failed"
	ErrCodeSendFailed          = "send_failed"
)
