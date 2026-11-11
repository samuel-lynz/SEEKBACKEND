package services

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/workers/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/workers/repositories"
	"go.mongodb.org/mongo-driver/mongo"
)

type OutboxWorker struct {
	repo         *repositories.OutboxRepository
	db           *mongo.Database
	pollInterval time.Duration
}

func NewOutboxWorker(repo *repositories.OutboxRepository, db *mongo.Database, pollInterval time.Duration) *OutboxWorker {
	return &OutboxWorker{
		repo:         repo,
		db:           db,
		pollInterval: pollInterval,
	}
}

// StartOutboxWorker starts a background daemon that polls and processes durable outbox events reliably.
func (w *OutboxWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(w.pollInterval)
	defer ticker.Stop()

	slog.Info("starting outbox background worker daemon", "poll_interval", w.pollInterval.String())

	for {
		select {
		case <-ctx.Done():
			slog.Info("stopping outbox worker due to context cancellation")
			return
		case <-ticker.C:
			if err := w.ProcessNextJob(ctx); err != nil {
				if !errors.Is(err, mongo.ErrNoDocuments) {
					slog.Error("outbox worker encountered error processing job", "error", err)
				}
			}
		}
	}
}

// ProcessNextJob atomically claims and executes a pending outbox job.
func (w *OutboxWorker) ProcessNextJob(ctx context.Context) error {
	jobCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	job, err := w.repo.ClaimNextPendingJob(jobCtx)
	if err != nil {
		return err // Returns mongo.ErrNoDocuments if no jobs are pending
	}

	// Execute the specific job handler
	err = w.executeJob(jobCtx, job)
	if err != nil {
		slog.Error("job execution failed", "job_id", job.ID, "job_type", job.JobType, "error", err)

		failStatus := "pending" // Allow retry if under max retries
		if job.RetryCount >= job.MaxRetries {
			failStatus = "failed" // Move to dead-letter state/failure
		}

		if updateErr := w.repo.UpdateJobStatus(jobCtx, job.ID, failStatus, err.Error()); updateErr != nil {
			slog.Error("failed to update job status after execution error", "job_id", job.ID, "error", updateErr)
		}
		return err
	}

	// Mark job as successfully completed
	return w.repo.UpdateJobStatus(jobCtx, job.ID, "completed", "")
}

// executeJob routes the job payload to the appropriate domain handler
func (w *OutboxWorker) executeJob(ctx context.Context, job models.OutboxJob) error {
	switch job.JobType {
	case "process_financial_allocation":
		return errors.New("financial allocation handler is not implemented")
	default:
		return errors.New("unknown job type: " + job.JobType)
	}
}
