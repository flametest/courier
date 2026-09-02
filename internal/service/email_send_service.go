package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/flametest/courier/internal/config"
	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/container"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/courier/internal/service/sender"
	"github.com/flametest/courier/internal/service/taskd"
	"github.com/flametest/courier/pkg/dto"
	"github.com/flametest/vita/verrors"
	log "github.com/flametest/vita/vlog"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ExecuteOutcome drives the taskd callback response:
// Done -> 200 (task succeeded, email reached a terminal state),
// Retry -> 503 (transient failure, taskd reschedules with backoff),
// NotFound -> 404 (log row gone, taskd marks the task dead).
type ExecuteOutcome int

const (
	ExecuteDone ExecuteOutcome = iota
	ExecuteRetry
	ExecuteNotFound
)

const testSendServiceName = "email-provider-test"

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

type EmailSendService interface {
	SendEmail(ctx context.Context, body *dto.SendEmailBody) (*dto.SendEmailResp, error)
	ExecuteEmail(ctx context.Context, logID string) (ExecuteOutcome, error)
	TestProvider(ctx context.Context, providerID, toEmail string) (*dto.SendEmailResp, error)
}

type emailSendServiceImpl struct {
	container       container.Container
	taskdClient     *taskd.Client
	emailCfg        config.EmailConfig
	templateService EmailTemplateService
	providerService EmailProviderService
}

func NewEmailSendService(
	c container.Container,
	taskdClient *taskd.Client,
	emailCfg config.EmailConfig,
	templateService EmailTemplateService,
	providerService EmailProviderService,
) EmailSendService {
	return &emailSendServiceImpl{
		container:       c,
		taskdClient:     taskdClient,
		emailCfg:        emailCfg,
		templateService: templateService,
		providerService: providerService,
	}
}

// SendEmail accepts a send request. The synchronous part validates, renders
// and persists an init log row; the actual delivery is delegated to taskd
// (async mode) or performed inline (sync mode, for local debugging).
func (s *emailSendServiceImpl) SendEmail(ctx context.Context, body *dto.SendEmailBody) (*dto.SendEmailResp, error) {
	to, err := normalizeEmails(body.ToEmails)
	if err != nil {
		return nil, verrors.BadRequestError("invalid to_emails: " + err.Error())
	}
	cc, err := normalizeEmails(body.CcEmails)
	if err != nil {
		return nil, verrors.BadRequestError("invalid cc_emails: " + err.Error())
	}
	bcc, err := normalizeEmails(body.BccEmails)
	if err != nil {
		return nil, verrors.BadRequestError("invalid bcc_emails: " + err.Error())
	}
	if len(to) == 0 {
		return nil, verrors.BadRequestError("at least one recipient is required")
	}
	contentType := enum.ContentType(body.ContentType)
	if contentType == "" {
		contentType = enum.ContentTypeHTML
	}
	if !contentType.Valid() {
		return nil, verrors.BadRequestError("invalid content_type " + body.ContentType)
	}

	logRepo := s.container.GetRepository().GetEmailLogRepo()
	var templateIDPtr *string
	if _, err := uuid.Parse(body.TemplateID); err == nil {
		id := body.TemplateID
		templateIDPtr = &id
	}

	// failLog persists a terminal-failure row (best-effort) before returning
	// the HTTP error, so every rejected send stays visible on the logs page.
	// tpl/provider are snapshotted when already resolved at failure time.
	failLog := func(code string, httpErr *verrors.Error, tpl *model.EmailTemplate, provider *model.EmailProvider) error {
		row := &model.EmailLog{
			Status:       enum.EmailLogStatusFail,
			TemplateID:   templateIDPtr,
			ToEmails:     to,
			CcEmails:     cc,
			BccEmails:    bcc,
			ContentType:  contentType,
			ErrorCode:    code,
			ErrorMessage: httpErr.ErrMsg(),
			ServiceName:  body.ServiceName,
		}
		if tpl != nil {
			row.TemplateName = tpl.Name
		}
		if provider != nil {
			row.ProviderID = &provider.Id
			row.ProviderName = provider.Name
			row.FromEmail = provider.FromEmail
			row.FromName = provider.FromName
		}
		if err := logRepo.Create(ctx, row); err != nil {
			logAuditFailure(err)
		}
		return httpErr
	}

	// 1. Template must exist and be active.
	tpl, err := s.templateService.GetTemplate(ctx, body.TemplateID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || isNotFound(err) {
			return nil, failLog(enum.ErrCodeTemplateNotFound,
				verrors.NotFoundError(fmt.Sprintf("email template %s not found", body.TemplateID)), nil, nil)
		}
		return nil, err
	}
	if tpl.Status != enum.TemplateStatusActive {
		return nil, failLog(enum.ErrCodeTemplateNotActive,
			verrors.BadRequestError(fmt.Sprintf("email template %s is not active (status: %s)", tpl.Id, tpl.Status)), tpl, nil)
	}

	// 2. Render with the request params.
	subject, content, err := s.templateService.RenderSubjectContent(ctx, tpl.SubjectTemplate, tpl.ContentTemplate, body.Params)
	if err != nil {
		return nil, failLog(enum.ErrCodeRenderFailed,
			verrors.BadRequestError("render template failed: "+err.Error()), tpl, nil)
	}

	// 3. Provider: explicit id or a random active one.
	senderImpl, provider, err := s.providerService.PickSender(ctx, body.ProviderID)
	if err != nil {
		code := enum.ErrCodeProviderUnavailable
		if isNotFound(err) {
			code = enum.ErrCodeProviderNotFound
		}
		return nil, failLog(code, toVerrorsError(err), tpl, nil)
	}

	// 4. Rolling-hour quota: count recipients already consumed by this
	// provider in the last hour (quota-rejected rows are excluded in SQL).
	if provider.HourlyQuota != nil {
		requested := len(to) + len(cc) + len(bcc)
		used, err := logRepo.CountRecipientsInWindow(ctx, provider.Id, time.Now().Add(-time.Hour), "")
		if err != nil {
			return nil, err
		}
		if used+int64(requested) > int64(*provider.HourlyQuota) {
			return nil, failLog(enum.ErrCodeQuotaExceeded, rateLimitedError(fmt.Sprintf(
				"email provider %s hourly quota exceeded: used %d recipients, requested %d, limit %d",
				provider.Name, used, requested, *provider.HourlyQuota)), tpl, provider)
		}
	}

	// 5. Persist the init row with the rendered content (cleared on terminal).
	row := &model.EmailLog{
		Status:       enum.EmailLogStatusInit,
		TemplateID:   templateIDPtr,
		TemplateName: tpl.Name,
		ProviderID:   &provider.Id,
		ProviderName: provider.Name,
		FromEmail:    provider.FromEmail,
		FromName:     provider.FromName,
		ToEmails:     to,
		CcEmails:     cc,
		BccEmails:    bcc,
		Subject:      subject,
		Content:      content,
		ContentType:  contentType,
		ServiceName:  body.ServiceName,
	}
	if err := logRepo.Create(ctx, row); err != nil {
		return nil, err
	}

	resp := &dto.SendEmailResp{LogID: row.Id, Status: string(enum.EmailLogStatusInit)}

	// 6. Deliver.
	if s.emailCfg.Async {
		taskID, err := s.taskdClient.RegisterEmailTask(ctx, row.Id)
		if err != nil {
			// Not fatal: the sweeper re-registers rows without a task id.
			_ = logRepo.RecordTransientError(ctx, row.Id, enum.ErrCodeTaskdRegisterFailed, err.Error())
			return resp, nil
		}
		if err := logRepo.SetTaskID(ctx, row.Id, taskID); err != nil {
			logAuditFailure(err)
		}
		return resp, nil
	}

	s.deliver(ctx, row, provider, senderImpl)
	resp.Status = string(row.Status)
	if row.ProviderMessageID != "" {
		resp.ProviderMessageID = row.ProviderMessageID
	}
	return resp, nil
}

// ExecuteEmail runs one delivery attempt for a taskd callback. Idempotency is
// guarded by the status='init' conditional updates: a duplicate callback finds
// a terminal row and returns Done without re-sending.
func (s *emailSendServiceImpl) ExecuteEmail(ctx context.Context, logID string) (ExecuteOutcome, error) {
	logRepo := s.container.GetRepository().GetEmailLogRepo()
	row, err := logRepo.GetById(ctx, logID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ExecuteNotFound, nil
		}
		return ExecuteRetry, err
	}
	if row.Status != enum.EmailLogStatusInit {
		return ExecuteDone, nil
	}

	provider, err := s.providerService.GetProvider(ctx, derefOrEmpty(row.ProviderID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// The provider disappeared while the email was queued; retrying
			// would never fix it.
			if markErr := logRepo.MarkFailed(ctx, row.Id, enum.ErrCodeProviderDeleted, err.Error()); markErr != nil {
				logAuditFailure(markErr)
			}
			return ExecuteDone, nil
		}
		return ExecuteRetry, err
	}
	// A deactivated provider keeps its queued mail pending (503 -> taskd
	// retries) instead of failing it: deactivation is usually temporary
	// (credential rotation, traffic switch) and reactivating should resume
	// the backlog. Rows that outlive DeadLetterAfter are failed by the
	// sweeper's dead-letter pass.
	if provider.Status != enum.ProviderStatusActive {
		msg := fmt.Sprintf("email provider %s is inactive; delivery deferred", provider.Name)
		_ = logRepo.RecordTransientError(ctx, row.Id, enum.ErrCodeProviderInactive, msg)
		return ExecuteRetry, nil
	}
	// Execution-time backpressure: re-check the rolling-hour quota excluding
	// this row (it already claimed its share at accept time). Without this, a
	// provider outage followed by recovery would let the whole retry backlog
	// through at once and the hourly quota would only ever bite at accept.
	if provider.HourlyQuota != nil {
		used, err := logRepo.CountRecipientsInWindow(ctx, provider.Id, time.Now().Add(-time.Hour), row.Id)
		if err != nil {
			return ExecuteRetry, err
		}
		if used+int64(row.RecipientCount()) > int64(*provider.HourlyQuota) {
			msg := fmt.Sprintf(
				"email provider %s hourly quota saturated at execution: used %d recipients (excl. this), requested %d, limit %d; deferred",
				provider.Name, used, row.RecipientCount(), *provider.HourlyQuota)
			_ = logRepo.RecordTransientError(ctx, row.Id, enum.ErrCodeQuotaDeferred, msg)
			return ExecuteRetry, nil
		}
	}
	senderImpl, err := s.providerService.SenderFor(provider)
	if err != nil {
		if markErr := logRepo.MarkFailed(ctx, row.Id, enum.ErrCodeProviderUnsupported, err.Error()); markErr != nil {
			logAuditFailure(markErr)
		}
		return ExecuteDone, nil
	}

	return s.deliver(ctx, row, provider, senderImpl), nil
}

// deliver performs one send attempt and converges the row: success (terminal),
// fail (terminal), or init with refreshed error fields (transient -> the taskd
// task retries). The outcome is also reflected into the row struct so callers
// can build responses from it.
func (s *emailSendServiceImpl) deliver(ctx context.Context, row *model.EmailLog, provider *model.EmailProvider, senderImpl sender.EmailSender) ExecuteOutcome {
	logRepo := s.container.GetRepository().GetEmailLogRepo()
	msg := sender.Message{
		FromEmail:   provider.FromEmail,
		FromName:    provider.FromName,
		ReplyTo:     provider.ReplyTo,
		ToEmails:    row.ToEmails,
		CcEmails:    row.CcEmails,
		BccEmails:   row.BccEmails,
		Subject:     row.Subject,
		Content:     row.Content,
		ContentType: row.ContentType,
	}
	messageID, err := senderImpl.Send(ctx, msg, provider)
	if err == nil {
		if markErr := logRepo.MarkSuccess(ctx, row.Id, messageID); markErr != nil {
			logAuditFailure(markErr)
			return ExecuteDone
		}
		row.Status = enum.EmailLogStatusSuccess
		row.ProviderMessageID = messageID
		return ExecuteDone
	}
	msgStr := err.Error()
	if sender.IsRetryable(err) {
		if updErr := logRepo.RecordFailedAttempt(ctx, row.Id, enum.ErrCodeProviderUnavailable, msgStr); updErr != nil {
			logAuditFailure(updErr)
		}
		row.Status = enum.EmailLogStatusInit
		row.ErrorCode = enum.ErrCodeProviderUnavailable
		row.ErrorMessage = msgStr
		row.AttemptCount++
		return ExecuteRetry
	}
	if markErr := logRepo.MarkFailed(ctx, row.Id, enum.ErrCodeSendFailed, msgStr); markErr != nil {
		logAuditFailure(markErr)
	}
	row.Status = enum.EmailLogStatusFail
	row.ErrorCode = enum.ErrCodeSendFailed
	row.ErrorMessage = msgStr
	row.Content = ""
	return ExecuteDone
}

// TestProvider sends a fixed connectivity-test email synchronously, bypassing
// templates, quota and taskd. Providers do not need to be active yet — the
// point is to verify one before activating it.
func (s *emailSendServiceImpl) TestProvider(ctx context.Context, providerID, toEmail string) (*dto.SendEmailResp, error) {
	to, err := normalizeEmails([]string{toEmail})
	if err != nil || len(to) == 0 {
		return nil, verrors.BadRequestError("invalid to_email: " + toEmail)
	}
	provider, err := s.providerService.GetProvider(ctx, providerID)
	if err != nil {
		return nil, err
	}
	senderImpl, err := s.providerService.SenderFor(provider)
	if err != nil {
		return nil, err
	}

	subject := "Courier email provider test"
	content := fmt.Sprintf(
		"<p>This is a connectivity test email from the courier notification service (provider: %s).</p>",
		provider.Name)

	row := &model.EmailLog{
		Status:       enum.EmailLogStatusInit,
		ProviderID:   &provider.Id,
		ProviderName: provider.Name,
		FromEmail:    provider.FromEmail,
		FromName:     provider.FromName,
		ToEmails:     to,
		Subject:      subject,
		Content:      content,
		ContentType:  enum.ContentTypeHTML,
		ServiceName:  testSendServiceName,
	}
	logRepo := s.container.GetRepository().GetEmailLogRepo()
	if err := logRepo.Create(ctx, row); err != nil {
		return nil, err
	}

	messageID, err := senderImpl.Send(ctx, sender.Message{
		FromEmail:   provider.FromEmail,
		FromName:    provider.FromName,
		ReplyTo:     provider.ReplyTo,
		ToEmails:    to,
		Subject:     subject,
		Content:     content,
		ContentType: enum.ContentTypeHTML,
	}, provider)
	if err != nil {
		code := enum.ErrCodeSendFailed
		if sender.IsRetryable(err) {
			code = enum.ErrCodeProviderUnavailable
		}
		_ = logRepo.MarkFailed(ctx, row.Id, code, err.Error())
		return nil, verrors.BadRequestError(fmt.Sprintf("%s: %s", code, err.Error()))
	}
	if err := logRepo.MarkSuccess(ctx, row.Id, messageID); err != nil {
		logAuditFailure(err)
	}
	return &dto.SendEmailResp{
		LogID:             row.Id,
		Status:            string(enum.EmailLogStatusSuccess),
		ProviderMessageID: messageID,
	}, nil
}

// normalizeEmails trims, lowercases, validates and de-duplicates addresses
func normalizeEmails(in []string) ([]string, error) {
	if len(in) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, raw := range in {
		addr := strings.ToLower(strings.TrimSpace(raw))
		if addr == "" {
			continue
		}
		if !emailPattern.MatchString(addr) {
			return nil, fmt.Errorf("invalid email address %q", raw)
		}
		if _, dup := seen[addr]; dup {
			continue
		}
		seen[addr] = struct{}{}
		out = append(out, addr)
	}
	return out, nil
}

// rateLimitedError renders as HTTP 429 through the error middleware.
func rateLimitedError(msg string) *verrors.Error {
	return verrors.NewFromEchoHTTPError(errors.New(msg), http.StatusTooManyRequests)
}

func toVerrorsError(err error) *verrors.Error {
	var ve *verrors.Error
	if errors.As(err, &ve) {
		return ve
	}
	return verrors.InternalServerError(err.Error())
}

func isNotFound(err error) bool {
	var ve *verrors.Error
	if errors.As(err, &ve) {
		return ve.ErrCode() == verrors.NotFoundCode
	}
	return false
}

func derefOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Audit-path failures are best-effort by design: failing to
// record a log or a stats update must never fail the send pipeline itself.
func logAuditFailure(err error) {
	log.Error().Any("error", err.Error()).Msg("courier: best-effort log update failed")
}
