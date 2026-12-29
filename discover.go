package antigravity

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	contracts "github.com/Herrscherd/herrscher-contracts"
	"github.com/Herrscherd/herrscher-contracts/plugin"
)

const (
	signInText       = "sign in"
	authRequiredText = "authentication required"
	authFailedText   = "authentication failed"
	errorLinePrefix  = "Error: "
	errorLineMax     = 300
	envCmd           = "ANTIGRAVITY_CMD"
)

var modelIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// OutputTooLargeError reports a command of agy whose output is longer than Limit
// bytes.
type OutputTooLargeError struct {
	Limit int
}

func (e *OutputTooLargeError) Error() string {
	return fmt.Sprintf("agy output is longer than %d bytes", e.Limit)
}

type reportedError string

func (e reportedError) Error() string { return string(e) }

func discover(ctx context.Context, access plugin.DiscoveryAccess) ([]contracts.ModelSpec, error) {
	if !access.Policy.Allows(contracts.RouteNative) {
		return nil, nil
	}
	output, runErr := listModels(ctx, child.SplitCommand(access.Getenv(envCmd), defaultCmd))
	if runErr != nil && isSignedOut(output) {
		return nil, plugin.ErrSignedOut
	}
	if runErr != nil {
		return nil, fmt.Errorf("agy models: %w", errors.Join(errorLine(output), runErr, ctx.Err()))
	}
	if output.IsStdoutCut {
		return nil, &OutputTooLargeError{Limit: child.CaptureLimit}
	}
	return parseModelsOutput(output.Stdout), nil
}

func listModels(ctx context.Context, base []string) (child.Output, error) {
	return child.Command{Argv: append(slices.Clone(base), "models")}.Capture(ctx, "", child.CaptureLimit)
}

func isSignedOut(output child.Output) bool {
	return output.Mentions(signInText) || output.Mentions(authRequiredText) || output.Mentions(authFailedText)
}

func errorLine(output child.Output) error {
	for line := range strings.Lines(output.Stderr) {
		reported, isError := strings.CutPrefix(strings.TrimSpace(line), errorLinePrefix)
		if isError && !strings.ContainsFunc(reported, isControl) {
			return reportedError(strings.ToValidUTF8(reported[:min(len(reported), errorLineMax)], ""))
		}
	}
	return nil
}

func containsFold(output, lowerText string) bool {
	return strings.Contains(strings.ToLower(output), lowerText)
}

func parseModelsOutput(output string) []contracts.ModelSpec {
	var specs []contracts.ModelSpec
	seen := make(map[string]bool)
	for line := range strings.SplitSeq(output, "\n") {
		spec, ok := parseModelLine(line)
		if !ok || seen[spec.ID] {
			continue
		}
		seen[spec.ID] = true
		specs = append(specs, spec)
	}
	return specs
}

func parseModelLine(line string) (contracts.ModelSpec, bool) {
	modelID, label, isListed := strings.Cut(strings.TrimSpace(line), "\t")
	modelID = strings.TrimSpace(modelID)
	label = strings.TrimSpace(label)
	if !isListed || !modelIDPattern.MatchString(modelID) || label == "" || strings.ContainsFunc(label, isControl) {
		return contracts.ModelSpec{}, false
	}
	return contracts.ModelSpec{ID: modelID, Label: label, Arg: modelID, Route: contracts.RouteNative}, true
}

func isControl(char rune) bool {
	return char < ' ' || char == 0x7f
}
