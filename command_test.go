package console

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func typedTestTree() TypedCommand {
	to := Option[string]{Name: "to", Usage: "target version", Required: true}
	drop := Option[bool]{Name: "drop", Usage: "drop before migrating", Destructive: true}
	interactive := Option[bool]{Name: "interactive", Usage: "ask questions", InteractiveOnly: true}
	steps := Option[int]{Name: "steps", Usage: "step count", Default: 3}
	label := Arg[string]{Name: "label", Usage: "migration label", Default: "unnamed"}
	return TypedCommand{
		Name:    "app",
		Summary: "the reference application",
		Subcommands: []TypedCommand{
			{
				Name:    "db",
				Summary: "database commands",
				Subcommands: []TypedCommand{
					{
						Name:    "migrate",
						Summary: "apply migrations",
						Args:    []ArgDef{label},
						Options: []OptionDef{to, drop, steps},
						Handler: func(ctx context.Context, values Values) (any, error) {
							target, _ := to.Value(values)
							stepCount, _ := steps.Value(values)
							arg, _ := label.Value(values)
							return map[string]any{"to": target, "steps": stepCount, "label": arg}, nil
						},
					},
				},
			},
			{
				Name:    "new",
				Summary: "scaffold a project",
				Options: []OptionDef{interactive, to},
				Handler: func(_ context.Context, values Values) (any, error) {
					return values.Provided("interactive"), nil
				},
			},
		},
	}
}

func TestTypedParseDefaultsAndTypes(t *testing.T) {
	t.Parallel()

	label := Arg[string]{Name: "label", Default: "unnamed"}
	verbose := Option[bool]{Name: "verbose", Default: false}
	count := Option[int]{Name: "count", Default: 3}
	wait := Option[time.Duration]{Name: "wait", Default: 2 * time.Second}
	dry := Option[bool]{Name: "dry", Default: true}
	ratio := Option[float64]{Name: "ratio", Default: 0.5}
	cmd := TypedCommand{
		Name:    "run",
		Args:    []ArgDef{label},
		Options: []OptionDef{verbose, count, wait, dry, ratio},
		Handler: func(_ context.Context, _ Values) (any, error) { return "ok", nil },
	}

	invocation, problems := cmd.Parse([]string{"--count", "7", "--verbose", "--wait=1500ms", "--dry=false", "--ratio", "0.75", "nightly"}, Interactive, false)
	if len(problems) > 0 {
		t.Fatalf("Parse: %v", problems)
	}
	if got, ok := count.Value(invocation.Values); !ok || got != 7 {
		t.Errorf("count: got %d (%v), want 7", got, ok)
	}
	if got, ok := verbose.Value(invocation.Values); !ok || !got {
		t.Errorf("verbose: got %v (%v), want true", got, ok)
	}
	if got := invocation.Values.Provided("verbose"); !got {
		t.Error("verbose: Provided should be true")
	}
	if got, ok := dry.Value(invocation.Values); !ok || got {
		t.Errorf("dry: got %v (%v), want false", got, ok)
	}
	if got, ok := wait.Value(invocation.Values); !ok || got != 1500*time.Millisecond {
		t.Errorf("wait: got %v (%v), want 1.5s", got, ok)
	}
	if got, ok := ratio.Value(invocation.Values); !ok || got != 0.75 {
		t.Errorf("ratio: got %v (%v), want 0.75", got, ok)
	}
	if got, ok := label.Value(invocation.Values); !ok || got != "nightly" {
		t.Errorf("label: got %q (%v), want nightly", got, ok)
	}

	defaults, defaultProblems := cmd.Parse(nil, Machine, false)
	if len(defaultProblems) > 0 {
		t.Fatalf("Parse defaults: %v", defaultProblems)
	}
	if got, ok := count.Value(defaults.Values); !ok || got != 3 {
		t.Errorf("default count: got %d (%v), want 3", got, ok)
	}
	if got, ok := label.Value(defaults.Values); !ok || got != "unnamed" {
		t.Errorf("default label: got %q (%v), want unnamed", got, ok)
	}
	if got, ok := dry.Value(defaults.Values); !ok || !got {
		t.Errorf("default dry: got %v (%v), want true", got, ok)
	}
	if got := defaults.Values.Provided("count"); got {
		t.Error("default count: Provided should be false")
	}
}

func TestTypedParseMissingRequiredArgument(t *testing.T) {
	t.Parallel()

	root := TypedCommand{
		Name: "export",
		Args: []ArgDef{Arg[string]{Name: "target", Required: true}},
		Handler: func(_ context.Context, _ Values) (any, error) {
			return "exported", nil
		},
	}
	result := Run(context.Background(), root, nil, RunOptions{Mode: Machine})
	if result.ExitCode != ExitUsage {
		t.Errorf("exit code: got %v, want %v", result.ExitCode, ExitUsage)
	}
	if len(result.Problems) != 1 || result.Problems[0].Kind != MissingArgument || result.Problems[0].Subject != "target" {
		t.Fatalf("problems: got %v, want one missing argument for target", result.Problems)
	}
	if result.Problems.ExitCode() != ExitUsage {
		t.Errorf("Problems.ExitCode: got %v, want %v", result.Problems.ExitCode(), ExitUsage)
	}
}

func TestTypedParseErrors(t *testing.T) {
	t.Parallel()

	tree := typedTestTree()
	type parseCase struct {
		name     string
		argv     []string
		wantKind ProblemKind
	}
	cases := []parseCase{
		{"invalid option value", []string{"db", "migrate", "--to", "1", "--steps", "many"}, InvalidArgument},
		{"missing option value", []string{"db", "migrate", "--to"}, MissingFlag},
		{"missing required option", []string{"db", "migrate"}, MissingFlag},
		{"unknown option", []string{"db", "migrate", "--to", "1", "--force"}, UnknownFlag},
		{"unknown command", []string{"db", "rollback"}, UnknownCommand},
		{"unexpected argument", []string{"db", "migrate", "--to", "1", "a", "b"}, UnexpectedArgument},
	}
	for _, tc := range cases {
		_, problems := tree.Parse(tc.argv, Interactive, false)
		found := false
		for _, problem := range problems {
			if problem.Kind == tc.wantKind {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: got problems %v, want kind %s", tc.name, problems, tc.wantKind)
		}
		if problems.ExitCode() != ExitUsage {
			t.Errorf("%s: exit code got %v, want %v", tc.name, problems.ExitCode(), ExitUsage)
		}
	}
}

func TestTypedValidation(t *testing.T) {
	t.Parallel()

	good := typedTestTree()
	if err := good.Validate(); err != nil {
		t.Fatalf("Validate on good tree: %v", err)
	}
	cases := map[string]TypedCommand{
		"empty name":              {},
		"reserved option":         {Name: "app", Options: []OptionDef{Option[string]{Name: AuthorizeFlag}}},
		"duplicate option":        {Name: "app", Options: []OptionDef{Option[string]{Name: "a"}, Option[int]{Name: "a"}}},
		"duplicate arg":           {Name: "app", Args: []ArgDef{Arg[string]{Name: "a"}, Arg[int]{Name: "a"}}},
		"arg option clash":        {Name: "app", Args: []ArgDef{Arg[string]{Name: "a"}}, Options: []OptionDef{Option[string]{Name: "a"}}},
		"destructive interactive": {Name: "app", Options: []OptionDef{Option[bool]{Name: "x", Destructive: true, InteractiveOnly: true}}},
	}
	for name, root := range cases {
		if err := root.Validate(); err == nil {
			t.Errorf("%s: got nil, want an error", name)
		}
	}
}

func TestTypedRunMachineModeAuthorization(t *testing.T) {
	t.Parallel()

	tree := typedTestTree()
	interactive := Run(context.Background(), tree, []string{"new", "--to", "1", "--interactive"}, RunOptions{Mode: Machine})
	if interactive.ExitCode != ExitUsage {
		t.Errorf("interactive in machine mode: got %v, want %v", interactive.ExitCode, ExitUsage)
	}
	hasInteractiveProblem := false
	for _, problem := range interactive.Problems {
		if problem.Kind == InteractiveOnlyFlag {
			hasInteractiveProblem = true
		}
	}
	if !hasInteractiveProblem {
		t.Errorf("interactive in machine mode: problems %v lack interactive-only flag", interactive.Problems)
	}

	unauthorized := Run(context.Background(), tree, []string{"db", "migrate", "--to", "1", "--drop"}, RunOptions{Mode: Machine})
	if unauthorized.ExitCode != ExitUnauthorized {
		t.Errorf("destructive without authorization: got %v, want %v", unauthorized.ExitCode, ExitUnauthorized)
	}
	if unauthorized.ExitCode == ExitOK {
		t.Error("destructive without authorization must exit non-zero")
	}

	authorizedOption := Run(context.Background(), tree, []string{"db", "migrate", "--to", "1", "--drop"}, RunOptions{Mode: Machine, Authorized: true})
	if authorizedOption.ExitCode != ExitOK {
		t.Errorf("destructive with RunOptions.Authorized: got %v (%v), want ok", authorizedOption.ExitCode, authorizedOption.Err)
	}

	authorizedFlag := Run(context.Background(), tree, []string{"db", "migrate", "--to", "1", "--drop", "--authorize"}, RunOptions{Mode: Machine})
	if authorizedFlag.ExitCode != ExitOK {
		t.Errorf("destructive with --authorize: got %v (%v), want ok", authorizedFlag.ExitCode, authorizedFlag.Err)
	}
	for _, problem := range authorizedFlag.Problems {
		if problem.Subject == AuthorizeFlag {
			t.Error("--authorize must not leak into problems")
		}
	}
}

func TestRunCancellationStopsCommand(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	root := TypedCommand{
		Name: "slow",
		Handler: func(ctx context.Context, _ Values) (any, error) {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type outcome struct {
		result Result
	}
	done := make(chan outcome, 1)
	go func() {
		done <- outcome{result: Run(ctx, root, nil, RunOptions{Mode: Machine})}
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	cancel()
	select {
	case out := <-done:
		if out.result.ExitCode != ExitFailure {
			t.Errorf("cancelled exit code: got %v, want %v", out.result.ExitCode, ExitFailure)
		}
		if !errors.Is(out.result.Err, context.Canceled) {
			t.Errorf("cancelled error: got %v, want context.Canceled", out.result.Err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancellation")
	}

	cancelled, stop := context.WithCancel(context.Background())
	stop()
	early := Run(cancelled, root, nil, RunOptions{Mode: Machine})
	if early.ExitCode != ExitFailure || !errors.Is(early.Err, context.Canceled) {
		t.Errorf("pre-cancelled context: got exit %v err %v", early.ExitCode, early.Err)
	}
}

func TestExitCodeFor(t *testing.T) {
	t.Parallel()

	type exitCase struct {
		err  error
		name string
		want ExitCode
	}
	cases := []exitCase{
		{name: "nil", err: nil, want: ExitOK},
		{name: "failure", err: errors.New("boom"), want: ExitFailure},
		{name: "usage class", err: &CommandError{Class: ClassUsage, Err: errors.New("bad")}, want: ExitUsage},
		{name: "unauthorized class", err: &CommandError{Class: ClassUnauthorized}, want: ExitUnauthorized},
		{name: "cancelled class", err: &CommandError{Class: ClassCancelled}, want: ExitFailure},
		{name: "class failure", err: &CommandError{Class: ClassFailure}, want: ExitFailure},
		{name: "wrapped context cancellation", err: errors.Join(context.Canceled, errors.New("extra")), want: ExitFailure},
		{name: "problems usage", err: Problems{{Kind: MissingFlag, Subject: "a"}}, want: ExitUsage},
		{name: "problems unauthorized wins", err: Problems{{Kind: MissingFlag, Subject: "a"}, {Kind: Unauthorized, Subject: "b"}}, want: ExitUnauthorized},
		{name: "problem unauthorized", err: Problem{Kind: Unauthorized, Subject: "x"}, want: ExitUnauthorized},
	}
	for _, tc := range cases {
		if got := ExitCodeFor(tc.err); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	for _, code := range []ExitCode{ExitFailure, ExitUsage, ExitUnauthorized} {
		class := ClassFailure
		switch code {
		case ExitUsage:
			class = ClassUsage
		case ExitUnauthorized:
			class = ClassUnauthorized
		}
		if class.ExitCode() != code {
			t.Errorf("class %s maps to %v, want %v", class, class.ExitCode(), code)
		}
	}
}

func TestCheckAndParseContract(t *testing.T) {
	t.Parallel()

	root := Command{
		Name: "app",
		Subcommands: []Command{{
			Name:  "migrate",
			Flags: []Flag{{Name: "to", Required: true}, {Name: "drop", Destructive: true}},
		}},
	}
	request, problems := Parse(root, []string{"migrate", "--to", "42", "--drop"}, Machine, false)
	if len(problems) == 0 {
		t.Fatal("Parse: got no problems, want unauthorized")
	}
	if problems.ExitCode() != ExitUnauthorized {
		t.Errorf("Parse problems exit: got %v, want %v", problems.ExitCode(), ExitUnauthorized)
	}
	if request.Values["to"] != "42" {
		t.Errorf("Parse values: got %q, want 42", request.Values["to"])
	}
	code, checkProblems := Check(root, request)
	if code != ExitUnauthorized || checkProblems == nil {
		t.Errorf("Check: got %v %v, want unauthorized problems", code, checkProblems)
	}
	authorized, authorizedProblems := Parse(root, []string{"migrate", "--to", "42", "--authorize"}, Machine, false)
	if len(authorizedProblems) > 0 {
		t.Fatalf("Parse --authorize: %v", authorizedProblems)
	}
	if !authorized.Authorized {
		t.Error("Parse --authorize: Authorized should be true")
	}

	mode, modeErr := ParseMode("machine")
	if modeErr != nil || mode != Machine || !strings.Contains(mode.String(), "machine") {
		t.Errorf("ParseMode: got %v %v", mode, modeErr)
	}
}
