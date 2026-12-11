package antigravity

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os/exec"
	"path"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	setupKeyPrefix = "antigravity.setup."
	setupOrder     = 4
)

//go:embed setup
var setupFiles embed.FS

type setupCatalog struct{}

func (setupCatalog) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	file, err := setupFiles.Open(path.Join("setup", name))
	if err != nil {
		return nil, fmt.Errorf("setup catalog: %w", err)
	}
	return file, nil
}

func setupDeclaration() *contracts.SetupDeclaration {
	return &contracts.SetupDeclaration{
		Module: "github.com/Herrscherd/herrscher-antigravity-backend",
		About:  setupKeyPrefix + "about",
		Order:  setupOrder,
		Trial:  func(prompt string) []string { return []string{defaultCmd, "--print=" + prompt, "--mode", "plan"} },
		Screen: &contracts.SetupScreen{
			Title: setupKeyPrefix + "intro",
			Intro: setupKeyPrefix + "hint",
			Modes: []contracts.SetupMode{{
				Form:   contracts.LoginBrowser,
				Action: setupKeyPrefix + "login",
				Check:  contracts.SetupCheck{Run: checkSetup},
			}},
		},
	}
}

func checkSetup(ctx context.Context, probe contracts.SetupProbe) contracts.SetupResult {
	out, err := probe.Command(ctx, "", defaultCmd, "models")
	if errors.Is(err, exec.ErrNotFound) {
		return contracts.SetupResult{State: contracts.SetupCommandMissing, Name: defaultCmd}
	}
	listed := len(parseModelsOutput(string(out)))
	if err != nil || listed == 0 {
		return contracts.SetupResult{State: contracts.SetupSignedOut}
	}
	return contracts.SetupResult{State: contracts.SetupPassed, Message: contracts.SetupMessage{Key: setupKeyPrefix + "ok", Params: map[string]any{"Count": listed}}}
}
