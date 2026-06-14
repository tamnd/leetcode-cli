package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) questionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "question <slug>",
		Short: "Show full details of a LeetCode problem by its slug",
		Long:  `Show full details of a LeetCode problem. The slug is the URL-friendly name, e.g. "two-sum".`,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			slug := args[0]
			a.progressf("fetching question %q...", slug)
			q, err := a.client.Question(cmd.Context(), slug)
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render([]any{q})
		},
	}
}
