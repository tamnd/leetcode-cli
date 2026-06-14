package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) problemCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "problem <slug>",
		Short: "Show full details of a LeetCode problem by its slug",
		Long:  `Show full details of a LeetCode problem by its title slug (e.g. "two-sum").`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			a.progressf("fetching problem %q...", slug)
			q, err := a.client.Question(cmd.Context(), slug)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render([]any{q})
		},
	}
}
