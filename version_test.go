package antigravity

import (
	"testing"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func TestProbeReportsTheVersionTheCLIPrints(t *testing.T) {
	report := probeWith(t, `if [ "$1" = --version ]; then printf '%s\n' '1.6.4'; exit 0; fi`+"\n"+signedInModels, false)
	if report.State != contracts.HealthOK || report.Version != "1.6.4" {
		t.Fatalf("report = %+v, want OK with version 1.6.4", report)
	}
}

func TestProbeVersionIsEmptyWhenTheOutputHasNoNumber(t *testing.T) {
	report := probeWith(t, `if [ "$1" = --version ]; then printf '%s\n' 'unexpected'; exit 0; fi`+"\n"+signedInModels, false)
	if report.State != contracts.HealthOK || report.Version != "" {
		t.Fatalf("report = %+v, want OK with no version", report)
	}
}

func TestProbeVersionIsEmptyWhenTheVersionCommandFails(t *testing.T) {
	report := probeWith(t, `if [ "$1" = --version ]; then exit 3; fi`+"\n"+signedInModels, false)
	if report.State != contracts.HealthOK || report.Version != "" {
		t.Fatalf("report = %+v, want OK with no version", report)
	}
}
