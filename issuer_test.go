package antigravity

import "testing"

func TestDeclarationNamesTheGoogleLoginIssuer(t *testing.T) {
	if got := backendDeclaration().Login.Issuer; got != "Google" {
		t.Fatalf("Login.Issuer = %q, want Google", got)
	}
}
