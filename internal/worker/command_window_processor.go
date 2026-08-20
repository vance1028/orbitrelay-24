package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

type CommandWindowJob struct {
	ID          string
	Attempts    int
	MaxAttempts int
}
type CommandWindowExecutor interface {
	Execute(context.Context, CommandWindowJob) error
}

type CommandWindowProcessor struct {
	executor CommandWindowExecutor
	policy   RetryPolicy
	logger   *slog.Logger
	metrics  *Metrics
}

func NewCommandWindowProcessor(executor CommandWindowExecutor, policy RetryPolicy, logger *slog.Logger, metrics *Metrics) *CommandWindowProcessor {
	if logger == nil {
		logger = slog.Default()
	}
	if metrics == nil {
		metrics = &Metrics{}
	}
	return &CommandWindowProcessor{executor: executor, policy: policy, logger: logger, metrics: metrics}
}

func (p *CommandWindowProcessor) Process(ctx context.Context, job CommandWindowJob) error {
	if job.ID == "" {
		return fmt.Errorf("command_window job id is required")
	}
	if p.executor == nil {
		return fmt.Errorf("command_window executor is nil")
	}
	policy := p.policy
	if job.MaxAttempts > 0 && policy.Attempts > job.MaxAttempts {
		policy.Attempts = job.MaxAttempts
	}
	start := time.Now()
	err := RunWithRetry(ctx, policy, func(callCtx context.Context) error { job.Attempts++; return p.executor.Execute(callCtx, job) })
	p.metrics.RecordRun()
	if err != nil {
		p.metrics.RecordFailure()
		p.logger.Error("command_window job failed", "command_window_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start), "error", err)
		return err
	}
	p.logger.Info("command_window job completed", "command_window_id", job.ID, "attempts", job.Attempts, "duration", time.Since(start))
	return nil
}
