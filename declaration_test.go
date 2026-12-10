package antigravity

import (
	"slices"
	"testing"
)

func TestBackendDeclarationIsValid(t *testing.T) {
	if err := backendDeclaration().Validate(); err != nil {
		t.Fatalf("declaration does not validate: %v", err)
	}
}

func TestBackendDeclarationSignsInAtFirstLaunch(t *testing.T) {
	declaration := backendDeclaration()
	if !slices.Equal(declaration.Login.Command, []string{defaultCmd}) {
		t.Fatalf("login = %v, want the interactive launch %s", declaration.Login.Command, defaultCmd)
	}
	if declaration.Status != nil {
		t.Fatalf("status = %v, want none", declaration.Status)
	}
}
