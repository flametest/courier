package sweeper

import (
	"context"
	"fmt"
	"time"

	"github.com/flametest/courier/internal/config"
	"github.com/flametest/courier/internal/constant/enum"
	"github.com/flametest/courier/internal/infra/repository"
	"github.com/flametest/courier/internal/service/taskd"
	log "github.com/flametest/vita/vlog"
)

// Sweeper is the outbox compensation loop. Two passes per tick:
//
//   - re-register: init rows that never got a taskd task id (taskd was down at
//     accept time, or the SetTaskID write was lost). Registration is
//     idempotent per ref_id: if a previous register actually succeeded but the
//     response was lost, the existing task is looked up by ref_id instead of
//     re-created.
//   - dead-letter: init rows older than DeadLetterAfter are marked
//     fail/retry_exhausted. Without this pass, a taskd task that exhausted
//     its retries leaves the row in init forever and the logs page
//     accumulates zombie rows nobody converges.
type Sweeper struct {
	emailCfg config.EmailConfig
	logRepo  repository.EmailLogRepository
	taskdCli *taskd.Client
}

func New(emailCfg config.EmailConfig, logRepo repository.EmailLogRepository, taskdCli *taskd.Client) *Sweeper {
	return &Sweeper{emailCfg: emailCfg, logRepo: logRepo, taskdCli: taskdCli}
}

// Run blocks until ctx is done; start it in a goroutine from main.
func (s *Sweeper) Run(ctx context.Context) {
	ticker := time.NewTicker(s.emailCfg.SweepInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.deadLetter(ctx)
			s.reRegister(ctx)
		}
	}
}

// deadLetter gives up on rows stuck in init past DeadLetterAfter. MarkFailed
// is guarded by status='init', so a concurrent delivery racing this pass
// cannot be overwritten and vice versa.
func (s *Sweeper) deadLetter(ctx context.Context) {
	cutoff := time.Now().Add(-s.emailCfg.DeadLetterAfter)
	rows, err := s.logRepo.ListStaleInitRows(ctx, cutoff, s.emailCfg.SweepBatchSize)
	if err != nil {
		log.Error().Any("error", err.Error()).Msg("sweeper: list dead-letter candidates failed")
		return
	}
	if len(rows) == 0 {
		return
	}
	log.Warn().Any("count", len(rows)).Msg("sweeper: dead-lettering stale init rows")
	for _, row := range rows {
		msg := fmt.Sprintf(
			"row stuck in init for more than %s (task_id=%q, last error_code=%q); giving up",
			s.emailCfg.DeadLetterAfter, row.TaskID, row.ErrorCode)
		if err := s.logRepo.MarkFailed(ctx, row.Id, enum.ErrCodeRetryExhausted, msg); err != nil {
			// ConflictError means the row reached a terminal state between
			// the list and this update — the happy path of the race.
			log.Debug().Any("log_id", row.Id).Any("error", err.Error()).Msg("sweeper: dead-letter skip")
		}
	}
}

func (s *Sweeper) reRegister(ctx context.Context) {
	cutoff := time.Now().Add(-s.emailCfg.SweepGracePeriod)
	rows, err := s.logRepo.ListSweepCandidates(ctx, cutoff, s.emailCfg.SweepBatchSize)
	if err != nil {
		log.Error().Any("error", err.Error()).Msg("sweeper: list candidates failed")
		return
	}
	if len(rows) == 0 {
		return
	}
	log.Info().Any("count", len(rows)).Msg("sweeper: re-registering orphaned email tasks")
	for _, row := range rows {
		taskID, err := s.taskdCli.RegisterEmailTask(ctx, row.Id)
		if err != nil {
			// The task may already exist (register succeeded but the response
			// was lost); fall back to looking it up by ref_id.
			if existing, ferr := s.taskdCli.FindTaskByRefID(ctx, row.Id); ferr == nil && existing != "" {
				taskID = existing
				err = nil
			}
		}
		if err != nil {
			log.Warn().Any("log_id", row.Id).Any("error", err.Error()).
				Msg("sweeper: register failed, will retry next tick")
			continue
		}
		if err := s.logRepo.SetTaskID(ctx, row.Id, taskID); err != nil {
			log.Error().Any("error", err.Error()).Msg("sweeper: set task id failed")
		}
	}
}
