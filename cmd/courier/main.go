package main

import (
	"context"
	"flag"
	"os/signal"
	"syscall"
	"time"

	"github.com/flametest/courier/internal/api"
	"github.com/flametest/courier/internal/config"
	"github.com/flametest/courier/internal/container"
	"github.com/flametest/courier/internal/service/taskd"
	"github.com/flametest/courier/internal/sweeper"
	"github.com/flametest/vita/verrors"
	"github.com/flametest/vita/vlog"
	"github.com/flametest/vita/vserver"
)

var cfgFile = flag.String("config", "deploy/server-config.yaml", "config file")

func main() {
	flag.Parse()
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
		syscall.SIGQUIT,
		syscall.SIGHUP,
	)
	defer stop()

	cfg, err := config.ParseConfig(*cfgFile)
	if err != nil {
		panic(err)
	}
	verrors.Initialize(cfg.AppConfig.Name)
	log.InitLogger(log.ZerologType, cfg.AppConfig.Name, cfg.LogLevel)
	log.Info().Msg("starting courier")

	c, err := container.NewContainer(cfg)
	if err != nil {
		panic(err)
	}

	// Readiness gate: the HTTP server is "ready" only when the DB is reachable.
	ready := func(ctx context.Context) error {
		sqlDB, err := c.GetDB().DB()
		if err != nil {
			return err
		}
		return sqlDB.PingContext(ctx)
	}
	srv, err := vserver.NewEchoServer(ctx, &cfg.AppConfig, vserver.WithMetrics(), vserver.WithReadinessCheck(ready))
	if err != nil {
		panic(err)
	}

	emailCfg := cfg.ResolveEmailConfig()
	taskdCfg := cfg.ResolveTaskdConfig()
	taskdClient := taskd.NewClient(taskdCfg)
	app := api.NewApp(c, taskdClient, taskdCfg, emailCfg)
	srv.Register(app.Router)
	go func() {
		_ = srv.Start(ctx)
	}()

	// Outbox sweeper: re-registers accepted emails that never got a taskd task.
	// Skipped in sync mode, which has no outbox.
	if emailCfg.Async {
		sw := sweeper.New(emailCfg, c.GetRepository().GetEmailLogRepo(), taskdClient)
		go sw.Run(ctx)
		log.Info().
			Any("interval", emailCfg.SweepInterval.String()).
			Any("grace_period", emailCfg.SweepGracePeriod.String()).
			Msg("outbox sweeper started")
	}

	<-ctx.Done()

	log.Info().Msg("shutting down gracefully...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Any("error", err).Msg("Server forced to shutdown")
	}
	log.Info().Msg("Server exiting")
}
