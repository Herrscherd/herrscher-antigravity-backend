package antigravity

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

// ErrUnsupportedHook reports a hook that antigravity has no hook file for, which is refused rather than dropped.
var ErrUnsupportedHook = errors.New("antigravity has no hook file for this hook")

type workspacePreparer struct{}

func (workspacePreparer) PrepareWorkspace(_ context.Context, session contracts.Workspace) error {
	if len(session.Hooks) > 0 {
		return fmt.Errorf("%w: %s", ErrUnsupportedHook, session.Hooks[0].Event)
	}
	return workspace.Prepare(session.Dir, func(root *os.Root) error {
		if err := workspace.WriteAgents(root, session.Instructions.Persona, session.Instructions.User); err != nil {
			return fmt.Errorf("agents: %w", err)
		}
		return nil
	})
}
