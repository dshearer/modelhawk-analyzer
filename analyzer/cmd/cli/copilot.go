package main

import (
	"database/sql"
	"fmt"

	"github.com/dylan/modelhawk-analyzer/analyzer/copilot"
	"github.com/spf13/cobra"
)

func copilotCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "copilot",
		Short: "Authenticate and chat with GitHub Copilot",
	}
	cmd.AddCommand(copilotLoginCmd(openDB))
	cmd.AddCommand(copilotChatCmd(openDB))
	return cmd
}

func copilotLoginCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with GitHub and persist a Copilot runtime token",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			mgr := copilot.NewTokenManager(db, nil)
			tok, err := mgr.Resolve(cmd.Context(), copilot.ResolveOptions{
				AllowDeviceFlow: true,
				Stdin:           cmd.InOrStdin(),
				Stdout:          cmd.OutOrStdout(),
			})
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "copilot token saved\n")
			fmt.Fprintf(cmd.OutOrStdout(), "source: %s\n", tok.Source)
			fmt.Fprintf(cmd.OutOrStdout(), "base_url: %s\n", tok.BaseURL)
			fmt.Fprintf(cmd.OutOrStdout(), "expires_at: %s\n", tok.ExpiresAt.UTC().Format("2006-01-02T15:04:05Z"))
			return nil
		},
	}
	return cmd
}

func copilotChatCmd(openDB func(*cobra.Command) (*sql.DB, error)) *cobra.Command {
	var prompt string
	var model string

	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Send a prompt to Copilot using the saved runtime token",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			client := copilot.NewClient(db, copilot.WithModel(model))
			answer, err := client.SimpleChat(cmd.Context(), copilot.ResolveOptions{
				AllowDeviceFlow: true,
				Stdin:           cmd.InOrStdin(),
				Stdout:          cmd.OutOrStdout(),
			}, prompt)
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), answer)
			return nil
		},
	}

	cmd.Flags().StringVar(&prompt, "prompt", "", "Prompt to send to Copilot")
	cmd.Flags().StringVar(&model, "model", "gpt-4o", "Model id to request from Copilot")
	if err := cmd.MarkFlagRequired("prompt"); err != nil {
		panic(err)
	}

	return cmd
}
