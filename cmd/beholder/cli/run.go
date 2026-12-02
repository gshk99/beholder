package cli

import (
	"gshk99/beholder/internal/runner"

	"github.com/spf13/cobra"
)

func runCmd() *cobra.Command {
	return &cobra.Command{
		Use:               "run <file.yaml>",
		Short:             "Perform tasks from YAML-file",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: yamlFileCompletion,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runner.ExecuteTasks(cmd.Context(), args[0])
		},
	}
}
