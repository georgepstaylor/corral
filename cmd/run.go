package cmd

import (
	"os"

	"github.com/alecthomas/kong"
	"github.com/georgetaylor/corral/internal/ui"
)

type cli struct {
	Use    useCmd    `cmd:"" default:"withargs" help:"Switch profile (interactive picker)."`
	Add    addCmd    `cmd:"" help:"Add a new profile via Cloudflare OAuth login."`
	Ls     lsCmd     `cmd:"" aliases:"list" help:"List all profiles."`
	Rm     rmCmd     `cmd:"" aliases:"remove" help:"Remove a profile."`
	Which  whichCmd  `cmd:"" help:"Show the active profile."`
	Prompt promptCmd `cmd:"" hidden:"" help:"Print the active profile (for shell prompts)."`
}

type useCmd struct {
	Browser string `help:"Browser to open the login flow in (macOS only)."`
	Reauth  bool   `help:"Force a fresh Cloudflare login instead of reusing cached credentials."`
	Query   string `arg:"" optional:"" help:"Fuzzy match; auto-switches on a unique hit."`
}

func (c *useCmd) Run() error {
	cmdUse(c.Browser, c.Query, c.Reauth)
	return nil
}

type addCmd struct {
	Browser string `help:"Browser to open the login flow in (macOS only)."`
}

func (c *addCmd) Run(ctx *kong.Context) error {
	cmdAdd(c.Browser, browserProvided(ctx))
	return nil
}

type lsCmd struct{}

func (c *lsCmd) Run() error { cmdLs(); return nil }

type rmCmd struct {
	Name string `arg:"" help:"Profile to remove."`
}

func (c *rmCmd) Run() error { cmdRm(c.Name); return nil }

type whichCmd struct{}

func (c *whichCmd) Run() error { cmdWhich(); return nil }

type promptCmd struct{}

func (c *promptCmd) Run() error { cmdPrompt(); return nil }

// browserProvided reports whether --browser was explicitly set on the current
// kong command path (vs. defaulted to ""). add cares about this so it knows
// whether to overwrite a stored browser preference.
func browserProvided(ctx *kong.Context) bool {
	for _, f := range ctx.Flags() {
		if f.Name == "browser" && f.Set {
			return true
		}
	}
	return false
}

func Run() {
	var root cli
	parser := kong.Must(&root,
		kong.Name("corral"),
		kong.Description("Wrangler profile switcher"),
		kong.UsageOnError(),
	)
	ctx, err := parser.Parse(os.Args[1:])
	if err != nil {
		parser.FatalIfErrorf(err)
	}
	if err := ctx.Run(); err != nil {
		ui.Fail(err.Error())
		os.Exit(1)
	}
}
