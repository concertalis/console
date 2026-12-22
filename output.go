package console

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// SchemaVersion is the version carried by every structured and text output
// envelope.
const SchemaVersion = 1

// Format selects how a result is rendered.
type Format uint8

// The output formats.
const (
	FormatText Format = iota + 1
	FormatJSON
)

// ParseFormat reads the lower-case name String renders.
func ParseFormat(s string) (Format, error) {
	switch s {
	case "text":
		return FormatText, nil
	case "json":
		return FormatJSON, nil
	default:
		return 0, errors.New("console: format: want text or json")
	}
}

// String renders the lower-case format name.
func (f Format) String() string {
	switch f {
	case FormatText:
		return "text"
	case FormatJSON:
		return "json"
	default:
		return "invalid"
	}
}

// OutputProblem is the stable JSON view of one Problem.
type OutputProblem struct {
	Kind    string `json:"kind"`
	Subject string `json:"subject"`
	Detail  string `json:"detail"`
}

// Envelope is the versioned result document rendered to an output writer.
//
//nolint:govet // fieldalignment: JSON field order is part of the wire format.
type Envelope struct {
	SchemaVersion int             `json:"schema_version"`
	OK            bool            `json:"ok"`
	ExitCode      int             `json:"exit_code"`
	Command       []string        `json:"command,omitempty"`
	Data          any             `json:"data,omitempty"`
	Problems      []OutputProblem `json:"problems,omitempty"`
	Error         string          `json:"error,omitempty"`
}

// NewEnvelope converts a Result to its versioned output envelope.
func NewEnvelope(result Result) Envelope {
	envelope := Envelope{
		SchemaVersion: SchemaVersion,
		OK:            result.ExitCode == ExitOK,
		ExitCode:      int(result.ExitCode),
		Command:       append([]string(nil), result.Command...),
		Data:          result.Data,
	}
	if len(result.Problems) > 0 {
		envelope.Problems = make([]OutputProblem, 0, len(result.Problems))
		for _, problem := range result.Problems {
			envelope.Problems = append(envelope.Problems, OutputProblem{
				Kind:    problem.Kind.String(),
				Subject: problem.Subject,
				Detail:  problem.Detail,
			})
		}
	}
	if result.Err != nil && len(result.Problems) == 0 {
		envelope.Error = result.Err.Error()
	}
	return envelope
}

// RenderJSON writes the versioned JSON envelope to w. It never writes to a
// process stream; the caller supplies the writer and owns stdout.
func RenderJSON(w io.Writer, result Result) error {
	if w == nil {
		return errors.New("console: output: nil writer")
	}
	payload, err := json.Marshal(NewEnvelope(result))
	if err != nil {
		return fmt.Errorf("console: encode json: %w", err)
	}
	payload = append(payload, '\n')
	if _, writeErr := w.Write(payload); writeErr != nil {
		return fmt.Errorf("console: write json: %w", writeErr)
	}
	return nil
}

// RenderText writes a versioned human-readable result to w.
func RenderText(w io.Writer, result Result) error {
	if w == nil {
		return errors.New("console: output: nil writer")
	}
	if _, err := fmt.Fprintf(w, "schema_version: %d\nstatus: %s\n", SchemaVersion, result.ExitCode.String()); err != nil {
		return fmt.Errorf("console: write text: %w", err)
	}
	if result.ExitCode == ExitOK && result.Data != nil {
		if _, err := fmt.Fprintf(w, "data: %v\n", result.Data); err != nil {
			return fmt.Errorf("console: write text: %w", err)
		}
	}
	for _, problem := range result.Problems {
		if _, err := fmt.Fprintf(w, "problem: %s\n", problem.Error()); err != nil {
			return fmt.Errorf("console: write text: %w", err)
		}
	}
	if len(result.Problems) == 0 && result.Err != nil {
		if _, err := fmt.Fprintf(w, "error: %s\n", result.Err.Error()); err != nil {
			return fmt.Errorf("console: write text: %w", err)
		}
	}
	return nil
}

// Render writes result in the requested format.
func Render(w io.Writer, format Format, result Result) error {
	switch format {
	case FormatText, 0:
		return RenderText(w, result)
	case FormatJSON:
		return RenderJSON(w, result)
	default:
		return fmt.Errorf("console: output: unknown format %d", format)
	}
}

// RenderDiagnostics writes only the diagnostics of a result, one line per
// problem or the failure error. Callers send it to stderr.
func RenderDiagnostics(w io.Writer, result Result) error {
	if w == nil {
		return errors.New("console: output: nil writer")
	}
	if len(result.Problems) > 0 {
		for _, problem := range result.Problems {
			if _, err := fmt.Fprintln(w, problem.Error()); err != nil {
				return fmt.Errorf("console: write diagnostics: %w", err)
			}
		}
		return nil
	}
	if result.Err != nil {
		if _, err := fmt.Fprintln(w, result.Err.Error()); err != nil {
			return fmt.Errorf("console: write diagnostics: %w", err)
		}
	}
	return nil
}

func renderResult(opts RunOptions, result Result) Result {
	format := opts.Format
	if format == 0 {
		format = FormatText
	}
	switch format {
	case FormatJSON:
		if opts.Stdout != nil {
			if err := RenderJSON(opts.Stdout, result); err != nil {
				return failedRender(result, err)
			}
		}
		if !result.OK() && opts.Stderr != nil {
			_ = RenderDiagnostics(opts.Stderr, result)
		}
	case FormatText:
		if result.OK() {
			if opts.Stdout != nil {
				if err := RenderText(opts.Stdout, result); err != nil {
					return failedRender(result, err)
				}
			}
		} else if opts.Stderr != nil {
			_ = RenderText(opts.Stderr, result)
		}
	default:
		return failedRender(result, fmt.Errorf("console: output: unknown format %d", format))
	}
	return result
}

func failedRender(result Result, err error) Result {
	if result.OK() {
		result.Err = err
		result.ExitCode = ExitCodeFor(err)
		return result
	}
	if result.Err == nil {
		result.Err = err
	}
	return result
}
