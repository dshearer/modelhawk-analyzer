package workers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"

	"github.com/dylan/modelhawk-analyzer/analyzer/convs"
	"github.com/dylan/modelhawk-analyzer/analyzer/eval"
	"github.com/dylan/modelhawk-analyzer/analyzer/policies"
	"github.com/riverqueue/river"
)

type BackfillArgs struct{
	FrozenPolicyID int `json:"frozenPolicyID"`
}

func (a BackfillArgs) Kind() string {
	return "backfill"
}

type BackfillWorker struct {
	river.WorkerDefaults[BackfillArgs]
	
	// params
	logger *log.Logger
	db     *sql.DB

	// internal state
	evalSvc *eval.Service
	policySvc *policies.Service
	convSvc *convs.Service
}

func NewBackfillWorker(logger *log.Logger, db *sql.DB) *BackfillWorker {
	return &BackfillWorker{
		logger: logger,
		db:     db,
		evalSvc: eval.NewService(logger, db),
		policySvc: policies.NewService(logger, db),
		convSvc: convs.NewService(logger, db),
	}
}

func (w *BackfillWorker) Work(ctx context.Context, job *river.Job[BackfillArgs]) error {
	w.logger.Printf("BackfillWorker: Starting backfill for frozen policy ID: %d", job.Args.FrozenPolicyID)

	msgs, err := w.convSvc.GetAllMessages(ctx)
	if err != nil {
		return fmt.Errorf("get all messages: %w", err)
	}

	for _, msg := range msgs {
		w.logger.Printf("BackfillWorker: Evaluating message: %x", msg.Sha256)
		if err := w.evalSvc.EvaluateMessage(ctx, msg, job.Args.FrozenPolicyID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return river.JobCancel(fmt.Errorf("can't find frozen policy with ID %v: %w", job.Args.FrozenPolicyID, err))
			}
			w.logger.Printf("BackfillWorker: Error evaluating message %x: %v", msg.Sha256, err)
			return err
		}
	}
	w.logger.Println("BackfillWorker: Backfill completed successfully")

    return nil
}