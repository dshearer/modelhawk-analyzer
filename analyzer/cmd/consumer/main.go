package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dylan/modelhawk-analyzer/analyzer/mainhelpers"
	mhworkers "github.com/dylan/modelhawk-analyzer/analyzer/workers"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/riverlog"
	"github.com/riverqueue/river/rivertype"
)

type App struct {
	logger *log.Logger
	DB    *sql.DB
	River *river.Client[*sql.Tx]
}

func (a *App) Initialize() error {
	a.logger = log.Default()

	// connect to DB
	db, err := mainhelpers.ConnectToDB(a.logger)
	if err != nil {
		return fmt.Errorf("database not available: %w", err)
	}
	a.DB = db
	a.logger.Println("Successfully connected to database")
	
	// make River client
	backfillWorker := mhworkers.NewBackfillWorker(a.logger, db)
	workers := river.NewWorkers()
	river.AddWorker(workers, backfillWorker)
	riverClient, err := river.NewClient(riverdatabasesql.New(a.DB), &river.Config{
		Queues: map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 100},
		},
		Workers: workers,
		Middleware: []rivertype.Middleware{
			riverlog.NewMiddleware(func(w io.Writer) slog.Handler {
				return slog.NewJSONHandler(w, nil)
			}, nil),
		},
	})
	if err != nil {
		return fmt.Errorf("failed 2 to create River client: %w", err)
	}
	a.River = riverClient
	a.logger.Println("Successfully created River client")

	return nil
}

func (a *App) Run(ctx context.Context) {
	a.logger.Println("Starting River client")
	if err := a.River.Start(ctx); err != nil {
		a.logger.Fatalf("Failed to start River client: %v", err)
	}
	<-a.River.Stopped()
}

func (a *App) handleSignals(ctx context.Context, sigintOrTerm <-chan os.Signal) {
	<-sigintOrTerm
	a.logger.Println("Received SIGINT/SIGTERM; initiating soft stop (try to wait for jobs to finish)")

    softStopCtx, softStopCtxCancel := context.WithTimeout(ctx, 10*time.Second)
    defer softStopCtxCancel()

    go func() {
        select {
        case <-sigintOrTerm:
            a.logger.Println("Received SIGINT/SIGTERM again; initiating hard stop (cancel everything)")
            softStopCtxCancel()
        case <-softStopCtx.Done():
            a.logger.Println("Soft stop timeout; initiating hard stop (cancel everything)")
        }
    }()

    err := a.River.Stop(softStopCtx)
    if err != nil && !errors.Is(err, context.DeadlineExceeded) && !errors.Is(err, context.Canceled) {
        panic(err)
    }
    if err == nil {
        a.logger.Println("Soft stop succeeded")
        return
    }

    hardStopCtx, hardStopCtxCancel := context.WithTimeout(ctx, 10*time.Second)
    defer hardStopCtxCancel()

    // As long as all jobs respect context cancellation, StopAndCancel will
    // always work. However, in the case of a bug where a job blocks despite
    // being cancelled, it may be necessary to either ignore River's stop
    // result (what's shown here) or have a supervisor kill the process.
    err = a.River.StopAndCancel(hardStopCtx)
    if err != nil && errors.Is(err, context.DeadlineExceeded) {
        a.logger.Println("Hard stop timeout; ignoring stop procedure and exiting unsafely")
    } else if err != nil {
        panic(err)
    }

    // hard stop succeeded
}

func main() {
	log.Println("Hello from ModelHawk Consumer!")

	app := &App{}

	if err := app.Initialize(); err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}

	ctx := context.Background()

	sigintOrTerm := make(chan os.Signal, 1)
	signal.Notify(sigintOrTerm, syscall.SIGINT, syscall.SIGTERM)
	go app.handleSignals(ctx, sigintOrTerm)

	defer app.DB.Close()
	app.Run(ctx)
}
