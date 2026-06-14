package cli

import (
	"github.com/spf13/cobra"
)

func (a *App) latestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "latest",
		Short: "linux.do latest topics",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n := a.effectiveLimit(20)
			a.progressf("fetching latest topics...")
			topics, err := a.client.Topics(cmd.Context(), "/latest.json")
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
