package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) problemsCmd() *cobra.Command {
	var difficulty string

	cmd := &cobra.Command{
		Use:   "problems",
		Short: "List all LeetCode problems via the REST API",
		Long: `List LeetCode problems fetched from the REST endpoint /api/problems/all/.
Includes submission stats and a paid-only flag. Filter by difficulty with --difficulty.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(0)
			a.progressf("fetching problems (difficulty=%q, limit=%d)...", difficulty, n)
			problems, err := a.client.ProblemsREST(cmd.Context(), difficulty, n)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.renderOrEmpty(problems, len(problems))
		},
	}

	cmd.Flags().StringVar(&difficulty, "difficulty", "", "filter by difficulty: easy, medium, or hard (case-insensitive)")
	return cmd
}
