package main

import (
	"database/sql"
	"fmt"

	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/spf13/cobra"
)

func dbCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "db",
		Short: "Database utilities",
	}
	cmd.AddCommand(dbMigrateRiverCmd(openDB))
	return cmd
}

func dbMigrateRiverCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate-river",
		Short: "Run River schema migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			migrator, err := rivermigrate.New(riverdatabasesql.New(db), nil)
			if err != nil {
				return fmt.Errorf("create river migrator: %w", err)
			}

			result, err := migrator.Migrate(cmd.Context(), rivermigrate.DirectionUp, nil)
			if err != nil {
				return fmt.Errorf("run river migrations: %w", err)
			}

			if len(result.Versions) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "river migrations: no change")
				return nil
			}

			fmt.Fprintf(cmd.OutOrStdout(), "river migrations applied: %d\n", len(result.Versions))
			for _, v := range result.Versions {
				fmt.Fprintf(cmd.OutOrStdout(), "- %d %s\n", v.Version, v.Name)
			}

			return nil
		},
	}
}