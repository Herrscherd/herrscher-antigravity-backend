package antigravity

import (
	"context"
	"strings"

	"github.com/Herrscherd/herrscher-backend-kit/assets"
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/backend"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

func init() {
	plugin.Register(plugin.Plugin{
		Manifest: contracts.Manifest{
			Kind:        "antigravity",
			DisplayName: "Antigravity",
			Logo:        "antigravity",
			Category:    contracts.CategoryBackend,
			Status:      contracts.StatusLive,
			Maker:       "Google",
			Access:      contracts.AccessSubscription,
			Config: []contracts.Setting{
				{Key: "cmd", Env: envCmd, Help: "base command to run the Antigravity CLI", Default: defaultCmd},
				{Key: "model", Env: "ANTIGRAVITY_MODEL", Help: "model override"},
				{Key: "effort", Env: "ANTIGRAVITY_EFFORT", Help: "reasoning effort, one agy accepts"},
				{Key: "dir", Env: "ANTIGRAVITY_DIR", Help: "working directory"},
				{Key: "resume", Help: "conversation id to resume, fed by the host at construction, never set by an operator"},
			},
			Capabilities: contracts.Capabilities{
				Gate:    contracts.GrainNone,
				GateWhy: "agy runs headless with --dangerously-skip-permissions, a permission prompt would block the turn",
			},
		},
		Declaration: backendDeclaration(),
		Setup:       setupDeclaration(),
		Catalog:     assets.Folder{Files: setupFiles, Name: "setup"},
		UI:          assets.Folder{Files: uiFiles, Name: "ui"},
		Discover:    discover,
		Probe:       probe,
		Limits:      limits,
		Backend: func(ctx context.Context, cfg contracts.PluginConfig) (backend.Backend, error) {
			return NewBackend(ctx, Config{
				Cmd:      cfg.Get("cmd"),
				Model:    cfg.Get("model"),
				Effort:   strings.ToLower(strings.TrimSpace(cfg.Get("effort"))),
				Dir:      cfg.Get("dir"),
				ResumeID: cfg.Get("resume"),
			}), nil
		},
	})
}
