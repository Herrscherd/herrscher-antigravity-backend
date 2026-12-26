package antigravity

import (
	"os"
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	fakeVersionEnv       = "FAKE_AGY_VERSION"
	fakeVersionFailsEnv  = "FAKE_AGY_VERSION_FAILS"
	fakeModelLine        = "gemini-3.8-flash-low\tGemini 3.8 Flash (Low)"
	fakeCLIFailedCode    = 3
	fakeCLIUnexpectedUse = 4
)

func answerAsAgy(args []string, versionLine string) int {
	if len(args) == 0 {
		return fakeCLIUnexpectedUse
	}
	switch args[0] {
	case "models":
		return printAnswer(fakeModelLine, 0)
	case "--version":
		if os.Getenv(fakeVersionFailsEnv) != "" {
			return printAnswer(versionLine, fakeCLIFailedCode)
		}
		return printAnswer(versionLine, 0)
	}
	return fakeCLIUnexpectedUse
}

func printAnswer(answer string, code int) int {
	if _, err := os.Stdout.WriteString(answer + "\n"); err != nil {
		return fakeCLIUnexpectedUse
	}
	return code
}

func probeVersion(t *testing.T, versionLine string) contracts.ProbeReport {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatalf("locate the test binary: %v", err)
	}
	t.Setenv(fakeVersionEnv, versionLine)
	return probe(t.Context(), contracts.ProbeAccess{Config: contracts.PluginConfig{Settings: map[string]string{"cmd": self}}})
}

func TestProbeReportsTheVersionTheCLIPrints(t *testing.T) {
	report := probeVersion(t, "1.6.4")
	if report.State != contracts.HealthOK || report.Version != "1.6.4" {
		t.Fatalf("report = %+v, want OK with version 1.6.4", report)
	}
}

func TestProbeVersionIsEmptyWhenTheOutputHasNoNumber(t *testing.T) {
	report := probeVersion(t, "unexpected")
	if report.State != contracts.HealthOK || report.Version != "" {
		t.Fatalf("report = %+v, want OK with no version", report)
	}
}

func TestProbeVersionIsEmptyWhenTheVersionCommandFails(t *testing.T) {
	t.Setenv(fakeVersionFailsEnv, "1")
	report := probeVersion(t, "1.6.4")
	if report.State != contracts.HealthOK || report.Version != "" {
		t.Fatalf("report = %+v, want OK with no version", report)
	}
}
