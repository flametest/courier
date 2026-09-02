package repository

import (
	"context"
	"strings"
	"time"

	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/model"
	"github.com/flametest/vita/verrors"
	"gorm.io/gorm"
)

// EmailLogFilter narrows List/Count. Search matches recipients, subject and
// template name (case-insensitive substring).
type EmailLogFilter struct {
	Status      *enum.EmailLogStatus
	TemplateID  *string
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	Search      string
}

type EmailLogRepository interface {
	Create(ctx context.Context, log *model.EmailLog) error
	GetById(ctx context.Context, id string) (*model.EmailLog, error)
	List(ctx context.Context, filter EmailLogFilter, limit, offset int) ([]*model.EmailLog, error)
	Count(ctx context.Context, filter EmailLogFilter) (int64, error)
	// SetTaskID records the taskd task id for an outbox row (best-effort).
	SetTaskID(ctx context.Context, id, taskID string) error
	// MarkSuccess flips init -> success, stores the provider message id and
	// clears the rendered content. Guarded by status='init' so a late duplicate
	// callback cannot overwrite a terminal row.
	MarkSuccess(ctx context.Context, id, providerMessageID string) error
	// MarkFailed flips init -> fail (terminal) and clears the content.
	MarkFailed(ctx context.Context, id, errorCode, errorMessage string) error
	// RecordTransientError keeps the row in init but refreshes the error fields,
	// so the UI shows the last deferral reason while the task retries. It does
	// not count as a delivery attempt (register failure, deferral, ...).
	RecordTransientError(ctx context.Context, id, errorCode, errorMessage string) error
	// RecordFailedAttempt records a real, failed delivery attempt: it
	// increments attempt_count, snapshots the previous error fields into
	// last_error_* (so history survives a later success) and stores the new
	// error. The row stays in init for the taskd task to retry.
	RecordFailedAttempt(ctx context.Context, id, errorCode, errorMessage string) error
	// ListSweepCandidates returns init rows whose taskd task was never
	// registered (task_id = '') and that have aged past cutoff.
	ListSweepCandidates(ctx context.Context, cutoff time.Time, limit int) ([]*model.EmailLog, error)
	// ListStaleInitRows returns init rows older than cutoff regardless of
	// task state — the dead-letter pass gives up on them (fail /
	// retry_exhausted) so init cannot accumulate forever when a taskd task
	// exhausts its retries or a row is otherwise abandoned.
	ListStaleInitRows(ctx context.Context, cutoff time.Time, limit int) ([]*model.EmailLog, error)
	// CountRecipientsInWindow sums to+cc+bcc recipients of all rows for a
	// provider since the given time, excluding rows rejected for quota and
	// (when excludeLogID is non-empty) the given row itself. This is the
	// rolling-hour quota counter; counting in SQL keeps it correct across
	// multiple courier instances. The exclusion lets the executor ask
	// "is there headroom besides the row I am about to send" without the
	// row blocking itself.
	CountRecipientsInWindow(ctx context.Context, providerID string, since time.Time, excludeLogID string) (int64, error)
}

type emailLogRepositoryImpl struct {
	db *gorm.DB
}

func NewEmailLogRepository(db *gorm.DB) EmailLogRepository {
	return &emailLogRepositoryImpl{db: db}
}

func (r *emailLogRepositoryImpl) Create(ctx context.Context, log *model.EmailLog) error {
	return r.db.WithContext(ctx).Create(log).Error
}

func (r *emailLogRepositoryImpl) GetById(ctx context.Context, id string) (*model.EmailLog, error) {
	var log model.EmailLog
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&log).Error; err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *emailLogRepositoryImpl) List(ctx context.Context, filter EmailLogFilter, limit, offset int) ([]*model.EmailLog, error) {
	limit, offset = clampPaging(limit, offset)
	q := applyLogFilter(r.db.WithContext(ctx), filter).
		Order("created_at DESC").Limit(limit).Offset(offset)
	var out []*model.EmailLog
	return out, q.Find(&out).Error
}

func (r *emailLogRepositoryImpl) Count(ctx context.Context, filter EmailLogFilter) (int64, error) {
	q := applyLogFilter(r.db.WithContext(ctx).Model(&model.EmailLog{}), filter)
	var n int64
	return n, q.Count(&n).Error
}

func (r *emailLogRepositoryImpl) SetTaskID(ctx context.Context, id, taskID string) error {
	return r.db.WithContext(ctx).Model(&model.EmailLog{}).
		Where("id = ?", id).
		Update("task_id", taskID).Error
}

func (r *emailLogRepositoryImpl) MarkSuccess(ctx context.Context, id, providerMessageID string) error {
	res := r.db.WithContext(ctx).Model(&model.EmailLog{}).
		Where("id = ? AND status = ?", id, enum.EmailLogStatusInit).
		Updates(map[string]interface{}{
			"status":              enum.EmailLogStatusSuccess,
			"provider_message_id": providerMessageID,
			"content":             "",
			"error_code":          "",
			"error_message":       "",
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return verrors.ConflictError("email log " + id + " not in init state")
	}
	return nil
}

func (r *emailLogRepositoryImpl) MarkFailed(ctx context.Context, id, errorCode, errorMessage string) error {
	res := r.db.WithContext(ctx).Model(&model.EmailLog{}).
		Where("id = ? AND status = ?", id, enum.EmailLogStatusInit).
		Updates(map[string]interface{}{
			"status":        enum.EmailLogStatusFail,
			"error_code":    errorCode,
			"error_message": errorMessage,
			"content":       "",
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return verrors.ConflictError("email log " + id + " not in init state")
	}
	return nil
}

func (r *emailLogRepositoryImpl) RecordTransientError(ctx context.Context, id, errorCode, errorMessage string) error {
	return r.db.WithContext(ctx).Model(&model.EmailLog{}).
		Where("id = ? AND status = ?", id, enum.EmailLogStatusInit).
		Updates(map[string]interface{}{
			"error_code":    errorCode,
			"error_message": errorMessage,
		}).Error
}

func (r *emailLogRepositoryImpl) RecordFailedAttempt(ctx context.Context, id, errorCode, errorMessage string) error {
	return r.db.WithContext(ctx).Model(&model.EmailLog{}).
		Where("id = ? AND status = ?", id, enum.EmailLogStatusInit).
		Updates(map[string]interface{}{
			"attempt_count":      gorm.Expr("attempt_count + 1"),
			"last_error_code":    gorm.Expr("error_code"),
			"last_error_message": gorm.Expr("error_message"),
			"error_code":         errorCode,
			"error_message":      errorMessage,
		}).Error
}

func (r *emailLogRepositoryImpl) ListSweepCandidates(ctx context.Context, cutoff time.Time, limit int) ([]*model.EmailLog, error) {
	var out []*model.EmailLog
	err := r.db.WithContext(ctx).
		Where("status = ? AND task_id = '' AND created_at < ?", enum.EmailLogStatusInit, cutoff).
		Order("created_at ASC").
		Limit(limit).
		Find(&out).Error
	return out, err
}

func (r *emailLogRepositoryImpl) ListStaleInitRows(ctx context.Context, cutoff time.Time, limit int) ([]*model.EmailLog, error) {
	var out []*model.EmailLog
	err := r.db.WithContext(ctx).
		Where("status = ? AND created_at < ?", enum.EmailLogStatusInit, cutoff).
		Order("created_at ASC").
		Limit(limit).
		Find(&out).Error
	return out, err
}

func (r *emailLogRepositoryImpl) CountRecipientsInWindow(ctx context.Context, providerID string, since time.Time, excludeLogID string) (int64, error) {
	query := `
SELECT COALESCE(SUM(jsonb_array_length(to_emails)
       + COALESCE(jsonb_array_length(cc_emails), 0)
       + COALESCE(jsonb_array_length(bcc_emails), 0)), 0)
FROM email_log
WHERE provider_id = ?
  AND deleted_at IS NULL
  AND created_at >= ?
  AND (error_code IS NULL OR error_code <> ?)`
	args := []any{providerID, since, enum.ErrCodeQuotaExceeded}
	if excludeLogID != "" {
		query += " AND id <> ?"
		args = append(args, excludeLogID)
	}
	var n int64
	return n, r.db.WithContext(ctx).Raw(query, args...).Scan(&n).Error
}

func applyLogFilter(q *gorm.DB, f EmailLogFilter) *gorm.DB {
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if f.TemplateID != nil && *f.TemplateID != "" {
		q = q.Where("template_id = ?", *f.TemplateID)
	}
	if f.CreatedFrom != nil {
		q = q.Where("created_at >= ?", *f.CreatedFrom)
	}
	if f.CreatedTo != nil {
		q = q.Where("created_at <= ?", *f.CreatedTo)
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		like := "%" + strings.ToLower(s) + "%"
		q = q.Where(
			"LOWER(to_emails::text) LIKE ? OR LOWER(cc_emails::text) LIKE ? OR LOWER(bcc_emails::text) LIKE ? OR LOWER(subject) LIKE ? OR LOWER(template_name) LIKE ? OR LOWER(service_name) LIKE ?",
			like, like, like, like, like, like)
	}
	return q
}
