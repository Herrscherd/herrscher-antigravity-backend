package antigravity

import (
	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	"github.com/Herrscherd/herrscher-contracts/backend"
)

const (
	usageName   = "Antigravity"
	usageGlyph  = "▲"
	usageTone   = 0xb48cff
	usageOrder  = 2
	loginIssuer = "Google"
)

func backendDeclaration() *backend.Declaration {
	return &backend.Declaration{
		Login: backend.LoginDeclaration{
			Command: []string{defaultCmd},
			Form:    backend.LoginBrowser,
			Issuer:  loginIssuer,
		},
		Usage: backend.UsageDeclaration{
			Name:  usageName,
			Glyph: usageGlyph,
			Tone:  usageTone,
			Order: usageOrder,
		},
		Workspace: workspacePreparer{},
		Owned: backend.OwnedPaths{
			Worktree:    []string{workspace.AgentsFile},
			Overwritten: []string{workspace.AgentsFile},
		},
	}
}
