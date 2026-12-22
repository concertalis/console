package console

import (
	"context"
	"encoding"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// AuthorizeFlag is the reserved option that Parse and TypedCommand.Parse
// accept as explicit authorization for destructive options. It is stripped
// before a request is checked and never appears in Request.Values.
const AuthorizeFlag = "authorize"

// Option declares one typed named option (--name).
//
// Parse converts the raw string to T. When Parse is nil, string, bool, the
// integer and float kinds, time.Duration and encoding.TextUnmarshaler values
// are supported.
//
// The field order follows the declaration callers read from top to bottom.
//
//nolint:govet // fieldalignment: public declaration order mirrors the docs.
type Option[T any] struct {
	Name            string
	Usage           string
	Default         T
	Required        bool
	Destructive     bool
	InteractiveOnly bool
	Parse           func(string) (T, error)
}

// OptionDef is implemented by Option[T]. Its methods are sealed to this
// package so a TypedCommand can hold options of different typed values.
type OptionDef interface {
	optionFlag() Flag
	optionName() string
	optionParse(raw string) (any, error)
	optionDefault() any
	optionRequired() bool
	optionBool() bool
}

// Flag converts the typed option to the ADR 0001 Flag shape.
func (o Option[T]) Flag() Flag {
	return o.optionFlag()
}

// Value reads the typed value from a parsed set of values. The second result
// is false when the command did not produce a value for the option.
func (o Option[T]) Value(values Values) (T, bool) {
	raw, ok := values.options[o.Name]
	if !ok {
		var zero T
		return zero, false
	}
	typed, ok := raw.(T)
	if !ok {
		var zero T
		return zero, false
	}
	return typed, true
}

func (o Option[T]) optionFlag() Flag {
	return Flag{
		Name:            o.Name,
		Usage:           o.Usage,
		Default:         formatDefault(o.Default),
		Required:        o.Required,
		Destructive:     o.Destructive,
		InteractiveOnly: o.InteractiveOnly,
		Boolean:         isBoolType[T]() && o.Parse == nil,
		ZeroDefault:     isZeroDefault(o.Default),
	}
}

func isZeroDefault[T any](value T) bool {
	reflected := reflect.ValueOf(value)
	return !reflected.IsValid() || reflected.IsZero()
}

func (o Option[T]) optionName() string { return o.Name }

func (o Option[T]) optionParse(raw string) (any, error) {
	return parseTyped(o.Parse, raw)
}

func (o Option[T]) optionDefault() any { return o.Default }

func (o Option[T]) optionRequired() bool { return o.Required }

func (o Option[T]) optionBool() bool { return isBoolType[T]() }

// Arg declares one typed positional argument.
//
// Parse follows the same rules as Option.Parse.
//
//nolint:govet // fieldalignment: public declaration order mirrors the docs.
type Arg[T any] struct {
	Name     string
	Usage    string
	Default  T
	Required bool
	Parse    func(string) (T, error)
}

// ArgDef is implemented by Arg[T].
type ArgDef interface {
	argName() string
	argParse(raw string) (any, error)
	argDefault() any
	argRequired() bool
}

// Value reads the typed argument value from a parsed set of values.
func (a Arg[T]) Value(values Values) (T, bool) {
	raw, ok := values.args[a.Name]
	if !ok {
		var zero T
		return zero, false
	}
	typed, ok := raw.(T)
	if !ok {
		var zero T
		return zero, false
	}
	return typed, true
}

func (a Arg[T]) argName() string { return a.Name }

func (a Arg[T]) argParse(raw string) (any, error) {
	return parseTyped(a.Parse, raw)
}

func (a Arg[T]) argDefault() any { return a.Default }

func (a Arg[T]) argRequired() bool { return a.Required }

func parseTyped[T any](parse func(string) (T, error), raw string) (any, error) {
	if parse != nil {
		value, err := parse(raw)
		if err != nil {
			return nil, err
		}
		return value, nil
	}
	var value T
	switch target := any(&value).(type) {
	case *string:
		*target = raw
	case *bool:
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("console: want a boolean: %w", err)
		}
		*target = parsed
	case *int:
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return nil, fmt.Errorf("console: want an integer: %w", err)
		}
		*target = parsed
	case *int8:
		parsed, err := strconv.ParseInt(raw, 10, 8)
		if err != nil {
			return nil, fmt.Errorf("console: want an int8: %w", err)
		}
		*target = int8(parsed)
	case *int16:
		parsed, err := strconv.ParseInt(raw, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("console: want an int16: %w", err)
		}
		*target = int16(parsed)
	case *int32:
		parsed, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("console: want an int32: %w", err)
		}
		*target = int32(parsed)
	case *int64:
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("console: want an int64: %w", err)
		}
		*target = parsed
	case *uint:
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("console: want an unsigned integer: %w", err)
		}
		*target = uint(parsed)
	case *uint8:
		parsed, err := strconv.ParseUint(raw, 10, 8)
		if err != nil {
			return nil, fmt.Errorf("console: want a uint8: %w", err)
		}
		*target = uint8(parsed)
	case *uint16:
		parsed, err := strconv.ParseUint(raw, 10, 16)
		if err != nil {
			return nil, fmt.Errorf("console: want a uint16: %w", err)
		}
		*target = uint16(parsed)
	case *uint32:
		parsed, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			return nil, fmt.Errorf("console: want a uint32: %w", err)
		}
		*target = uint32(parsed)
	case *uint64:
		parsed, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("console: want a uint64: %w", err)
		}
		*target = parsed
	case *float32:
		parsed, err := strconv.ParseFloat(raw, 32)
		if err != nil {
			return nil, fmt.Errorf("console: want a float32: %w", err)
		}
		*target = float32(parsed)
	case *float64:
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, fmt.Errorf("console: want a float64: %w", err)
		}
		*target = parsed
	case *time.Duration:
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("console: want a duration: %w", err)
		}
		*target = parsed
	case encoding.TextUnmarshaler:
		if err := target.UnmarshalText([]byte(raw)); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("console: no parser for %T, set Parse", value)
	}
	return value, nil
}

func isBoolType[T any]() bool {
	var zero T
	_, ok := any(zero).(bool)
	return ok
}

func formatDefault(value any) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(value)
}

// Values is the typed result of parsing a TypedCommand invocation.
//
// The three maps are kept together; the type is small and not hot.
type Values struct {
	options  map[string]any
	args     map[string]any
	provided map[string]bool
}

// Provided reports whether the invocation explicitly supplied name.
func (v Values) Provided(name string) bool {
	return v.provided[name]
}

// Handler runs one resolved typed command.
type Handler func(ctx context.Context, values Values) (any, error)

// TypedCommand declares a command with typed options, positional arguments,
// subcommands and a handler. It projects to the ADR 0001 Command tree through
// Command so Check, completion and output share one declaration.
//
//nolint:govet // fieldalignment: declaration fields read in documented order.
type TypedCommand struct {
	Name        string
	Summary     string
	Args        []ArgDef
	Options     []OptionDef
	Subcommands []TypedCommand
	Handler     Handler
}

// Command projects the typed tree onto the ADR 0001 command tree.
func (c TypedCommand) Command() Command {
	flags := make([]Flag, 0, len(c.Options))
	for _, option := range c.Options {
		if option != nil {
			flags = append(flags, option.optionFlag())
		}
	}
	subcommands := make([]Command, 0, len(c.Subcommands))
	for _, sub := range c.Subcommands {
		subcommands = append(subcommands, sub.Command())
	}
	return Command{
		Name:        c.Name,
		Summary:     c.Summary,
		Flags:       flags,
		Subcommands: subcommands,
	}
}

// Validate checks the typed tree recursively.
func (c TypedCommand) Validate() error {
	if !validName(c.Name) {
		return errors.New("console: command.name: want lower-case segments")
	}
	flags := make(map[string]struct{}, len(c.Options))
	for _, option := range c.Options {
		if option == nil {
			return errors.New("console: command.options: nil option in " + c.Name)
		}
		name := option.optionName()
		if !validName(name) {
			return errors.New("console: command.options: want lower-case names, got " + strconv.Quote(name))
		}
		if name == AuthorizeFlag {
			return errors.New("console: command.options: " + AuthorizeFlag + " is reserved")
		}
		if _, ok := flags[name]; ok {
			return errors.New("console: command.options: duplicate " + name)
		}
		flags[name] = struct{}{}
		flag := option.optionFlag()
		if flag.Destructive && flag.InteractiveOnly {
			return errors.New("console: command.options: " + name + " cannot be both destructive and interactive-only")
		}
	}
	argNames := make(map[string]struct{}, len(c.Args))
	for _, arg := range c.Args {
		if arg == nil {
			return errors.New("console: command.args: nil argument in " + c.Name)
		}
		name := arg.argName()
		if !validName(name) {
			return errors.New("console: command.args: want lower-case names, got " + strconv.Quote(name))
		}
		if _, ok := argNames[name]; ok {
			return errors.New("console: command.args: duplicate " + name)
		}
		if _, ok := flags[name]; ok {
			return errors.New("console: command.args: " + name + " is already an option")
		}
		argNames[name] = struct{}{}
	}
	names := make(map[string]struct{}, len(c.Subcommands))
	for _, sub := range c.Subcommands {
		if err := sub.Validate(); err != nil {
			return err
		}
		if _, ok := names[sub.Name]; ok {
			return errors.New("console: command.subcommands: duplicate " + sub.Name)
		}
		names[sub.Name] = struct{}{}
	}
	return nil
}

// Lookup walks the subcommand path and returns the typed command it names.
func (c TypedCommand) Lookup(path ...string) (TypedCommand, bool) {
	current := c
	for _, name := range path {
		next, ok := current.subcommand(name)
		if !ok {
			return TypedCommand{}, false
		}
		current = next
	}
	return current, true
}

func (c TypedCommand) subcommand(name string) (TypedCommand, bool) {
	for _, sub := range c.Subcommands {
		if sub.Name == name {
			return sub, true
		}
	}
	return TypedCommand{}, false
}

func (c TypedCommand) option(name string) (OptionDef, bool) {
	for _, option := range c.Options {
		if option != nil && option.optionName() == name {
			return option, true
		}
	}
	return nil, false
}

// Invocation is one parsed typed invocation.
//
// Request and Values are read together; handler is the resolved leaf.
//
//nolint:govet // fieldalignment: public fields lead the small internal handle.
type Invocation struct {
	Request Request
	Values  Values
	handler Handler
}

// Parse parses argv (without the program name) against an ADR 0001 command
// tree. It recognizes --name=value, --name value, bare flags as empty strings
// and the reserved --authorize option.
func Parse(root Command, argv []string, mode Mode, authorized bool) (Request, Problems) {
	request := Request{
		Values:     make(map[string]string),
		Mode:       mode,
		Authorized: authorized,
	}
	var problems Problems
	current := root
	var path []string
	positionalOnly := false
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		if !positionalOnly && token == "--" {
			positionalOnly = true
			continue
		}
		if !positionalOnly && strings.HasPrefix(token, "--") {
			name, raw, hasValue := strings.Cut(token[2:], "=")
			if name == "" {
				problems = append(problems, Problem{Kind: UnknownFlag, Subject: token, Detail: "empty flag name"})
				continue
			}
			if name == AuthorizeFlag {
				if !hasValue {
					request.Authorized = true
					continue
				}
				parsed, err := strconv.ParseBool(raw)
				if err != nil {
					problems = append(problems, Problem{Kind: InvalidArgument, Subject: name, Detail: "want a boolean"})
					continue
				}
				request.Authorized = parsed
				continue
			}
			if !hasValue && i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--") {
				i++
				raw = argv[i]
			}
			request.Values[name] = raw
			continue
		}
		if sub, ok := current.subcommand(token); ok {
			current = sub
			path = append(path, token)
			continue
		}
		subject := strings.Join(append(append([]string{}, path...), token), " ")
		problems = append(problems, Problem{Kind: UnknownCommand, Subject: subject, Detail: "no such command"})
	}
	request.Path = path
	_, checkProblems := Check(root, request)
	problems = mergeProblems(problems, checkProblems)
	return request, problems
}

// Parse resolves argv against the typed tree, applies defaults, parses typed
// values and checks the resulting request against the command's projected tree.
// authorized carries authorization from the caller's own flag; --authorize on
// argv also grants it.
func (c TypedCommand) Parse(argv []string, mode Mode, authorized bool) (Invocation, Problems) {
	invocation := Invocation{
		Request: Request{
			Values:     make(map[string]string),
			Mode:       mode,
			Authorized: authorized,
		},
		Values: Values{
			options:  make(map[string]any),
			args:     make(map[string]any),
			provided: make(map[string]bool),
		},
	}
	if err := c.Validate(); err != nil {
		problem := Problem{Kind: InvalidCommand, Subject: c.Name, Detail: err.Error()}
		invocation.Request.Path = []string{}
		return invocation, Problems{problem}
	}

	var problems Problems
	current := c
	var path []string
	var positional []string
	rawOptions := make(map[string]string)
	missingValue := make(map[string]bool)
	positionalOnly := false

	for i := 0; i < len(argv); i++ {
		token := argv[i]
		if !positionalOnly && token == "--" {
			positionalOnly = true
			continue
		}
		if !positionalOnly && strings.HasPrefix(token, "--") {
			name, raw, hasValue := strings.Cut(token[2:], "=")
			if name == "" {
				problems = append(problems, Problem{Kind: UnknownFlag, Subject: token, Detail: "empty flag name"})
				continue
			}
			if name == AuthorizeFlag {
				if !hasValue {
					invocation.Request.Authorized = true
					continue
				}
				parsed, err := strconv.ParseBool(raw)
				if err != nil {
					problems = append(problems, Problem{Kind: InvalidArgument, Subject: name, Detail: "want a boolean"})
					continue
				}
				invocation.Request.Authorized = parsed
				continue
			}
			option, known := current.option(name)
			if !known {
				invocation.Request.Values[name] = raw
				continue
			}
			if !hasValue {
				switch {
				case option.optionBool():
					raw = "true"
				case i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--"):
					i++
					raw = argv[i]
				default:
					problems = append(problems, Problem{Kind: MissingFlag, Subject: name, Detail: "flag needs a value"})
					missingValue[name] = true
					invocation.Request.Values[name] = ""
					continue
				}
			}
			rawOptions[name] = raw
			invocation.Request.Values[name] = raw
			continue
		}
		if !positionalOnly {
			if sub, ok := current.subcommand(token); ok && len(positional) == 0 {
				current = sub
				path = append(path, token)
				continue
			}
			if len(current.Subcommands) > 0 {
				subject := strings.Join(append(append([]string{}, path...), token), " ")
				problems = append(problems, Problem{Kind: UnknownCommand, Subject: subject, Detail: "no such command"})
				continue
			}
		}
		positional = append(positional, token)
	}

	invocation.Request.Path = path
	invocation.handler = current.Handler

	if len(positional) > len(current.Args) {
		for _, extra := range positional[len(current.Args):] {
			problems = append(problems, Problem{Kind: UnexpectedArgument, Subject: extra, Detail: "not accepted by " + current.Name})
		}
		positional = positional[:len(current.Args)]
	}
	for i, arg := range current.Args {
		if arg == nil {
			continue
		}
		name := arg.argName()
		if i < len(positional) {
			raw := positional[i]
			invocation.Values.provided[name] = true
			typed, err := arg.argParse(raw)
			if err != nil {
				problems = append(problems, Problem{Kind: InvalidArgument, Subject: name, Detail: err.Error()})
				continue
			}
			invocation.Values.args[name] = typed
			continue
		}
		if arg.argRequired() {
			problems = append(problems, Problem{Kind: MissingArgument, Subject: name, Detail: "required by " + current.Name})
			continue
		}
		invocation.Values.args[name] = arg.argDefault()
	}
	for _, option := range current.Options {
		if option == nil {
			continue
		}
		name := option.optionName()
		raw, provided := rawOptions[name]
		if !provided {
			if option.optionRequired() {
				continue
			}
			invocation.Values.options[name] = option.optionDefault()
			continue
		}
		if missingValue[name] {
			continue
		}
		invocation.Values.provided[name] = true
		typed, err := option.optionParse(raw)
		if err != nil {
			problems = append(problems, Problem{Kind: InvalidArgument, Subject: name, Detail: err.Error()})
			continue
		}
		invocation.Values.options[name] = typed
	}

	_, checkProblems := Check(c.Command(), invocation.Request)
	problems = mergeProblems(problems, checkProblems)
	return invocation, problems
}

// RunOptions configures Run.
//
//nolint:govet // fieldalignment: options read in declaration order.
type RunOptions struct {
	Mode       Mode
	Authorized bool
	Format     Format
	Stdout     io.Writer
	Stderr     io.Writer
}

// Result is the outcome of running one typed command.
//
// ExitCode, command, data, problems and error are read together by callers and
// renderers; the type is not hot.
//
//nolint:govet // fieldalignment: public fields lead the result in documented order.
type Result struct {
	ExitCode ExitCode
	Command  []string
	Data     any
	Problems Problems
	Err      error
}

// OK reports whether the invocation succeeded.
func (r Result) OK() bool {
	return r.ExitCode == ExitOK
}

// Run parses argv, checks the invocation, runs the resolved handler, maps its
// outcome to a stable exit code and renders the result to opts.Stdout and
// opts.Stderr. The handler receives ctx; cancelling ctx stops the wait for a
// running handler even if it does not observe ctx itself.
func Run(ctx context.Context, root TypedCommand, argv []string, opts RunOptions) Result {
	return renderResult(opts, execute(ctx, root, argv, opts))
}

func execute(ctx context.Context, root TypedCommand, argv []string, opts RunOptions) Result {
	result := Result{ExitCode: ExitFailure}
	if err := ctx.Err(); err != nil {
		result.Err = err
		result.ExitCode = ExitCodeFor(err)
		return result
	}
	invocation, problems := root.Parse(argv, opts.Mode, opts.Authorized)
	result.Command = append([]string{root.Name}, invocation.Request.Path...)
	if len(problems) > 0 {
		result.Problems = problems
		result.ExitCode = problems.ExitCode()
		result.Err = problems
		return result
	}
	if invocation.handler == nil {
		result.ExitCode = ExitFailure
		result.Err = errors.New("console: command has no handler: " + strings.Join(result.Command, " "))
		return result
	}

	type handlerOutcome struct {
		data any
		err  error
	}
	done := make(chan handlerOutcome, 1)
	go func() {
		data, err := invocation.handler(ctx, invocation.Values)
		done <- handlerOutcome{data: data, err: err}
	}()
	select {
	case outcome := <-done:
		if outcome.err != nil {
			result.Err = outcome.err
			result.ExitCode = ExitCodeFor(outcome.err)
			return result
		}
		if err := ctx.Err(); err != nil {
			result.Err = err
			result.ExitCode = ExitCodeFor(err)
			return result
		}
		result.Data = outcome.data
		result.ExitCode = ExitOK
		return result
	case <-ctx.Done():
		result.Err = ctx.Err()
		result.ExitCode = ExitCodeFor(result.Err)
		return result
	}
}
