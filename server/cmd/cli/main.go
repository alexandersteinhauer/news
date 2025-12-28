package main

import (
	"context"
	"fmt"
	"os"

	nw "news/worker"

	"github.com/google/uuid"
	"github.com/spf13/cobra"
	tc "go.temporal.io/sdk/client"
)

var temporalClient tc.Client

func main() {
	rootCmd := &cobra.Command{
		Use:   "newscli",
		Short: "CLI for managing news ingestion",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Skip client creation for help commands
			if cmd.Name() == "help" || cmd.Name() == "completion" {
				return nil
			}

			client, err := tc.Dial(tc.Options{
				HostPort: os.Getenv("TEMPORAL_URL"),
			})
			if err != nil {
				return fmt.Errorf("failed to connect to Temporal: %w", err)
			}
			temporalClient = client
			return nil
		},
		PersistentPostRun: func(cmd *cobra.Command, args []string) {
			if temporalClient != nil {
				temporalClient.Close()
			}
		},
	}

	ingestCmd := &cobra.Command{
		Use:   "ingest",
		Short: "Trigger ingestion workflows",
	}

	ingestHNCmd := &cobra.Command{
		Use:   "hn",
		Short: "Ingest Hacker News front page",
		RunE:  runIngestHN,
	}

	ingestCmd.AddCommand(ingestHNCmd)
	rootCmd.AddCommand(ingestCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func runIngestHN(cmd *cobra.Command, args []string) error {
	ctx := context.Background()

	workflowID := fmt.Sprintf("ingest-hn-%s", uuid.New().String())

	opts := tc.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: "default",
	}

	run, err := temporalClient.ExecuteWorkflow(ctx, opts, nw.IngestHNFrontPage)
	if err != nil {
		return fmt.Errorf("failed to start workflow: %w", err)
	}

	fmt.Printf("Started workflow: %s\n", run.GetID())
	fmt.Printf("Run ID: %s\n", run.GetRunID())

	// Wait for workflow completion
	fmt.Println("Waiting for workflow to complete...")
	if err := run.Get(ctx, nil); err != nil {
		return fmt.Errorf("workflow failed: %w", err)
	}

	fmt.Println("Workflow completed successfully!")
	return nil
}
