//go:build unix

package antigravity

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

const usageSample = `[ "$1 $2" = "usage --json" ] || exit 9
cat <<'JSON'
{"conversation_id":"","status":"SUCCESS","response":"","command":{"name":"usage","data":{"groups":[
 {"name":"Gemini Models","buckets":[
  {"id":"gemini-weekly","name":"Weekly Limit Remaining","window":"weekly","remaining_fraction":0.4327886402606964,"reset_time":"2026-12-08T06:54:52Z"},
  {"id":"gemini-5h","name":"Five Hour Limit Remaining","window":"5h","remaining_fraction":0,"reset_time":"2026-12-02T20:37:12Z"}]},
 {"name":"Claude and GPT models","buckets":[
  {"id":"3p-5h","name":"Five Hour Limit Remaining","window":"5h","remaining_fraction":1,"reset_time":"1970-01-01T00:00:00Z"}]}]}}}
JSON`

func usageScript(groups string) string {
	return `cat <<'JSON'
{"conversation_id":"","status":"SUCCESS","response":"","command":{"name":"usage","data":{"groups":[` + groups + `]}}}
JSON`
}

func readLimits(t *testing.T, script string) (contracts.LimitReport, error) {
	t.Helper()
	stub := writeStubScript(t, script)
	access := contracts.ProbeAccess{Config: contracts.PluginConfig{Settings: map[string]string{"cmd": stub}}}
	return limits(t.Context(), access)
}

func sameLimit(got, want contracts.Limit) bool {
	return got.Window == want.Window &&
		got.Scope == want.Scope &&
		got.Span == want.Span &&
		math.Abs(got.UsedPercent-want.UsedPercent) < 1e-9 &&
		got.ResetsAt.Equal(want.ResetsAt)
}

func assertLimits(t *testing.T, got contracts.LimitReport, want []contracts.Limit) {
	t.Helper()
	if len(got.Limits) != len(want) {
		t.Fatalf("Limits = %+v, want %+v", got.Limits, want)
	}
	for index := range want {
		if !sameLimit(got.Limits[index], want[index]) {
			t.Fatalf("Limits[%d] = %+v, want %+v", index, got.Limits[index], want[index])
		}
	}
}

func TestLimitsReadsTheSampleReply(t *testing.T) {
	reset := time.Date(2026, 12, 8, 6, 54, 52, 0, time.UTC)
	fiveHourReset := time.Date(2026, 12, 2, 20, 37, 12, 0, time.UTC)
	want := []contracts.Limit{
		{Window: contracts.LimitWeekly, Scope: "Gemini", UsedPercent: 56.72113597393036, ResetsAt: reset, Span: 7 * 24 * time.Hour},
		{Window: contracts.LimitFiveHour, Scope: "Gemini", UsedPercent: 100, ResetsAt: fiveHourReset, Span: 5 * time.Hour},
		{Window: contracts.LimitFiveHour, Scope: "Claude and GPT", UsedPercent: 0, Span: 5 * time.Hour},
	}
	report, err := readLimits(t, usageSample)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if report.Plan != "" {
		t.Fatalf("Plan = %q, want empty", report.Plan)
	}
	assertLimits(t, report, want)
}

func TestLimitsParsesBuckets(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   []contracts.Limit
	}{
		{
			name:   "scope drops the models suffix whatever its case and padding",
			script: usageScript(`{"name":"  gemini MODELS ","buckets":[{"window":"weekly","remaining_fraction":0.5,"reset_time":"2026-12-08T06:54:52Z"}]}`),
			want:   []contracts.Limit{{Window: contracts.LimitWeekly, Scope: "gemini", UsedPercent: 50, ResetsAt: time.Date(2026, 12, 8, 6, 54, 52, 0, time.UTC), Span: 7 * 24 * time.Hour}},
		},
		{
			name:   "unknown windows and missing fractions are skipped",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"monthly","remaining_fraction":0.1},{"window":"weekly"},{"window":"5h","remaining_fraction":0.25}]}`),
			want:   []contracts.Limit{{Window: contracts.LimitFiveHour, Scope: "Gemini", UsedPercent: 75, Span: 5 * time.Hour}},
		},
		{
			name:   "a remaining fraction above one is clamped to zero used",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"5h","remaining_fraction":1.5}]}`),
			want:   []contracts.Limit{{Window: contracts.LimitFiveHour, Scope: "Gemini", UsedPercent: 0, Span: 5 * time.Hour}},
		},
		{
			name:   "a negative remaining fraction is clamped to fully used",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":-0.5}]}`),
			want:   []contracts.Limit{{Window: contracts.LimitWeekly, Scope: "Gemini", UsedPercent: 100, Span: 7 * 24 * time.Hour}},
		},
		{
			name:   "a reset at the Unix epoch means the window has not started",
			script: usageScript(`{"name":"Claude and GPT models","buckets":[{"window":"5h","remaining_fraction":1,"reset_time":"1970-01-01T00:00:00Z"}]}`),
			want:   []contracts.Limit{{Window: contracts.LimitFiveHour, Scope: "Claude and GPT", UsedPercent: 0, Span: 5 * time.Hour}},
		},
		{
			name:   "an empty reset time leaves the reset unset and keeps the other buckets",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"weekly","remaining_fraction":0.5,"reset_time":""},{"window":"5h","remaining_fraction":0.25,"reset_time":"2026-12-02T20:37:12Z"}]}`),
			want: []contracts.Limit{
				{Window: contracts.LimitWeekly, Scope: "Gemini", UsedPercent: 50, Span: 7 * 24 * time.Hour},
				{Window: contracts.LimitFiveHour, Scope: "Gemini", UsedPercent: 75, ResetsAt: time.Date(2026, 12, 2, 20, 37, 12, 0, time.UTC), Span: 5 * time.Hour},
			},
		},
		{
			name:   "an absent reset time leaves the reset unset",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"5h","remaining_fraction":0.25}]}`),
			want:   []contracts.Limit{{Window: contracts.LimitFiveHour, Scope: "Gemini", UsedPercent: 75, Span: 5 * time.Hour}},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report, err := readLimits(t, test.script)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			assertLimits(t, report, test.want)
		})
	}
}

func TestLimitsFailures(t *testing.T) {
	tests := []struct {
		name        string
		script      string
		unavailable bool
	}{
		{
			name:        "please sign in on stderr is unavailable whatever its case",
			script:      `echo "Error: PLEASE SIGN IN to continue." >&2; exit 1`,
			unavailable: true,
		},
		{
			name:        "an old agy without the usage command is unavailable",
			script:      `echo 'error: unexpected argument "usage" found' >&2; exit 2`,
			unavailable: true,
		},
		{
			name:        "no bucket usable is unavailable",
			script:      usageScript(`{"name":"Gemini Models","buckets":[{"window":"monthly","remaining_fraction":0.5}]}`),
			unavailable: true,
		},
		{
			name:        "no group at all is unavailable",
			script:      usageScript(""),
			unavailable: true,
		},
		{
			name:   "a reply for another command is refused",
			script: `printf '{"command":{"name":"models","data":{"groups":[]}}}'`,
		},
		{
			name:   "a reply that is not JSON is refused",
			script: `echo "not json"`,
		},
		{
			name:   "a reset time that is not RFC 3339 is refused",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"5h","remaining_fraction":0.5,"reset_time":"tomorrow"}]}`),
		},
		{
			name:   "a reset time that is not RFC 3339 is refused on an unknown window too",
			script: usageScript(`{"name":"Gemini Models","buckets":[{"window":"monthly","remaining_fraction":0.5,"reset_time":"tomorrow"},{"window":"5h","remaining_fraction":0.5,"reset_time":""}]}`),
		},
		{
			name:   "a failing command that names no sign in is refused",
			script: `echo "boom" >&2; exit 3`,
		},
		{
			name:   "an output longer than the bound is refused",
			script: `yes x | head -c 300000`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := readLimits(t, test.script)
			if err == nil {
				t.Fatal("err = nil")
			}
			if errors.Is(err, contracts.ErrLimitsUnavailable) != test.unavailable {
				t.Fatalf("err = %v, unavailable want %v", err, test.unavailable)
			}
		})
	}
}

func TestLimitsWithoutCommandIsRefused(t *testing.T) {
	access := contracts.ProbeAccess{Config: contracts.PluginConfig{Settings: map[string]string{"cmd": filepath.Join(t.TempDir(), "absent")}}}
	_, err := limits(t.Context(), access)
	if err == nil || errors.Is(err, contracts.ErrLimitsUnavailable) {
		t.Fatalf("err = %v, want a failure that is not unavailable", err)
	}
}

func TestLimitsRefusesProfiles(t *testing.T) {
	_, err := limits(t.Context(), contracts.ProbeAccess{Account: "work"})
	if !errors.Is(err, contracts.ErrLimitsUnavailable) {
		t.Fatalf("err = %v, want ErrLimitsUnavailable", err)
	}
}

func TestScopeOfGroup(t *testing.T) {
	tests := []struct {
		name  string
		group string
		want  string
	}{
		{name: "models suffix", group: "Gemini Models", want: "Gemini"},
		{name: "two words kept", group: "Claude and GPT models", want: "Claude and GPT"},
		{name: "no suffix", group: "Gemini", want: "Gemini"},
		{name: "suffix alone is kept", group: " models", want: "models"},
		{name: "suffix not at the end", group: "Models Gemini", want: "Models Gemini"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := scopeOfGroup(test.group); got != test.want {
				t.Fatalf("scopeOfGroup(%q) = %q, want %q", test.group, got, test.want)
			}
		})
	}
}

func TestUsageUnavailableMatchesOnlyStderr(t *testing.T) {
	output := &boundedOutput{}
	if _, err := output.stdout.Write([]byte(pleaseSignInText)); err != nil {
		t.Fatal(err)
	}
	if usageUnavailable(output) {
		t.Fatal("a sign in named on stdout is unavailable")
	}
	if _, err := output.stderr.Write([]byte(strings.ToUpper(pleaseSignInText))); err != nil {
		t.Fatal(err)
	}
	if !usageUnavailable(output) {
		t.Fatal("a sign in named on stderr is not unavailable")
	}
}
