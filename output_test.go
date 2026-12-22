package console

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func decodeEnvelope(t *testing.T, stdout []byte) Envelope {
	t.Helper()
	var envelope Envelope
	if err := json.Unmarshal(stdout, &envelope); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\n%s", err, stdout)
	}
	return envelope
}

func TestRunJSONStdoutValidOnFailure(t *testing.T) {
	t.Parallel()

	root := TypedCommand{
		Name: "export",
		Args: []ArgDef{Arg[string]{Name: "target", Required: true}},
		Handler: func(_ context.Context, _ Values) (any, error) {
			return "exported", nil
		},
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result := Run(context.Background(), root, nil, RunOptions{
		Mode:   Machine,
		Format: FormatJSON,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	if result.ExitCode != ExitUsage {
		t.Fatalf("exit code: got %v, want %v", result.ExitCode, ExitUsage)
	}
	envelope := decodeEnvelope(t, stdout.Bytes())
	if envelope.SchemaVersion != SchemaVersion {
		t.Errorf("schema_version: got %d, want %d", envelope.SchemaVersion, SchemaVersion)
	}
	if envelope.OK {
		t.Error("ok: got true, want false")
	}
	if envelope.ExitCode != int(ExitUsage) {
		t.Errorf("exit_code: got %d, want %d", envelope.ExitCode, ExitUsage)
	}
	if len(envelope.Problems) == 0 {
		t.Error("problems: got empty, want the missing argument")
	}
	if stderr.Len() == 0 {
		t.Error("stderr: got empty, want diagnostics")
	}
}

func TestRunJSONStdoutValidOnHandlerError(t *testing.T) {
	t.Parallel()

	root := TypedCommand{
		Name: "fail",
		Handler: func(_ context.Context, _ Values) (any, error) {
			return nil, errors.New("boom")
		},
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result := Run(context.Background(), root, nil, RunOptions{
		Mode:   Machine,
		Format: FormatJSON,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	if result.ExitCode != ExitFailure {
		t.Fatalf("exit code: got %v, want %v", result.ExitCode, ExitFailure)
	}
	envelope := decodeEnvelope(t, stdout.Bytes())
	if envelope.OK || envelope.ExitCode != int(ExitFailure) {
		t.Errorf("envelope: ok=%v exit_code=%d, want false/1", envelope.OK, envelope.ExitCode)
	}
	if envelope.Error != "boom" {
		t.Errorf("error: got %q, want boom", envelope.Error)
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Errorf("stderr: got %q, want diagnostics containing boom", stderr.String())
	}
}

func TestRunJSONDataEnvelope(t *testing.T) {
	t.Parallel()

	root := TypedCommand{
		Name: "migrate",
		Handler: func(_ context.Context, _ Values) (any, error) {
			return map[string]string{"status": "migrated"}, nil
		},
	}
	var stdout bytes.Buffer
	result := Run(context.Background(), root, nil, RunOptions{
		Mode:   Machine,
		Format: FormatJSON,
		Stdout: &stdout,
	})
	if result.ExitCode != ExitOK {
		t.Fatalf("exit code: got %v, want ok", result.ExitCode)
	}
	envelope := decodeEnvelope(t, stdout.Bytes())
	if !envelope.OK || envelope.ExitCode != 0 {
		t.Errorf("envelope: ok=%v exit_code=%d, want true/0", envelope.OK, envelope.ExitCode)
	}
	data, ok := envelope.Data.(map[string]any)
	if !ok || data["status"] != "migrated" {
		t.Errorf("data: got %v, want status migrated", envelope.Data)
	}
}

func TestMachineModeRefusesUnauthorizedDestructive(t *testing.T) {
	t.Parallel()

	root := TypedCommand{
		Name: "app",
		Subcommands: []TypedCommand{{
			Name:    "migrate",
			Options: []OptionDef{Option[bool]{Name: "drop", Destructive: true}},
			Handler: func(_ context.Context, values Values) (any, error) {
				drop, _ := Option[bool]{Name: "drop"}.Value(values)
				if drop {
					return "dropped", nil
				}
				return "migrated", nil
			},
		}},
	}

	var refusedStdout bytes.Buffer
	var refusedStderr bytes.Buffer
	refused := Run(context.Background(), root, []string{"migrate", "--drop"}, RunOptions{
		Mode:   Machine,
		Format: FormatJSON,
		Stdout: &refusedStdout,
		Stderr: &refusedStderr,
	})
	if refused.ExitCode != ExitUnauthorized {
		t.Errorf("without authorization: got %v, want %v", refused.ExitCode, ExitUnauthorized)
	}
	if refused.ExitCode == ExitOK {
		t.Error("without authorization: destructive command must exit non-zero")
	}
	envelope := decodeEnvelope(t, refusedStdout.Bytes())
	if envelope.OK || envelope.ExitCode != int(ExitUnauthorized) {
		t.Errorf("envelope: ok=%v exit_code=%d, want false/3", envelope.OK, envelope.ExitCode)
	}
	if refusedStderr.Len() == 0 {
		t.Error("stderr: got empty, want unauthorized diagnostic")
	}

	var allowedStdout bytes.Buffer
	allowed := Run(context.Background(), root, []string{"migrate", "--drop", "--authorize"}, RunOptions{
		Mode:   Machine,
		Format: FormatJSON,
		Stdout: &allowedStdout,
	})
	if allowed.ExitCode != ExitOK {
		t.Errorf("with authorization: got %v (%v), want ok", allowed.ExitCode, allowed.Err)
	}
	allowedEnvelope := decodeEnvelope(t, allowedStdout.Bytes())
	if !allowedEnvelope.OK || allowedEnvelope.ExitCode != 0 {
		t.Errorf("allowed envelope: ok=%v exit_code=%d, want true/0", allowedEnvelope.OK, allowedEnvelope.ExitCode)
	}
}

func TestRunTextOutput(t *testing.T) {
	t.Parallel()

	root := TypedCommand{
		Name: "ping",
		Handler: func(_ context.Context, _ Values) (any, error) {
			return "pong", nil
		},
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result := Run(context.Background(), root, nil, RunOptions{
		Mode:   Interactive,
		Format: FormatText,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	if result.ExitCode != ExitOK {
		t.Fatalf("exit code: got %v, want ok", result.ExitCode)
	}
	if !strings.Contains(stdout.String(), "schema_version: 1") {
		t.Errorf("stdout: %q lacks schema_version", stdout.String())
	}
	if !strings.Contains(stdout.String(), "data: pong") {
		t.Errorf("stdout: %q lacks data", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Errorf("stderr: got %q, want empty", stderr.String())
	}

	bad := TypedCommand{Name: "bad", Args: []ArgDef{Arg[string]{Name: "name", Required: true}}}
	var badStdout bytes.Buffer
	var badStderr bytes.Buffer
	failed := Run(context.Background(), bad, nil, RunOptions{
		Mode:   Machine,
		Format: FormatText,
		Stdout: &badStdout,
		Stderr: &badStderr,
	})
	if failed.ExitCode != ExitUsage {
		t.Errorf("failed exit code: got %v, want %v", failed.ExitCode, ExitUsage)
	}
	if badStdout.Len() != 0 {
		t.Errorf("failed stdout: got %q, want empty", badStdout.String())
	}
	if !strings.Contains(badStderr.String(), "problem:") {
		t.Errorf("failed stderr: %q lacks problem", badStderr.String())
	}
}

func TestFormatAndRender(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"text", "json"} {
		format, err := ParseFormat(name)
		if err != nil {
			t.Fatalf("ParseFormat(%q): %v", name, err)
		}
		if format.String() != name {
			t.Errorf("String: got %q, want %q", format.String(), name)
		}
	}
	if _, err := ParseFormat("xml"); err == nil {
		t.Error("ParseFormat(xml): got nil, want error")
	}
	if err := Render(&bytes.Buffer{}, Format(9), Result{ExitCode: ExitOK}); err == nil {
		t.Error("Render unknown format: got nil, want error")
	}
	var buffer bytes.Buffer
	if err := Render(&buffer, FormatJSON, Result{ExitCode: ExitOK, Data: "ok"}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if envelope := decodeEnvelope(t, buffer.Bytes()); !envelope.OK || envelope.SchemaVersion != SchemaVersion {
		t.Errorf("Render envelope: %+v", envelope)
	}
}
