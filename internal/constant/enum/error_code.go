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
	ErrCodeProviderInactive    = "provider_inactive"
	ErrCodeProviderUnavailable = "provider_unavailable"
	ErrCodeProviderUnsupported = "provider_unsupported"
	ErrCodeProviderDeleted     = "provider_deleted"
	ErrCodeQuotaExceeded       = "quota_exceeded"
	// ErrCodeQuotaDeferred marks an execution deferred by the rolling-hour
	// backpressure check (row stays init; taskd retries later). Distinct from
	// quota_exceeded, which is only written on terminal accept-time rejects
	// and is excluded from quota counting — deferred rows must keep counting,
	// otherwise deferring one row would free its quota share to another.
	ErrCodeQuotaDeferred       = "quota_deferred"
	ErrCodeTaskdRegisterFailed = "taskd_register_failed"
	ErrCodeSendFailed          = "send_failed"
	// ErrCodeRetryExhausted marks rows the dead-letter pass gave up on: the
	// taskd task exhausted its retries (or the row waited past
	// Email.DeadLetterAfter without ever reaching a terminal state).
	ErrCodeRetryExhausted = "retry_exhausted"
)
