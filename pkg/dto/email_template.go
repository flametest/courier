package dto

type EmailTemplateDTO struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	AppCode         string `json:"app_code"`
	SubjectTemplate string `json:"subject_template"`
	ContentTemplate string `json:"content_template"`
	TemplateType    string `json:"template_type"`
	Status          string `json:"status"`
	Note            string `json:"note"`
	Version         uint64 `json:"version"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

type CreateEmailTemplateReq struct {
	Body SaveEmailTemplateBody `json:"body"`
}

type SaveEmailTemplateBody struct {
	Name            string `json:"name" validate:"required,max=255"`
	Description     string `json:"description" validate:"omitempty,max=512"`
	AppCode         string `json:"app_code" validate:"required,max=32"`
	SubjectTemplate string `json:"subject_template" validate:"required,max=2000"`
	ContentTemplate string `json:"content_template" validate:"required"`
	TemplateType    string `json:"template_type" validate:"omitempty,oneof=internal external"`
	Note            string `json:"note" validate:"omitempty,max=2000"`
}

type EditEmailTemplateReq struct {
	Body EditEmailTemplateBody `json:"body"`
}

type EditEmailTemplateBody struct {
	SaveEmailTemplateBody
	Version uint64 `json:"version"`
}

type ListEmailTemplatesReq struct {
	Body ListEmailTemplatesBody `json:"body"`
}

type ListEmailTemplatesBody struct {
	Page      int    `json:"page" validate:"omitempty,gt=0"`
	PageSize  int    `json:"page_size" validate:"omitempty,gt=0,lte=100"`
	SearchKey string `json:"search_key" validate:"omitempty,max=255"`
	AppCode   string `json:"app_code" validate:"omitempty,max=32"`
	Status    string `json:"status" validate:"omitempty,oneof=draft active inactive"`
}

type ListEmailTemplatesResp struct {
	Records  []*EmailTemplateDTO `json:"records"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

type PreviewEmailTemplateReq struct {
	Body PreviewEmailTemplateBody `json:"body"`
}

type PreviewEmailTemplateBody struct {
	SubjectTemplate string         `json:"subject_template" validate:"required,max=2000"`
	ContentTemplate string         `json:"content_template" validate:"required"`
	Params          map[string]any `json:"params"`
}

type EmailTemplatePreview struct {
	Subject string `json:"subject"`
	Content string `json:"content"`
}
