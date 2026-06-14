package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) dailyCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "daily",
		Short: "Show today's daily coding challenge",
		RunE: func(cmd *cobra.Command, _ []string) error {
			a.progressf("fetching daily challenge...")
			d, err := a.client.Daily(cmd.Context())
			if err != nil {
				return mapFetchErr(err)
			}
			return a.render([]any{d})
		},
	}
}
