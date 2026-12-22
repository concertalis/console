package console

import (
	"context"
	"errors"
	"strconv"
)

// ExitCode is a process exit status.
type ExitCode uint8

// The exit codes this package assigns.
const (
	ExitOK           ExitCode = 0
	ExitFailure      ExitCode = 1
	ExitUsage        ExitCode = 2
	ExitUnauthorized ExitCode = 3
)

// String renders the numeric status and a short name.
func (c ExitCode) String() string {
	switch c {
	case ExitOK:
		return "0 ok"
	case ExitFailure:
		return "1 failure"
	case ExitUsage:
		return "2 usage"
	case ExitUnauthorized:
		return "3 unauthorized"
	default:
		return strconv.Itoa(int(c)) + " unknown"
	}
}

// ErrorClass names the stable category an error belongs to.
type ErrorClass uint8

// The error classes this package maps to exit codes.
const (
	ClassFailure ErrorClass = iota + 1
	ClassUsage
	ClassUnauthorized
	ClassCancelled
)

// String renders the lower-case class name.
func (c ErrorClass) String() string {
	switch c {
	case ClassFailure:
		return "failure"
	case ClassUsage:
		return "usage"
	case ClassUnauthorized:
		return "unauthorized"
	case ClassCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// ExitCode maps a class to the stable exit code in ADR 0001.
func (c ErrorClass) ExitCode() ExitCode {
	switch c {
	case ClassUsage:
		return ExitUsage
	case ClassUnauthorized:
		return ExitUnauthorized
	case ClassFailure, ClassCancelled:
		return ExitFailure
	default:
		return ExitFailure
	}
}

// CommandError attaches an error class to a cause. It is the extension point
// for callers that need to map their own failures onto the stable exit table.
type CommandError struct {
	Err   error
	Class ErrorClass
}

// Error renders the wrapped error, or the class name when there is none.
func (e *CommandError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err == nil {
		return e.Class.String()
	}
	return e.Err.Error()
}

// Unwrap exposes the cause to errors.Is and errors.As.
func (e *CommandError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// ExitCode maps the attached class to its stable exit code.
func (e *CommandError) ExitCode() ExitCode {
	if e == nil {
		return ExitFailure
	}
	return e.Class.ExitCode()
}

// ExitCode renders one problem's exit code.
func (p Problem) ExitCode() ExitCode {
	return Problems{p}.ExitCode()
}

// ExitCode renders the highest-severity exit code the problems warrant.
func (p Problems) ExitCode() ExitCode {
	if len(p) == 0 {
		return ExitOK
	}
	for _, problem := range p {
		if problem.Kind == Unauthorized {
			return ExitUnauthorized
		}
	}
	return ExitUsage
}

// ExitCodeFor maps an error to the stable exit code it deserves. A nil error is
// success, usage problems and unauthorized problems map to their ADR codes, a
// cancelled context maps to failure, and any other error is a command failure.
func ExitCodeFor(err error) ExitCode {
	if err == nil {
		return ExitOK
	}
	if commandErr, ok := errors.AsType[*CommandError](err); ok {
		return commandErr.ExitCode()
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return ExitFailure
	}
	if problems, ok := errors.AsType[Problems](err); ok {
		return problems.ExitCode()
	}
	if problem, ok := errors.AsType[Problem](err); ok {
		return problem.ExitCode()
	}
	return ExitFailure
}
