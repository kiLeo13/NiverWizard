package cron

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-co-op/gocron/v2"
)

type Job struct {
	Name     string
	Schedule *Schedule
	Run      func(ctx context.Context) error
}

type Runner struct {
	scheduler gocron.Scheduler
	logger    *slog.Logger
	ctx       context.Context
	cancel    context.CancelFunc
}

func NewRunner(
	parent context.Context,
	logger *slog.Logger,
	loc *time.Location,
	stopTimeout time.Duration,
) (*Runner, error) {
	if parent == nil {
		parent = context.Background()
	}
	if logger == nil {
		logger = slog.Default()
	}
	if loc == nil {
		loc = time.UTC
	}
	if stopTimeout <= 0 {
		stopTimeout = 10 * time.Second
	}

	s, err := gocron.NewScheduler(
		gocron.WithLocation(loc),
		gocron.WithStopTimeout(stopTimeout),
		gocron.WithGlobalJobOptions(
			gocron.WithSingletonMode(gocron.LimitModeReschedule),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("create cron scheduler: %w", err)
	}

	ctx, cancel := context.WithCancel(parent)
	return &Runner{
		scheduler: s,
		logger:    logger,
		ctx:       ctx,
		cancel:    cancel,
	}, nil
}

func (r *Runner) Register(jobs ...*Job) error {
	for _, job := range jobs {
		if job.Name == "" {
			return fmt.Errorf("cron job: empty Name")
		}
		if job.Schedule.expr == "" {
			return fmt.Errorf("cron job %q: empty Schedule", job.Name)
		}
		if job.Run == nil {
			return fmt.Errorf("cron job %q: nil Run function", job.Name)
		}

		_, err := r.scheduler.NewJob(
			gocron.CronJob(job.Schedule.expr, job.Schedule.withSeconds),
			gocron.NewTask(func() {
				r.run(job)
			}),
			gocron.WithName(job.Name),
		)
		if err != nil {
			return fmt.Errorf("register cron job %q (%s): %w", job.Name, job.Schedule, err)
		}

		r.logger.Info("cron job registered", "job", job.Name, "schedule", job.Schedule.String())
	}
	return nil
}

func (r *Runner) run(job *Job) {
	start := time.Now()
	defer func() {
		if rec := recover(); rec != nil {
			r.logger.Error("cron job panicked", "job", job.Name, "panic", rec, "duration", time.Since(start))
		}
	}()

	r.logger.Debug("cron job started", "job", job.Name)
	if err := job.Run(r.ctx); err != nil {
		r.logger.Error("cron job failed", "job", job.Name, "error", err, "duration", time.Since(start))
		return
	}
	r.logger.Debug("cron job finished", "job", job.Name, "duration", time.Since(start))
}

func (r *Runner) Start() {
	r.scheduler.Start()
}

func (r *Runner) Shutdown() error {
	r.cancel()
	return r.scheduler.Shutdown()
}
