package enum

// EmailLogStatus is the state machine of an email_log row.
// init -> success | fail are terminal; transient provider errors keep the row
// in init and rely on the taskd task retry (the sweeper re-registers rows that
// never got a task).
type EmailLogStatus string

const (
	EmailLogStatusInit    EmailLogStatus = "init"
	EmailLogStatusSuccess EmailLogStatus = "success"
	EmailLogStatusFail    EmailLogStatus = "fail"
)

func (s EmailLogStatus) Valid() bool {
	switch s {
	case EmailLogStatusInit, EmailLogStatusSuccess, EmailLogStatusFail:
		return true
	}
	return false
}

type ProviderStatus string

const (
	ProviderStatusActive   ProviderStatus = "active"
	ProviderStatusInactive ProviderStatus = "inactive"
)

func (s ProviderStatus) Valid() bool {
	switch s {
	case ProviderStatusActive, ProviderStatusInactive:
		return true
	}
	return false
}

type ProviderType string

const (
	ProviderTypeSES  ProviderType = "ses"
	ProviderTypeSMTP ProviderType = "smtp"
)

func (t ProviderType) Valid() bool {
	switch t {
	case ProviderTypeSES, ProviderTypeSMTP:
		return true
	}
	return false
}

type TemplateStatus string

const (
	TemplateStatusDraft    TemplateStatus = "draft"
	TemplateStatusActive   TemplateStatus = "active"
	TemplateStatusInactive TemplateStatus = "inactive"
)

func (s TemplateStatus) Valid() bool {
	switch s {
	case TemplateStatusDraft, TemplateStatusActive, TemplateStatusInactive:
		return true
	}
	return false
}

type TemplateType string

const (
	TemplateTypeInternal TemplateType = "internal"
	TemplateTypeExternal TemplateType = "external"
)

func (t TemplateType) Valid() bool {
	switch t {
	case TemplateTypeInternal, TemplateTypeExternal:
		return true
	}
	return false
}

type ContentType string

const (
	ContentTypeHTML ContentType = "html"
	ContentTypeText ContentType = "text"
)

func (t ContentType) Valid() bool {
	switch t {
	case ContentTypeHTML, ContentTypeText:
		return true
	}
	return false
}
