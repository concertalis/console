// Package conformance provides reusable checks for command-line applications
// built on github.com/concertalis/console.
//
// The helpers capture process streams into buffers and assert the console
// contract without touching the real stdout, stderr or process exit state, so
// they work the same way in unit tests, CI and agent-driven verification.
package conformance

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/concertalis/console"
)

// Invocation is the observable outcome of one console.Run call.
//
//nolint:govet // fieldalignment: captured fields are read by name in tests.
type Invocation struct {
	Result console.Result
	Format console.Format
	Stdout string
	Stderr string
}

// Run executes root with argv and captures stdout and stderr into buffers.
func Run(ctx context.Context, root console.TypedCommand, argv []string, opts console.RunOptions) Invocation {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	opts.Stdout = &stdout
	opts.Stderr = &stderr
	format := opts.Format
	if format == 0 {
		format = console.FormatText
	}
	result := console.Run(ctx, root, argv, opts)
	return Invocation{
		Result: result,
		Format: format,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
}

// DecodeEnvelope parses stdout as one versioned console JSON envelope.
func DecodeEnvelope(stdout string) (console.Envelope, error) {
	var envelope console.Envelope
	decoder := json.NewDecoder(strings.NewReader(stdout))
	if err := decoder.Decode(&envelope); err != nil {
		return console.Envelope{}, fmt.Errorf("conformance: decode envelope: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return console.Envelope{}, errors.New("conformance: stdout has trailing data after the envelope")
	}
	if envelope.SchemaVersion != console.SchemaVersion {
		return envelope, fmt.Errorf("conformance: schema_version is %d, want %d", envelope.SchemaVersion, console.SchemaVersion)
	}
	return envelope, nil
}

// VerifyTree checks the declared typed tree and its ADR 0001 projection:
// validation succeeds, lookup resolves the root and completion is deterministic
// for every supported shell.
func VerifyTree(root console.TypedCommand) error {
	if err := root.Validate(); err != nil {
		return fmt.Errorf("conformance: typed tree: %w", err)
	}
	projected := root.Command()
	if err := projected.Validate(); err != nil {
		return fmt.Errorf("conformance: projected tree: %w", err)
	}
	if found, ok := root.Lookup(); !ok || found.Name != root.Name {
		return fmt.Errorf("conformance: root lookup returned %q, %v", found.Name, ok)
	}
	for _, shell := range []console.Shell{console.ShellBash, console.ShellZsh, console.ShellFish} {
		first, err := console.Complete(projected, shell)
		if err != nil {
			return fmt.Errorf("conformance: complete %s: %w", shell, err)
		}
		if strings.TrimSpace(first) == "" {
			return fmt.Errorf("conformance: complete %s: empty script", shell)
		}
		second, err := console.Complete(projected, shell)
		if err != nil {
			return fmt.Errorf("conformance: complete %s twice: %w", shell, err)
		}
		if first != second {
			return fmt.Errorf("conformance: complete %s is not deterministic", shell)
		}
	}
	return nil
}

// VerifyJSONInvocation checks that a JSON-mode invocation kept stdout a valid
// versioned envelope matching the returned exit status, and wrote diagnostics
// to stderr when it failed.
func VerifyJSONInvocation(invocation Invocation) error {
	if invocation.Format != console.FormatJSON {
		return fmt.Errorf("conformance: invocation format is %v, want json", invocation.Format)
	}
	envelope, err := DecodeEnvelope(invocation.Stdout)
	if err != nil {
		return err
	}
	if envelope.OK != invocation.Result.OK() {
		return fmt.Errorf("conformance: envelope ok is %v, result ok is %v", envelope.OK, invocation.Result.OK())
	}
	if envelope.ExitCode != int(invocation.Result.ExitCode) {
		return fmt.Errorf("conformance: envelope exit_code is %d, result exit is %d", envelope.ExitCode, invocation.Result.ExitCode)
	}
	if !envelope.OK && strings.TrimSpace(invocation.Stderr) == "" {
		return errors.New("conformance: failed invocation wrote no stderr diagnostics")
	}
	if len(envelope.Problems) != len(invocation.Result.Problems) {
		return fmt.Errorf("conformance: envelope has %d problems, result has %d", len(envelope.Problems), len(invocation.Result.Problems))
	}
	return nil
}

// RequireExit fails tb when the invocation exited with a different code.
func RequireExit(tb testing.TB, invocation Invocation, want console.ExitCode) {
	tb.Helper()
	if invocation.Result.ExitCode != want {
		tb.Fatalf("exit code: got %v, want %v (stderr: %s)", invocation.Result.ExitCode, want, invocation.Stderr)
	}
}

// RequireTree fails tb when the typed tree violates the console contract.
func RequireTree(tb testing.TB, root console.TypedCommand) {
	tb.Helper()
	if err := VerifyTree(root); err != nil {
		tb.Fatal(err)
	}
}

// RequireJSONInvocation fails tb unless the invocation is a valid versioned
// JSON envelope matching its result, and returns the decoded envelope.
func RequireJSONInvocation(tb testing.TB, invocation Invocation) console.Envelope {
	tb.Helper()
	if err := VerifyJSONInvocation(invocation); err != nil {
		tb.Fatal(err)
	}
	envelope, err := DecodeEnvelope(invocation.Stdout)
	if err != nil {
		tb.Fatal(err)
	}
	return envelope
}
