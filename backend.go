// Package antigravity runs the Antigravity CLI, agy, as a herrscher backend.
package antigravity

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Herrscherd/herrscher-backend-kit/child"
	"github.com/Herrscherd/herrscher-backend-kit/prompt"
	contracts "github.com/Herrscherd/herrscher-contracts"
)

const (
	defaultCmd      = "agy"
	resultExitGrace = 10 * time.Second
)

// Config configures an Antigravity backend. An empty Cmd runs agy, an empty
// Model keeps the default model of agy, and ResumeID names the conversation the
// first turn continues.
type Config struct {
	Cmd      string
	Model    string
	Effort   string
	Dir      string
	Verbose  bool
	ResumeID string
}

// NewBackend builds a configured Antigravity backend. Config.Cmd is split on
// spaces. It does not start agy.
func NewBackend(_ context.Context, config Config) contracts.Backend {
	return &responder{
		base:         child.SplitCommand(config.Cmd, defaultCmd),
		model:        config.Model,
		effort:       config.Effort,
		dir:          config.Dir,
		stderr:       diagnosticsOutput(config),
		conversation: config.ResumeID,
		exitGrace:    resultExitGrace,
	}
}

func diagnosticsOutput(config Config) io.Writer {
	if config.Verbose {
		return os.Stderr
	}
	return nil
}

type responder struct {
	base         []string
	model        string
	effort       string
	dir          string
	stderr       io.Writer
	turns        sync.Mutex
	mu           sync.Mutex
	conversation string
	exitGrace    time.Duration
}

var _ contracts.ResumeAware = (*responder)(nil)

func (r *responder) Respond(ctx context.Context, message contracts.Prompt, onEvent func(contracts.BackendEvent)) (string, error) {
	r.turns.Lock()
	defer r.turns.Unlock()
	input, err := turnInput(message)
	if err != nil {
		return "", err
	}
	resumed := r.ResumeToken()
	command := child.Command{Argv: turnArgv(r.base, r.model, r.effort, resumed), Dir: r.dir}
	run, err := command.Start(ctx, input, r.stderr)
	if err != nil {
		return "", fmt.Errorf("agy start: %w", err)
	}
	defer run.Stop()
	turn, readErr := child.Read(run, func(out io.Reader) (turnResult, error) {
		return readTurn(bufio.NewReader(out), resumed, onEvent)
	})
	isCutAfterResult := readErr == nil && !exitsWithin(run, r.exitGrace)
	drainErr := run.Drain()
	waitErr := exitError(run.Wait(), isCutAfterResult)
	r.setConversation(turn.Conversation)
	return turn.Text, turnOutcome(turn, readErr, drainErr, waitErr)
}

func exitsWithin(run *child.Run, grace time.Duration) bool {
	timer := time.NewTimer(grace)
	defer timer.Stop()
	select {
	case <-run.Exited():
		return true
	case <-timer.C:
	}
	run.Stop()
	return false
}

func exitError(err error, isCutAfterResult bool) error {
	if isCutAfterResult {
		return nil
	}
	return err
}

func turnOutcome(turn turnResult, readErr, drainErr, waitErr error) error {
	if readErr == nil {
		readErr = drainErr
	}
	switch {
	case turn.Failure != "":
		return &TurnFailedError{Message: turn.Failure}
	case readErr != nil && waitErr != nil:
		return fmt.Errorf("agy stream: %w (exit: %w)", readErr, waitErr)
	case readErr != nil:
		return fmt.Errorf("agy stream: %w", readErr)
	case waitErr != nil:
		return fmt.Errorf("agy turn: %w", waitErr)
	}
	return nil
}

func (r *responder) ResumeToken() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.conversation
}

func (r *responder) setConversation(conversation string) {
	if conversation == "" {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.conversation = conversation
}

func (r *responder) Close() error { return nil }

// TurnFailedError reports a turn that agy ended with an error result. Message is
// the error text of that result.
type TurnFailedError struct {
	Message string
}

func (e *TurnFailedError) Error() string {
	return "agy turn failed: " + e.Message
}

func turnArgv(base []string, model, effort, conversation string) []string {
	argv := slices.Clone(base)
	argv = append(argv, "--input-format", "stream-json", "--output-format", "stream-json", "--dangerously-skip-permissions")
	if model != "" {
		argv = append(argv, "--model", model)
	}
	if effort != "" {
		argv = append(argv, "--effort", effort)
	}
	if conversation != "" {
		argv = append(argv, "--conversation", conversation)
	}
	return argv
}

type inputMessage struct {
	Event   string       `json:"event"`
	Message inputContent `json:"message"`
}

type inputContent struct {
	Content string `json:"content"`
}

// ErrEmptyPrompt reports a prompt with no text and no attachment, which agy
// refuses to run.
var ErrEmptyPrompt = errors.New("agy prompt is empty")

func turnInput(message contracts.Prompt) (string, error) {
	text := prompt.WithMemory(message.Context, prompt.WithAttachments(message.Content, prompt.AttachedFile, message.Attachments))
	if strings.TrimSpace(text) == "" {
		return "", ErrEmptyPrompt
	}
	line, err := json.Marshal(inputMessage{Event: "user", Message: inputContent{Content: text}})
	if err != nil {
		return "", fmt.Errorf("agy prompt: %w", err)
	}
	return string(line) + "\n", nil
}
