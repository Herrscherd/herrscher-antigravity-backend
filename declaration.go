package antigravity

import (
	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	usageName   = "Antigravity"
	usageGlyph  = "▲"
	usageTone   = 0xb48cff
	usageOrder  = 2
	loginIssuer = "Google"
)

func backendDeclaration() *contracts.BackendDeclaration {
	return &contracts.BackendDeclaration{
		Login: contracts.LoginDeclaration{
			Command: []string{defaultCmd},
			Form:    contracts.LoginBrowser,
			Issuer:  loginIssuer,
		},
		Usage: contracts.UsageDeclaration{
			Name:  usageName,
			Glyph: usageGlyph,
			Tone:  usageTone,
			Order: usageOrder,
		},
		Workspace: workspacePreparer{},
		Owned: contracts.OwnedPaths{
			Worktree:    []string{workspace.AgentsFile},
			Overwritten: []string{workspace.AgentsFile},
		},
	}
}
