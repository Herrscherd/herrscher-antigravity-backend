package antigravity

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/Herrscherd/herrscher-backend-kit/toolcall"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	maxToolErrorRunes = 200
	maxSummaryRunes   = 500
	runCommandTool    = "run_command"
	unnamedTool       = "tool"
)

type stepState int

const (
	stepActive stepState = iota + 1
	stepDone
	stepFailed
	stepCanceled
)

func parseStepState(text string) (stepState, bool) {
	switch strings.ToUpper(strings.TrimSpace(text)) {
	case "ACTIVE":
		return stepActive, true
	case "DONE":
		return stepDone, true
	case "ERROR":
		return stepFailed, true
	case "CANCELED", "CANCELLED":
		return stepCanceled, true
	}
	return 0, false
}

var commandExitCode = regexp.MustCompile(`(?m)^Command exited with code (-?\d+)\.`)

func toolCallID(stepIndex int) string {
	return "step-" + strconv.Itoa(stepIndex)
}

func toolName(step wireStep) string {
	name := strings.TrimSpace(step.ToolName)
	if name == "" && step.ToolInfo != nil {
		name = strings.TrimSpace(step.ToolInfo.Name)
	}
	if name == "" || len(name) > toolcall.MaxNameBytes || firstLine(name) != name {
		return unnamedTool
	}
	return name
}

func toolSummary(info *wireTool) string {
	if info == nil {
		return ""
	}
	for _, key := range []string{"CommandLine", "AbsolutePath", "Path", "TargetFile", "File", "DirectoryPath", "SearchPath", "Query", "Pattern", "Url", "URL", "Description"} {
		var value string
		if json.Unmarshal(info.Parameters[key], &value) == nil && strings.TrimSpace(value) != "" {
			return boundRunes(firstLine(value), maxSummaryRunes)
		}
	}
	return ""
}

func shellCommand(name string, info *wireTool) string {
	if name != runCommandTool || info == nil {
		return ""
	}
	var command string
	if json.Unmarshal(info.Parameters["CommandLine"], &command) != nil {
		return ""
	}
	return command
}

type toolResult struct {
	state  contracts.ToolCallState
	reason string
}

func toolOutcome(phase stepState, info *wireTool) toolResult {
	switch phase {
	case stepActive, stepDone:
		return doneOutcome(info)
	case stepFailed:
		return toolResult{state: contracts.ToolCallFailed, reason: orDefault(errorReason(info), "error")}
	case stepCanceled:
		return toolResult{state: contracts.ToolCallFailed, reason: "canceled"}
	}
	return toolResult{state: contracts.ToolCallFailed, reason: "unknown state"}
}

func doneOutcome(info *wireTool) toolResult {
	if info == nil || info.Name != runCommandTool {
		return toolResult{state: contracts.ToolCallSucceeded}
	}
	match := commandExitCode.FindStringSubmatch(info.Output)
	if len(match) < 2 || match[1] == "0" {
		return toolResult{state: contracts.ToolCallSucceeded}
	}
	return toolResult{state: contracts.ToolCallFailed, reason: "exit code " + match[1]}
}

func errorReason(info *wireTool) string {
	if info == nil || info.Error == nil {
		return ""
	}
	return boundRunes(firstLine(orDefault(info.Error.Message, info.Error.Type)), maxToolErrorRunes)
}

func orDefault(text, fallback string) string {
	if strings.TrimSpace(text) == "" {
		return fallback
	}
	return text
}

func firstLine(text string) string {
	line := strings.TrimSpace(text)
	if end := strings.IndexAny(line, "\r\n"); end >= 0 {
		line = line[:end]
	}
	return strings.TrimSpace(line)
}

func boundRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) > limit {
		runes = runes[:limit]
	}
	return string(runes)
}
