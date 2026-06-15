package linuxdo

import (
	"context"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

func init() { kit.Register(Domain{}) }

// Domain is the linux.do kit driver. It exposes hot, latest, and top topics
// from the Discourse-based linux.do forum. No API key is required.
type Domain struct{}

// Info returns the scheme, hostnames, and identity for the linuxdo domain.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "linuxdo",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "linuxdo",
			Short:  "A command line for Linux.do.",
			Long: `A command line for Linux.do.

Fetches hot, latest, and top topics from the Linux.do Discourse community.
No API key required.`,
			Site: "https://" + Host,
			Repo: "https://github.com/tamnd/linuxdo-cli",
		},
	}
}

// Register installs the client factory and the hot, latest, and top operations.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name: "hot", Group: "topics", List: true,
		URIType: "topic", Summary: "Hot topics on linux.do",
	}, hotTopics)

	kit.Handle(app, kit.OpMeta{
		Name: "latest", Group: "topics", List: true,
		URIType: "topic", Summary: "Latest topics on linux.do",
	}, latestTopics)

	kit.Handle(app, kit.OpMeta{
		Name: "top", Group: "topics", List: true,
		URIType: "topic", Summary: "Top topics by period (all, daily, weekly, monthly, quarterly, yearly)",
		Args: []kit.Arg{{Name: "period", Help: "time period: all, daily, weekly, monthly, quarterly, yearly", Optional: true}},
	}, topTopics)
}

// newClient builds a linuxdo.Client from the resolved kit.Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	dcfg := DefaultConfig()
	if cfg.UserAgent != "" {
		dcfg.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		dcfg.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		dcfg.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		dcfg.Timeout = cfg.Timeout
	}
	return NewClient(dcfg), nil
}

// --- inputs ---

type listIn struct {
	Limit  int     `kit:"flag,inherit" help:"max results (0 = all)"`
	Client *Client `kit:"inject"`
}

type topIn struct {
	Period string  `kit:"arg" help:"time period: all, daily, weekly, monthly, quarterly, yearly"`
	Limit  int     `kit:"flag,inherit" help:"max results (0 = all)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func hotTopics(ctx context.Context, in listIn, emit func(*TopicRecord) error) error {
	topics, err := in.Client.Topics(ctx, "/hot.json")
	if err != nil {
		return err
	}
	if in.Limit > 0 && len(topics) > in.Limit {
		topics = topics[:in.Limit]
	}
	for i := range topics {
		if err := emit(&topics[i]); err != nil {
			return err
		}
	}
	return nil
}

func latestTopics(ctx context.Context, in listIn, emit func(*TopicRecord) error) error {
	topics, err := in.Client.Topics(ctx, "/latest.json")
	if err != nil {
		return err
	}
	if in.Limit > 0 && len(topics) > in.Limit {
		topics = topics[:in.Limit]
	}
	for i := range topics {
		if err := emit(&topics[i]); err != nil {
			return err
		}
	}
	return nil
}

var validPeriods = map[string]bool{
	"all": true, "daily": true, "weekly": true,
	"monthly": true, "quarterly": true, "yearly": true,
}

func topTopics(ctx context.Context, in topIn, emit func(*TopicRecord) error) error {
	period := in.Period
	if period == "" {
		period = "weekly"
	}
	if !validPeriods[period] {
		return errs.Usage("invalid period %q: choose from all, daily, weekly, monthly, quarterly, yearly", period)
	}
	topics, err := in.Client.Topics(ctx, "/top/"+period+".json")
	if err != nil {
		return err
	}
	if in.Limit > 0 && len(topics) > in.Limit {
		topics = topics[:in.Limit]
	}
	for i := range topics {
		if err := emit(&topics[i]); err != nil {
			return err
		}
	}
	return nil
}
