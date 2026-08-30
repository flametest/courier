package sweeper

import (
	"context"
	"time"

	"github.com/flametest/courier/internal/config"
	"github.com/flametest/courier/internal/infra/repository"
	"github.com/flametest/courier/internal/service/taskd"
	log "github.com/flametest/vita/vlog"
)

// Sweeper is the outbox compensation loop: it re-registers email_log rows that
// were accepted (status=init) but never got a taskd task id — e.g. taskd was
// down at accept time. Registration is idempotent per ref_id: if a previous
// register actually succeeded but the response was lost, the existing task is
// looked up by ref_id instead of re-created.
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
			s.sweepOnce(ctx)
		}
	}
}

func (s *Sweeper) sweepOnce(ctx context.Context) {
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
