package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) hotCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "hot",
		Short: "linux.do hot topics",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching hot topics...")
			topics, err := a.client.Topics(cmd.Context(), "/hot.json")
			if err != nil {
				return mapFetchErr(err)
			}
			if n < len(topics) {
				topics = topics[:n]
			}
			return a.renderOrEmpty(topics, len(topics))
		},
	}
}
