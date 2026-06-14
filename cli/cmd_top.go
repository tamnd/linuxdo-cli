package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var validPeriods = map[string]bool{
	"all":       true,
	"daily":     true,
	"weekly":    true,
	"monthly":   true,
	"quarterly": true,
	"yearly":    true,
}

func (a *App) topCmd() *cobra.Command {
	var period string
	cmd := &cobra.Command{
		Use:   "top",
		Short: "linux.do top topics by period",
		RunE: func(cmd *cobra.Command, _ []string) error {
			p := strings.ToLower(period)
			if !validPeriods[p] {
				return codeError(exitUsage, fmt.Errorf("invalid period %q: choose from all, daily, weekly, monthly, quarterly, yearly", period))
			}
			n := a.effectiveLimit(20)
			a.progressf("fetching top topics (%s)...", p)
			topics, err := a.client.Topics(cmd.Context(), "/top/"+p+".json")
			if err != nil {
				return mapFetchErr(err)
			}
			if n < len(topics) {
				topics = topics[:n]
			}
			return a.renderOrEmpty(topics, len(topics))
		},
	}
	cmd.Flags().StringVar(&period, "period", "weekly", "time period: all, daily, weekly, monthly, quarterly, yearly")
	return cmd
}
