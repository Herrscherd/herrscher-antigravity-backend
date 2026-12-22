//go:build unix

package antigravity

import (
	"errors"
	"strings"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestDiscoverRunsTheModelsCommand(t *testing.T) {
	stub := writeStubScript(t, `[ "$1" = models ] || exit 3
printf '%s' "`+recordedModels+`"`)
	specs, err := discover(t.Context(), nativeAccess(stub))
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 3 {
		t.Fatalf("specs = %+v", specs)
	}
}

func TestDiscoverReportsAnAccountToSignIn(t *testing.T) {
	stub := writeStubScript(t, `echo "Error: Please sign in to view available models. Launch the CLI without arguments to sign in." >&2
exit 1`)
	specs, err := discover(t.Context(), nativeAccess(stub))
	if !errors.Is(err, contracts.ErrSignedOut) || specs != nil {
		t.Fatalf("specs = %+v, err = %v, want ErrSignedOut", specs, err)
	}
}

func TestDiscoverKeepsTheErrorOfAnAccountThatIsRefused(t *testing.T) {
	stub := writeStubScript(t, `echo "Error: Eligibility check failed: Your current account is not eligible for Antigravity. Verify your account to continue.

Alternatively, try signing in with another personal Google account." >&2
exit 1`)
	_, err := discover(t.Context(), nativeAccess(stub))
	if err == nil || errors.Is(err, contracts.ErrSignedOut) || !strings.Contains(err.Error(), "not eligible") {
		t.Fatalf("err = %v, want the refusal of the account", err)
	}
}

func TestDiscoverBoundsTheErrorOfTheCLI(t *testing.T) {
	stub := writeStubScript(t, `printf 'Error: \033[31mpainted\n' >&2
printf 'Error: %s\n' "$(head -c 1000 /dev/zero | tr '\000' a)" >&2
exit 1`)
	_, err := discover(t.Context(), nativeAccess(stub))
	if err == nil {
		t.Fatal("a failed listing returned no error")
	}
	text := err.Error()
	if !strings.Contains(text, strings.Repeat("a", 300)) || strings.Contains(text, strings.Repeat("a", 301)) {
		t.Fatalf("err = %q, want the first 300 bytes of the reported line", text)
	}
	if strings.Contains(text, "\x1b") || strings.Contains(text, "painted") {
		t.Fatalf("err = %q, want no line with a control character", text)
	}
}

func TestDiscoverOverlongListingIsAnError(t *testing.T) {
	stub := writeStubScript(t, "head -c 300000 /dev/zero | tr '\\000' a")
	_, err := discover(t.Context(), nativeAccess(stub))
	if _, isTooLarge := errors.AsType[*OutputTooLargeError](err); !isTooLarge {
		t.Fatal("an overlong listing returned no error")
	}
}
