package antigravity

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	"github.com/Herrscherd/herrscher-backend-kit/health"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	deepProbePrompt          = "Reply with the single word OK."
	rateLimitText            = "rate limit"
	quotaText                = "quota"
	reasonOutputTooLarge     = "output too large"
	reasonNoModel            = "no model listed"
	reasonTurnFailed         = "turn failed"
	reasonDirMissing         = "working directory missing"
	reasonProfileUnsupported = "profiles not supported"
)

func probe(ctx context.Context, access contracts.ProbeAccess) contracts.ProbeReport {
	if access.Account != "" {
		return health.Unreachable(contracts.HealthOff, reasonProfileUnsupported)
	}
	base := probeCommand(access)
	started := time.Now()
	report, isSignedIn := modelsReport(ctx, base)
	if access.Deep && isSignedIn {
		report = deepReport(ctx, base, access.Config, report)
	}
	report.Latency = time.Since(started)
	report.Version = cliVersion(ctx, base)
	return report
}

func cliVersion(ctx context.Context, base []string) string {
	output, err := child.Command{Argv: append(slices.Clone(base), "--version")}.Capture(ctx, "", child.CaptureLimit)
	if err != nil {
		return ""
	}
	return health.Version(output.Stdout)
}

func probeCommand(access contracts.ProbeAccess) []string {
	configured := access.Config.Get("cmd")
	if configured == "" && access.Getenv != nil {
		configured = access.Getenv(envCmd)
	}
	return child.SplitCommand(configured, defaultCmd)
}

func modelsReport(ctx context.Context, base []string) (contracts.ProbeReport, bool) {
	output, err := listModels(ctx, base)
	switch {
	case err != nil && isSignedOut(output):
		return signedOutReport(base), false
	case err != nil:
		return health.CommandFailure(ctx, err), false
	case output.IsStdoutCut:
		return health.Unreachable(contracts.HealthDown, reasonOutputTooLarge), false
	case len(parseModelsOutput(output.Stdout)) == 0:
		return health.Unreachable(contracts.HealthDegraded, reasonNoModel), false
	}
	return health.Connected(), true
}

func signedOutReport(base []string) contracts.ProbeReport {
	return contracts.ProbeReport{
		State:  contracts.HealthOff,
		Detail: contracts.Notice{Code: contracts.CodeHealthNotLoggedIn},
		Remedy: loginRemedy(base),
	}
}

func deepReport(ctx context.Context, base []string, config contracts.PluginConfig, signedIn contracts.ProbeReport) contracts.ProbeReport {
	if failed, isFailed := deepFailure(ctx, base, config); isFailed {
		return failed
	}
	return signedIn
}

func deepFailure(ctx context.Context, base []string, config contracts.PluginConfig) (contracts.ProbeReport, bool) {
	dir := config.Get("dir")
	if dir != "" {
		if _, err := os.Stat(dir); err != nil {
			return health.Unreachable(contracts.HealthDown, reasonDirMissing), true
		}
	}
	input, err := turnInput(contracts.Prompt{Content: deepProbePrompt})
	if err != nil {
		return health.Unreachable(contracts.HealthDown, reasonTurnFailed), true
	}
	argv := append(slices.Clone(base), "--input-format", "stream-json", "--output-format", "stream-json", "--mode", "plan")
	if model := config.Get("model"); model != "" {
		argv = append(argv, "--model", model)
	}
	output, err := child.Command{Argv: argv, Dir: dir}.Capture(ctx, input, child.CaptureLimit)
	if err == nil && isAnsweredTurn(output) {
		return contracts.ProbeReport{}, false
	}
	switch {
	case isSignedOut(output):
		return contracts.ProbeReport{
			State:  contracts.HealthDown,
			Detail: contracts.Notice{Code: contracts.CodeHealthCredentialsRefused},
			Remedy: loginRemedy(base),
		}, true
	case output.Mentions(rateLimitText), output.Mentions(quotaText):
		return contracts.ProbeReport{State: contracts.HealthDegraded, Detail: contracts.Notice{Code: contracts.CodeHealthRateLimited}}, true
	case err != nil:
		return health.CommandFailure(ctx, err), true
	case output.IsStdoutCut:
		return health.Unreachable(contracts.HealthDown, reasonOutputTooLarge), true
	}
	return health.Unreachable(contracts.HealthDown, reasonTurnFailed), true
}

func isAnsweredTurn(output child.Output) bool {
	if output.IsStdoutCut {
		return false
	}
	lines := strings.Split(strings.TrimSpace(output.Stdout), "\n")
	var event wireEvent
	if json.Unmarshal([]byte(lines[len(lines)-1]), &event) != nil || event.Result == nil {
		return false
	}
	return event.Event == eventResult && event.Result.Status == statusSuccess
}

func loginRemedy(base []string) contracts.Notice {
	return contracts.Notice{Code: contracts.CodeHealthRemedyRun, Args: []contracts.Arg{contracts.Text("Command", base[0])}}
}
