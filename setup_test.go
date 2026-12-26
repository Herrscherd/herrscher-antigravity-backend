package antigravity

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/assets"
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/i18n/i18ntest"
)

type setupShell struct {
	reply string
	err   error
	stdin []string
	calls []string
}

func (s *setupShell) command(_ context.Context, stdin string, argv ...string) ([]byte, error) {
	s.calls = append(s.calls, strings.Join(argv, " "))
	s.stdin = append(s.stdin, stdin)
	return []byte(s.reply), s.err
}

func TestTheRegisteredSetupIsValid(t *testing.T) {
	plugins := contracts.Default.Plugins()
	found := false
	for index := range plugins {
		if plugins[index].Manifest.Kind != "antigravity" {
			continue
		}
		found = plugins[index].Setup != nil
		if err := contracts.ValidateSetup(&plugins[index]); err != nil {
			t.Fatalf("ValidateSetup = %v, want nil", err)
		}
	}
	if !found {
		t.Fatal("the plugin registers no setup")
	}
	i18ntest.Check(t, assets.Folder{Files: setupFiles, Name: "setup"})
}

func TestSetupReadsTheModelListing(t *testing.T) {
	cases := map[string]struct {
		shell  setupShell
		state  contracts.SetupState
		listed int
	}{
		"signed in":   {setupShell{reply: "Fetching available models...\ngemini-4-hydrogen-high\tGemini 4 Hydrogen (High)\ngemini-3.8-flash-low\tGemini 3.8 Flash (Low)\n"}, contracts.SetupPassed, 2},
		"signed out":  {setupShell{reply: "Error: Please sign in to view available models.\n", err: errors.New("exit status 1")}, contracts.SetupSignedOut, 0},
		"none listed": {setupShell{reply: "Fetching available models...\n"}, contracts.SetupSignedOut, 0},
		"no CLI":      {setupShell{err: &exec.Error{Name: defaultCmd, Err: exec.ErrNotFound}}, contracts.SetupCommandMissing, 0},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := checkSetup(t.Context(), contracts.SetupProbe{Command: tc.shell.command})
			if got.State != tc.state || (tc.listed != 0 && got.Message.Params["Count"] != tc.listed) {
				t.Fatalf("check = %+v, want state %d and %d models", got, tc.state, tc.listed)
			}
		})
	}
}

func TestSetupTrialRunsOneReadOnlyHeadlessTurn(t *testing.T) {
	if got := strings.Join(setupDeclaration().Trial("hi"), " "); got != "agy --print=hi --mode plan" {
		t.Fatalf("trial = %q", got)
	}
}
