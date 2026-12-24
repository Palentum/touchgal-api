package syncsvc

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
	"github.com/touchgal/developer/backend/internal/config"
	"github.com/touchgal/developer/backend/internal/model"
)

const fullSyncRetryInterval = time.Minute

type syncRunner interface {
	Run(ctx context.Context, mode string) (*model.SyncRun, error)
}

type Scheduler struct {
	cron *cron.Cron
}

func StartScheduler(ctx context.Context, cfg config.Config, service *Service, log zerolog.Logger) (*Scheduler, error) {
	if service == nil {
		log.Debug().Msg("sync scheduler disabled: service unavailable")
		return &Scheduler{}, nil
	}
	if !cfg.EnableSyncWorker {
		log.Debug().Msg("sync scheduler disabled by config")
		return &Scheduler{}, nil
	}
	c := cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)))
	if cfg.SyncIntervalMinutes > 0 {
		spec := fmt.Sprintf("@every %dm", cfg.SyncIntervalMinutes)
		if _, err := c.AddFunc(spec, func() { runIncremental(ctx, service, log) }); err != nil {
			return nil, err
		}
		log.Debug().Str("mode", ModeIncremental).Int("interval_minutes", cfg.SyncIntervalMinutes).Msg("sync scheduled")
	}
	if cfg.SyncFullIntervalHours > 0 {
		spec := fmt.Sprintf("@every %dh", cfg.SyncFullIntervalHours)
		if _, err := c.AddFunc(spec, func() { runFull(ctx, service, fullSyncRetryInterval, log) }); err != nil {
			return nil, err
		}
		log.Debug().Str("mode", ModeFull).Int("interval_hours", cfg.SyncFullIntervalHours).Msg("sync scheduled")
	}
	c.Start()
	log.Debug().Msg("sync scheduler started")
	return &Scheduler{cron: c}, nil
}

func (s *Scheduler) Stop() {
	if s != nil && s.cron != nil {
		s.cron.Stop()
	}
}

// 冲突时直接跳过：正在运行的同步或下一轮 incremental 会覆盖这段变更。
func runIncremental(ctx context.Context, runner syncRunner, log zerolog.Logger) {
	run, err := runner.Run(ctx, ModeIncremental)
	if errors.Is(err, model.ErrSyncRunning) {
		log.Info().Str("mode", ModeIncremental).Msg("sync skipped: another run is in progress")
		return
	}
	logRunResult(ModeIncremental, run, err, log)
}

// full 的间隔通常是 incremental 的整数倍，两者会在同一时刻触发。只有 full 会标记主站已删除的条目，
// 因此冲突时必须等待重试，不能跳过到下一个 full 周期。
func runFull(ctx context.Context, runner syncRunner, retryInterval time.Duration, log zerolog.Logger) {
	waiting := false
	for {
		run, err := runner.Run(ctx, ModeFull)
		if !errors.Is(err, model.ErrSyncRunning) {
			logRunResult(ModeFull, run, err, log)
			return
		}
		if !waiting {
			waiting = true
			log.Info().Str("mode", ModeFull).Dur("retry_interval", retryInterval).Msg("sync waiting: another run is in progress")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(retryInterval):
		}
	}
}

func logRunResult(mode string, run *model.SyncRun, err error, log zerolog.Logger) {
	if err != nil {
		log.Error().Err(err).Str("mode", mode).Msg("sync failed")
		return
	}
	log.Info().Str("mode", mode).Str("status", run.Status).Int("games", run.GamesUpserted).Msg("sync finished")
}
