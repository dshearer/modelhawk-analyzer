package main

import (
	"database/sql"
	"fmt"
	"os"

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
	var outputSchemaFile string
	var outputSchemaName string
	var outputSchemaStrict bool

	cmd := &cobra.Command{
		Use:   "chat",
		Short: "Send a prompt to Copilot using the saved runtime token",
		RunE: func(cmd *cobra.Command, args []string) error {
			db, err := openDB(cmd)
			if err != nil {
				return err
			}
			defer db.Close()

			client := copilot.NewClient(
				db,
				copilot.WithModel(model),
				copilot.WithResolveOptions(copilot.ResolveOptions{
					AllowDeviceFlow: true,
					Stdin:           cmd.InOrStdin(),
					Stdout:          cmd.OutOrStdout(),
				}),
			)
			conv := copilot.NewConversation()
			conv.AddUserMessage(prompt)
			if outputSchemaFile != "" {
				schemaJSON, err := os.ReadFile(outputSchemaFile)
				if err != nil {
					return fmt.Errorf("read output schema file: %w", err)
				}
				if err := conv.SetOutputSchema(outputSchemaName, schemaJSON, outputSchemaStrict); err != nil {
					return err
				}
			}

			resp, err := client.Chat(cmd.Context(), conv)
			if err != nil {
				return err
			}
			if len(resp.Choices) == 0 {
				return fmt.Errorf("chat response has no choices")
			}

			fmt.Fprintln(cmd.OutOrStdout(), resp.Choices[0].Message.Content)
			return nil
		},
	}

	cmd.Flags().StringVar(&prompt, "prompt", "", "Prompt to send to Copilot")
	cmd.Flags().StringVar(&model, "model", "gpt-4o", "Model id to request from Copilot")
	cmd.Flags().StringVar(&outputSchemaFile, "output-schema-file", "", "Path to a JSON Schema file for structured output")
	cmd.Flags().StringVar(&outputSchemaName, "output-schema-name", "response", "Schema name sent in response_format.json_schema.name")
	cmd.Flags().BoolVar(&outputSchemaStrict, "output-schema-strict", true, "Set response_format.json_schema.strict=true")
	if err := cmd.MarkFlagRequired("prompt"); err != nil {
		panic(err)
	}

	return cmd
}
