package antigravity

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const recordedModels = "Fetching available models...\n" +
	"gemini-4-hydrogen-high\tGemini 4 Hydrogen (High)\n" +
	"gemini-3.8-flash-low\tGemini 3.8 Flash (Low)\n" +
	"claude-opus-4-6-thinking\tClaude Opus 4.6 (Thinking)\n"

func envWith(cmd string) func(string) string {
	return func(key string) string {
		if key == envCmd {
			return cmd
		}
		return ""
	}
}

func nativeAccess(cmd string) plugin.DiscoveryAccess {
	return plugin.DiscoveryAccess{Getenv: envWith(cmd), Policy: contracts.PolicyAll}
}

func TestRecordedModelListingIsParsed(t *testing.T) {
	specs := parseModelsOutput(recordedModels)
	if len(specs) != 3 {
		t.Fatalf("specs = %+v, want the three listed models", specs)
	}
	if specs[0].ID != "gemini-4-hydrogen-high" || specs[0].Arg != specs[0].ID || specs[0].Label != "Gemini 4 Hydrogen (High)" || specs[0].Route != contracts.RouteNative {
		t.Fatalf("first spec = %+v", specs[0])
	}
	if err := contracts.ValidateModels("antigravity", specs); err != nil {
		t.Fatal(err)
	}
}

func TestModelLinesThatAreNotListingsAreSkipped(t *testing.T) {
	for _, line := range []string{"", "Fetching available models...", "Bad ID\tLabel", "model-a\t", "model-b\tLabel\x1b[0m", "-lead\tLabel"} {
		if spec, ok := parseModelLine(line); ok {
			t.Fatalf("line %q parsed as %+v", line, spec)
		}
	}
}

func TestDuplicateModelIsListedOnce(t *testing.T) {
	specs := parseModelsOutput("model-a\tA\nmodel-a\tA again\n")
	if len(specs) != 1 || specs[0].Label != "A" {
		t.Fatalf("specs = %+v", specs)
	}
}

func TestDiscoverGatewayOnlyNeverRunsTheCLI(t *testing.T) {
	access := plugin.DiscoveryAccess{Getenv: envWith(filepath.Join(t.TempDir(), "absent")), Policy: contracts.PolicyGatewayOnly}
	specs, err := discover(t.Context(), access)
	if err != nil || specs != nil {
		t.Fatalf("specs = %+v, err = %v", specs, err)
	}
}

func TestDiscoverMissingBinaryIsAnError(t *testing.T) {
	_, err := discover(t.Context(), nativeAccess(filepath.Join(t.TempDir(), "absent")))
	if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("err = %v, want the missing binary", err)
	}
}

const fakeHangEnv = "HERRSCHER_FAKE_AGY_HANG"

func TestMain(m *testing.M) {
	if os.Getenv(fakeHangEnv) == "1" {
		time.Sleep(time.Hour)
		os.Exit(0)
	}
	if versionLine, isFakeCLI := os.LookupEnv(fakeVersionEnv); isFakeCLI {
		os.Exit(answerAsAgy(os.Args[1:], versionLine))
	}
	os.Exit(m.Run())
}

func fakeHangingSelf(t *testing.T) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeHangEnv, "1")
	return self
}

func TestDiscoverStopsWhenDeadlinePasses(t *testing.T) {
	command := fakeHangingSelf(t)
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	started := time.Now()
	if _, err := discover(ctx, nativeAccess(command)); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want the deadline", err)
	}
	if elapsed := time.Since(started); elapsed > 10*time.Second {
		t.Fatalf("discover took %v past its deadline", elapsed)
	}
}
