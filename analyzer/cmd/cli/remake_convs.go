package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/dylan/modelhawk-analyzer/analyzer/convs"
	"github.com/dylan/modelhawk-analyzer/analyzer/responses"
	"github.com/spf13/cobra"
)

func remakeConvsCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "remake-convs",
		Short: "Clear conversations/messages and rebuild them from the responses table",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()
			return remakeConvsRun(cmd.Context(), db)
		},
	}
}

func remakeConvsRun(ctx context.Context, db *sql.DB) error {
	// 1. Clear tables
	if _, err := db.ExecContext(ctx, "DELETE FROM conversations"); err != nil {
		return fmt.Errorf("clear conversations: %w", err)
	}
	if _, err := db.ExecContext(ctx, "DELETE FROM messages"); err != nil {
		return fmt.Errorf("clear messages: %w", err)
	}
	log.Println("cleared conversations and messages")

	respSvc := responses.NewService(log.Default(), db)
	convSvc := convs.NewService(log.Default(), db)

	// 2. Get all responses
	resps, err := respSvc.GetAllResponses(ctx)
	if err != nil {
		return fmt.Errorf("get responses: %w", err)
	}

	for _, resp := range resps {
		if err := convSvc.StoreMessages(ctx, resp.App, resp.Context, resp.Message); err != nil {
			return fmt.Errorf("store messages for response %d: %w", resp.ID, err)
		}
	}

	log.Printf("rebuilt conversations from %d responses", len(resps))
	return nil
}
