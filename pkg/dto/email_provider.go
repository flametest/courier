package dto

// EmailProvider wire DTO. APIKey/Credentials are deliberately write-only and
// never serialized back to clients.
type EmailProviderDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Provider    string `json:"provider"`
	FromEmail   string `json:"from_email"`
	FromName    string `json:"from_name"`
	ReplyTo     string `json:"reply_to"`
	Status      string `json:"status"`
	HourlyQuota *int   `json:"hourly_quota"`
	Version     uint64 `json:"version"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type CreateEmailProviderReq struct {
	Body SaveEmailProviderBody `json:"body"`
}

type SaveEmailProviderBody struct {
	Name        string            `json:"name" validate:"required,max=255"`
	Provider    string            `json:"provider" validate:"required,oneof=ses smtp"`
	FromEmail   string            `json:"from_email" validate:"required,max=254"`
	FromName    string            `json:"from_name" validate:"omitempty,max=255"`
	ReplyTo     string            `json:"reply_to" validate:"omitempty,max=254"`
	APIKey      string            `json:"api_key" validate:"omitempty,max=512"`
	Credentials map[string]string `json:"credentials"`
	Status      string            `json:"status" validate:"omitempty,oneof=active inactive"`
	// HourlyQuota: nil = keep on edit / unlimited on create; 0 = clear the cap.
	HourlyQuota *int `json:"hourly_quota" validate:"omitempty,gte=0"`
}

type EditEmailProviderReq struct {
	Body EditEmailProviderBody `json:"body"`
}

type EditEmailProviderBody struct {
	SaveEmailProviderBody
	Version uint64 `json:"version"`
}

type ListEmailProvidersReq struct {
	Body ListEmailProvidersBody `json:"body"`
}

type ListEmailProvidersBody struct {
	Page      int    `json:"page" validate:"omitempty,gt=0"`
	PageSize  int    `json:"page_size" validate:"omitempty,gt=0,lte=100"`
	SearchKey string `json:"search_key" validate:"omitempty,max=255"`
	Status    string `json:"status" validate:"omitempty,oneof=active inactive"`
}

type ListEmailProvidersResp struct {
	Records  []*EmailProviderDTO `json:"records"`
	Total    int64               `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"page_size"`
}

type TestEmailProviderReq struct {
	Body TestEmailProviderBody `json:"body"`
}

type TestEmailProviderBody struct {
	ToEmail string `json:"to_email" validate:"required,max=254"`
}

type IDParam struct {
	ID string `param:"id" validate:"required,uuid"`
}
