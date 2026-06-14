package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) listCmd() *cobra.Command {
	var difficulty string
	var skip int

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List LeetCode problems",
		Long:  `List LeetCode problems. Filter by difficulty with --difficulty.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching %d problems (difficulty=%q, skip=%d)...", n, difficulty, skip)
			problems, err := a.client.Problems(cmd.Context(), difficulty, skip, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(problems, len(problems))
		},
	}

	cmd.Flags().StringVar(&difficulty, "difficulty", "", "filter by difficulty: Easy, Medium, or Hard")
	cmd.Flags().IntVar(&skip, "skip", 0, "number of problems to skip")
	return cmd
}
