package antigravity

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	limitsTimeout       = 30 * time.Second
	usageArgument       = "usage"
	usageJSONArgument   = "--json"
	usageCommandName    = "usage"
	usageWindowFiveHour = "5h"
	usageWindowWeekly   = "weekly"
	weeklySpan          = 7 * 24 * time.Hour
	fiveHourSpan        = 5 * time.Hour
	modelsGroupSuffix   = " models"
	pleaseSignInText    = "please sign in"
	unexpectedUsageText = `unexpected argument "usage"`
	percentScale        = 100.0
)

// ErrUnexpectedUsageReply reports a usage reply that names another command than usage.
var ErrUnexpectedUsageReply = errors.New("unexpected agy usage reply")

type usageReply struct {
	Command struct {
		Name string `json:"name"`
		Data struct {
			Groups []usageGroup `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

type usageGroup struct {
	Name    string        `json:"name"`
	Buckets []usageBucket `json:"buckets"`
}

type usageBucket struct {
	Window            string   `json:"window"`
	RemainingFraction *float64 `json:"remaining_fraction"`
	ResetTime         string   `json:"reset_time"`
}

func limits(ctx context.Context, access contracts.ProbeAccess) (contracts.LimitReport, error) {
	if access.Account != "" {
		return contracts.LimitReport{}, contracts.ErrLimitsUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, limitsTimeout)
	defer cancel()
	argv := append(slices.Clone(probeCommand(access)), usageArgument, usageJSONArgument)
	output, err := child.Command{Argv: argv}.Capture(ctx, "", child.CaptureLimit)
	if err != nil && usageUnavailable(output) {
		return contracts.LimitReport{}, contracts.ErrLimitsUnavailable
	}
	if err != nil {
		return contracts.LimitReport{}, fmt.Errorf("agy usage: %w", errors.Join(err, ctx.Err()))
	}
	if output.IsStdoutCut {
		return contracts.LimitReport{}, &OutputTooLargeError{Limit: child.CaptureLimit}
	}
	return parseUsageOutput([]byte(output.Stdout))
}

func usageUnavailable(output child.Output) bool {
	return containsFold(output.Stderr, pleaseSignInText) || containsFold(output.Stderr, unexpectedUsageText)
}

func parseUsageOutput(data []byte) (contracts.LimitReport, error) {
	var reply usageReply
	if err := json.Unmarshal(data, &reply); err != nil {
		return contracts.LimitReport{}, fmt.Errorf("agy usage: %w", err)
	}
	if reply.Command.Name != usageCommandName {
		return contracts.LimitReport{}, fmt.Errorf("%w: command %q, want %q", ErrUnexpectedUsageReply, reply.Command.Name, usageCommandName)
	}
	var reported []contracts.Limit
	for _, group := range reply.Command.Data.Groups {
		scope := scopeOfGroup(group.Name)
		for _, bucket := range group.Buckets {
			limit, ok, err := limitOfBucket(scope, bucket)
			if err != nil {
				return contracts.LimitReport{}, fmt.Errorf("agy usage: %w", err)
			}
			if ok {
				reported = append(reported, limit)
			}
		}
	}
	if len(reported) == 0 {
		return contracts.LimitReport{}, contracts.ErrLimitsUnavailable
	}
	return contracts.LimitReport{Limits: reported}, nil
}

func limitOfBucket(scope string, bucket usageBucket) (contracts.Limit, bool, error) {
	reset, err := resetOfBucket(bucket.ResetTime)
	if err != nil {
		return contracts.Limit{}, false, err
	}
	window, span, known := windowOf(bucket.Window)
	if !known || bucket.RemainingFraction == nil || !isFinite(*bucket.RemainingFraction) {
		return contracts.Limit{}, false, nil
	}
	limit := contracts.Limit{
		Window:      window,
		Scope:       scope,
		UsedPercent: usedPercent(*bucket.RemainingFraction),
		Span:        span,
	}
	if reset.After(time.Unix(0, 0)) {
		limit.ResetsAt = reset
	}
	return limit, true, nil
}

func resetOfBucket(text string) (time.Time, error) {
	if text == "" {
		return time.Time{}, nil
	}
	reset, err := time.Parse(time.RFC3339, text)
	if err != nil {
		return time.Time{}, fmt.Errorf("reset_time %q: %w", text, err)
	}
	return reset, nil
}

func windowOf(name string) (contracts.LimitWindow, time.Duration, bool) {
	switch name {
	case usageWindowFiveHour:
		return contracts.LimitFiveHour, fiveHourSpan, true
	case usageWindowWeekly:
		return contracts.LimitWeekly, weeklySpan, true
	}
	return 0, 0, false
}

func usedPercent(remainingFraction float64) float64 {
	return min(max((1-remainingFraction)*percentScale, 0), percentScale)
}

func scopeOfGroup(name string) string {
	trimmed := strings.TrimSpace(name)
	if head, found := cutSuffixFold(trimmed, modelsGroupSuffix); found {
		return strings.TrimSpace(head)
	}
	return trimmed
}

func cutSuffixFold(text, suffix string) (string, bool) {
	if len(text) < len(suffix) || !strings.EqualFold(text[len(text)-len(suffix):], suffix) {
		return text, false
	}
	return text[:len(text)-len(suffix)], true
}

func isFinite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, 0)
}
