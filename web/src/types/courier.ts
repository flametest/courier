// Mirrors the courier backend DTOs (pkg/dto). Field names are snake_case to
// match the backend's JSON exactly.

// ---- enums ----
export type EmailProviderType = "ses" | "smtp";
export type EmailProviderStatus = "active" | "inactive";
export type EmailTemplateType = "internal" | "external";
export type EmailTemplateStatus = "draft" | "active" | "inactive";
export type NotificationStatus = "init" | "success" | "fail";
export type EmailContentType = "html" | "text";

// ---- common ----
export type PageResult<T> = {
  records: T[];
  total: number;
  page: number;
  page_size: number;
};

// ---- email provider ----
export type EmailProvider = {
  id: string;
  name: string;
  provider: EmailProviderType;
  from_email: string;
  from_name: string;
  reply_to: string;
  status: EmailProviderStatus;
  /** Max recipients (to + cc + bcc) per rolling hour; null = unlimited. */
  hourly_quota: number | null;
  version: number;
  created_at: string;
  updated_at: string;
};

export type SaveEmailProviderRequest = {
  name: string;
  provider: EmailProviderType;
  from_email: string;
  from_name?: string;
  reply_to?: string;
  /** Write-only; leave empty on edit to keep the stored one. */
  api_key?: string;
  /** Write-only complex credentials; leave undefined on edit to keep stored. */
  credentials?: Record<string, string>;
  status?: EmailProviderStatus;
  /** null = keep on edit / unlimited on create; 0 clears the cap. */
  hourly_quota?: number;
};

export type ListEmailProviderRequest = {
  page: number;
  page_size: number;
  status?: EmailProviderStatus;
  search_key?: string;
};

export type TestEmailProviderRequest = {
  to_email: string;
};

// ---- email template ----
export type EmailTemplate = {
  id: string;
  name: string;
  description: string;
  app_code: string;
  subject_template: string;
  content_template: string;
  template_type: EmailTemplateType;
  status: EmailTemplateStatus;
  note: string;
  version: number;
  created_at: string;
  updated_at: string;
};

export type SaveEmailTemplateRequest = {
  name: string;
  description?: string;
  app_code: string;
  subject_template: string;
  content_template: string;
  template_type?: EmailTemplateType;
  note?: string;
};

export type ListEmailTemplateRequest = {
  page: number;
  page_size: number;
  app_code?: string;
  status?: EmailTemplateStatus;
  search_key?: string;
};

export type EmailTemplatePreviewRequest = {
  subject_template: string;
  content_template: string;
  params?: Record<string, unknown>;
};

export type EmailTemplatePreview = {
  subject: string;
  content: string;
};

// ---- email log ----
export type EmailLog = {
  id: string;
  status: NotificationStatus;
  template_id: string | null;
  template_name: string;
  provider_id: string | null;
  provider_name: string;
  from_email: string;
  from_name: string;
  to_emails: string[];
  cc_emails: string[];
  bcc_emails: string[];
  subject: string;
  content_type: EmailContentType;
  task_id: string;
  provider_message_id: string;
  /** Real delivery attempts made (transient send failures). */
  attempt_count: number;
  error_code: string;
  error_message: string;
  /** Last failure snapshot; survives a later success. */
  last_error_code: string;
  last_error_message: string;
  service_name: string;
  created_at: string;
  updated_at: string;
};

export type EmailLogDetail = EmailLog & {
  /** Rendered body; cleared once the row reaches a terminal state. */
  content: string;
};

export type ListEmailLogRequest = {
  page: number;
  page_size: number;
  status?: NotificationStatus;
  template_id?: string;
  created_from?: string;
  created_to?: string;
  search_key?: string;
};

// ---- send ----
export type SendEmailRequest = {
  template_id: string;
  /** Optional explicit provider; when absent a random active one is used. */
  provider_id?: string;
  to_emails: string[];
  cc_emails?: string[];
  bcc_emails?: string[];
  params?: Record<string, unknown>;
  content_type?: EmailContentType;
  service_name?: string;
};

export type SendEmailResponse = {
  log_id: string;
  status: NotificationStatus;
  provider_message_id?: string;
};
