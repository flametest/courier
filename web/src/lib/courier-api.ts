import { envelope, request } from "@/lib/api";
import type {
  EmailLog,
  EmailLogDetail,
  EmailProvider,
  EmailTemplate,
  EmailTemplatePreview,
  EmailTemplatePreviewRequest,
  ListEmailLogRequest,
  ListEmailProviderRequest,
  ListEmailTemplateRequest,
  PageResult,
  SaveEmailProviderRequest,
  SaveEmailTemplateRequest,
  SendEmailRequest,
  SendEmailResponse,
  TestEmailProviderRequest,
} from "@/types/courier";

// Courier backend API (base path /v1). All list/create/edit calls POST a
// {"body": {...}} envelope; :id actions are path-scoped POSTs.
export const courierApi = {
  // ---- send ----
  sendEmail: (body: SendEmailRequest) =>
    request<SendEmailResponse>(`/v1/emails/send`, {
      method: "POST",
      body: envelope(body),
    }),

  // ---- email providers ----
  listProviders: (body: ListEmailProviderRequest) =>
    request<PageResult<EmailProvider>>(`/v1/email-providers/list`, {
      method: "POST",
      body: envelope(body),
    }),
  getProvider: (id: string) =>
    request<EmailProvider>(`/v1/email-providers/${id}`),
  createProvider: (body: SaveEmailProviderRequest) =>
    request<EmailProvider>(`/v1/email-providers`, {
      method: "POST",
      body: envelope(body),
    }),
  editProvider: (id: string, body: SaveEmailProviderRequest & { version: number }) =>
    request<EmailProvider>(`/v1/email-providers/${id}/edit`, {
      method: "POST",
      body: envelope(body),
    }),
  testProvider: (id: string, body: TestEmailProviderRequest) =>
    request<SendEmailResponse>(`/v1/email-providers/${id}/test`, {
      method: "POST",
      body: envelope(body),
    }),
  deleteProvider: (id: string) =>
    request<void>(`/v1/email-providers/${id}/delete`, {
      method: "POST",
    }),

  // ---- email templates ----
  listTemplates: (body: ListEmailTemplateRequest) =>
    request<PageResult<EmailTemplate>>(`/v1/email-templates/list`, {
      method: "POST",
      body: envelope(body),
    }),
  getTemplate: (id: string) =>
    request<EmailTemplate>(`/v1/email-templates/${id}`),
  createTemplate: (body: SaveEmailTemplateRequest) =>
    request<EmailTemplate>(`/v1/email-templates`, {
      method: "POST",
      body: envelope(body),
    }),
  editTemplate: (id: string, body: SaveEmailTemplateRequest & { version: number }) =>
    request<EmailTemplate>(`/v1/email-templates/${id}/edit`, {
      method: "POST",
      body: envelope(body),
    }),
  activateTemplate: (id: string) =>
    request<EmailTemplate>(`/v1/email-templates/${id}/activate`, {
      method: "POST",
    }),
  deactivateTemplate: (id: string) =>
    request<EmailTemplate>(`/v1/email-templates/${id}/deactivate`, {
      method: "POST",
    }),
  deleteTemplate: (id: string) =>
    request<void>(`/v1/email-templates/${id}/delete`, {
      method: "POST",
    }),
  previewTemplate: (body: EmailTemplatePreviewRequest) =>
    request<EmailTemplatePreview>(`/v1/email-templates/preview`, {
      method: "POST",
      body: envelope(body),
    }),

  // ---- email logs ----
  listLogs: (body: ListEmailLogRequest) =>
    request<PageResult<EmailLog>>(`/v1/email-logs/list`, {
      method: "POST",
      body: envelope(body),
    }),
  getLog: (id: string) => request<EmailLogDetail>(`/v1/email-logs/${id}`),
};
