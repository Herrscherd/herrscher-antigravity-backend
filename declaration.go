package antigravity

import contracts "github.com/Herrscherd/herrscher-contracts"

const (
	usageName  = "Antigravity"
	usageGlyph = "▲"
	usageTone  = 0xb48cff
	usageOrder = 2

	defaultContextWindow = 200_000
)

func backendDeclaration() *contracts.BackendDeclaration {
	return &contracts.BackendDeclaration{
		Login: contracts.LoginDeclaration{
			Command: []string{defaultCmd},
			Form:    contracts.LoginBrowser,
		},
		Usage: contracts.UsageDeclaration{
			Name:  usageName,
			Glyph: usageGlyph,
			Tone:  usageTone,
			Order: usageOrder,
		},
		Workspace:     workspacePreparer{},
		ContextWindow: defaultContextWindow,
		Owned: contracts.OwnedPaths{
			Worktree:    []string{agentsFileRelative},
			Overwritten: []string{agentsFileRelative},
		},
	}
}
