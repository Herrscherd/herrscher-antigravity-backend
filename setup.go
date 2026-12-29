package antigravity

import (
	"context"
	"embed"
	"errors"
	"os/exec"

	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const (
	setupKeyPrefix = "antigravity.setup."
	setupOrder     = 4
)

//go:embed setup
var setupFiles embed.FS

func setupDeclaration() *plugin.SetupDeclaration {
	return &plugin.SetupDeclaration{
		Module: "github.com/Herrscherd/herrscher-antigravity-backend",
		About:  setupKeyPrefix + "about",
		Order:  setupOrder,
		Trial:  func(prompt string) []string { return []string{defaultCmd, "--print=" + prompt, "--mode", "plan"} },
		Screen: &plugin.SetupScreen{
			Title: setupKeyPrefix + "intro",
			Intro: setupKeyPrefix + "hint",
			Modes: []plugin.SetupMode{{
				Form:   backend.LoginBrowser,
				Action: setupKeyPrefix + "login",
				Check:  plugin.SetupCheck{Run: checkSetup},
			}},
		},
	}
}

func checkSetup(ctx context.Context, probe plugin.SetupProbe) plugin.SetupResult {
	out, err := probe.Command(ctx, "", defaultCmd, "models")
	if errors.Is(err, exec.ErrNotFound) {
		return plugin.SetupResult{State: plugin.SetupCommandMissing, Name: defaultCmd}
	}
	listed := len(parseModelsOutput(string(out)))
	if err != nil || listed == 0 {
		return plugin.SetupResult{State: plugin.SetupSignedOut}
	}
	return plugin.SetupResult{State: plugin.SetupPassed, Message: plugin.SetupMessage{Key: setupKeyPrefix + "ok", Params: map[string]any{"Count": listed}}}
}
