package antigravity

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Herrscherd/herrscher-backend-kit/workspace"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

func prepareInto(t *testing.T, dir string, session contracts.Workspace) error {
	t.Helper()
	session.Dir = dir
	return workspacePreparer{}.PrepareWorkspace(context.Background(), session)
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAgentsFileCarriesThePersonaAlone(t *testing.T) {
	dir := t.TempDir()
	if err := prepareInto(t, dir, contracts.Workspace{Instructions: contracts.Instructions{Persona: "Tu es Rho."}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got := mustRead(t, filepath.Join(dir, workspace.AgentsFile)); got != "Tu es Rho." {
		t.Fatalf("AGENTS.md = %q, want the persona alone", got)
	}
}

func TestAgentsFileAppendsTheUserNotes(t *testing.T) {
	dir := t.TempDir()
	notes := "Préfère le tutoiement."
	if err := prepareInto(t, dir, contracts.Workspace{Instructions: contracts.Instructions{Persona: "Tu es Rho.", User: &notes}}); err != nil {
		t.Fatalf("PrepareWorkspace: %v", err)
	}
	if got, want := mustRead(t, filepath.Join(dir, workspace.AgentsFile)), "Tu es Rho.\n\n# User\n\n"+notes; got != want {
		t.Fatalf("AGENTS.md = %q, want %q", got, want)
	}
}

func TestHookIsRefusedBecauseAntigravityHasNoHookFile(t *testing.T) {
	dir := t.TempDir()
	err := prepareInto(t, dir, contracts.Workspace{Hooks: []contracts.Hook{{Event: "PreToolUse", Command: []string{"guard"}, FailClosed: true}}})
	if !errors.Is(err, ErrUnsupportedHook) {
		t.Fatalf("err = %v, want ErrUnsupportedHook", err)
	}
	if _, statErr := os.Stat(filepath.Join(dir, workspace.AgentsFile)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("AGENTS.md was written for a refused hook: %v", statErr)
	}
}

func TestAgentsFileLinkedOutOfTheWorkspaceIsRefused(t *testing.T) {
	dir, outside := t.TempDir(), t.TempDir()
	victim := filepath.Join(outside, "victim.md")
	mustWrite(t, victim, "original")
	if err := os.Symlink(victim, filepath.Join(dir, workspace.AgentsFile)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := prepareInto(t, dir, contracts.Workspace{Instructions: contracts.Instructions{Persona: "Tu es Rho."}}); err == nil {
		t.Fatal("AGENTS.md was written through a link out of the workspace")
	}
	if got := mustRead(t, victim); got != "original" {
		t.Fatalf("the file outside the workspace was overwritten: %q", got)
	}
}

func TestAgentsFileLinkedInsideTheWorkspaceIsRefused(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "elsewhere.md"), "original")
	if err := os.Symlink("elsewhere.md", filepath.Join(dir, workspace.AgentsFile)); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := prepareInto(t, dir, contracts.Workspace{Instructions: contracts.Instructions{Persona: "Tu es Rho."}}); !errors.Is(err, workspace.ErrNotRegular) {
		t.Fatalf("err = %v, want ErrNotRegular", err)
	}
	if got := mustRead(t, filepath.Join(dir, "elsewhere.md")); got != "original" {
		t.Fatalf("the file the link points to was overwritten: %q", got)
	}
}

func TestEmptyWorkspaceDirectoryIsRefused(t *testing.T) {
	err := workspacePreparer{}.PrepareWorkspace(context.Background(), contracts.Workspace{})
	if !errors.Is(err, workspace.ErrNoDirectory) {
		t.Fatalf("err = %v, want ErrNoDirectory", err)
	}
}

func TestOwnedPathsAreTheFilesThePreparerWrites(t *testing.T) {
	want := []string{workspace.AgentsFile}
	if got := backendDeclaration().Owned.Worktree; !slices.Equal(got, want) {
		t.Fatalf("Owned.Worktree = %v, want %v", got, want)
	}
}
