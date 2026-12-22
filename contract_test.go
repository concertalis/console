package console

import (
	"context"
	"testing"
	"time"
)

func TestCheckRawFlagAuthorizationRules(t *testing.T) {
	t.Parallel()

	// A raw non-boolean flag never declares itself boolean, so any supplied
	// value is active and any non-empty default is active.
	nonBool := Command{
		Name:  "purge",
		Flags: []Flag{{Name: "force", Destructive: true}},
	}
	for _, value := range []string{"", "false", "0", "f", "true", "x"} {
		code, problems := Check(nonBool, Request{Mode: Machine, Values: map[string]string{"force": value}})
		if code != ExitUnauthorized || len(problems) != 1 || problems[0].Kind != Unauthorized {
			t.Errorf("raw non-boolean supplied %q: got %v %v, want unauthorized", value, code, problems)
		}
	}
	code, problems := Check(nonBool, Request{Mode: Machine})
	if code != ExitOK || problems != nil {
		t.Errorf("raw non-boolean empty default omitted: got %v %v, want ok", code, problems)
	}
	for _, def := range []string{"false", "0", "f", "true", "x"} {
		root := Command{
			Name:  "purge",
			Flags: []Flag{{Name: "force", Destructive: true, Default: def}},
		}
		gotCode, gotProblems := Check(root, Request{Mode: Machine})
		if gotCode != ExitUnauthorized || len(gotProblems) != 1 || gotProblems[0].Kind != Unauthorized {
			t.Errorf("raw non-boolean default %q omitted: got %v %v, want unauthorized", def, gotCode, gotProblems)
		}
	}

	// A raw flag that declares itself boolean follows the boolean rules.
	boolFlag := Command{
		Name:  "purge",
		Flags: []Flag{{Name: "force", Destructive: true, Boolean: true}},
	}
	for _, value := range []string{"", "true", "1", "t", "yes"} {
		gotCode, gotProblems := Check(boolFlag, Request{Mode: Machine, Values: map[string]string{"force": value}})
		if gotCode != ExitUnauthorized || len(gotProblems) != 1 || gotProblems[0].Kind != Unauthorized {
			t.Errorf("raw boolean supplied %q: got %v %v, want unauthorized", value, gotCode, gotProblems)
		}
	}
	for _, value := range []string{"false", "0", "f", "FALSE"} {
		gotCode, gotProblems := Check(boolFlag, Request{Mode: Machine, Values: map[string]string{"force": value}})
		if gotCode != ExitOK || gotProblems != nil {
			t.Errorf("raw boolean supplied %q: got %v %v, want ok", value, gotCode, gotProblems)
		}
	}
	code, problems = Check(boolFlag, Request{Mode: Machine})
	if code != ExitOK || problems != nil {
		t.Errorf("raw boolean empty default omitted: got %v %v, want ok", code, problems)
	}
	for _, def := range []string{"false", "0", "f", "FALSE"} {
		root := Command{
			Name:  "purge",
			Flags: []Flag{{Name: "force", Destructive: true, Boolean: true, Default: def}},
		}
		gotCode, gotProblems := Check(root, Request{Mode: Machine})
		if gotCode != ExitOK || gotProblems != nil {
			t.Errorf("raw boolean default %q omitted: got %v %v, want ok", def, gotCode, gotProblems)
		}
	}
	for _, def := range []string{"true", "1", "t", "TRUE"} {
		root := Command{
			Name:  "purge",
			Flags: []Flag{{Name: "force", Destructive: true, Boolean: true, Default: def}},
		}
		gotCode, gotProblems := Check(root, Request{Mode: Machine})
		if gotCode != ExitUnauthorized || len(gotProblems) != 1 || gotProblems[0].Kind != Unauthorized {
			t.Errorf("raw boolean default %q omitted: got %v %v, want unauthorized", def, gotCode, gotProblems)
		}
	}
}

func TestTypedDestructiveAuthorizationTable(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name    string
		option  OptionDef
		argv    []string
		refused bool
	}{
		{
			name:    "string value",
			option:  Option[string]{Name: "drop-table", Destructive: true},
			argv:    []string{"--drop-table", "users"},
			refused: true,
		},
		{
			name:    "string f",
			option:  Option[string]{Name: "drop-table", Destructive: true},
			argv:    []string{"--drop-table", "f"},
			refused: true,
		},
		{
			name:    "string zero",
			option:  Option[string]{Name: "drop-table", Destructive: true},
			argv:    []string{"--drop-table", "0"},
			refused: true,
		},
		{
			name:    "string false",
			option:  Option[string]{Name: "drop-table", Destructive: true},
			argv:    []string{"--drop-table", "false"},
			refused: true,
		},
		{
			name:    "int zero supplied",
			option:  Option[int]{Name: "keep-backups", Destructive: true},
			argv:    []string{"--keep-backups", "0"},
			refused: true,
		},
		{
			name:    "duration zero default omitted",
			option:  Option[time.Duration]{Name: "grace", Destructive: true},
			refused: false,
		},
		{
			name:    "duration nonzero default omitted",
			option:  Option[time.Duration]{Name: "grace", Destructive: true, Default: time.Second},
			refused: true,
		},
		{
			name:    "int nonzero default omitted",
			option:  Option[int]{Name: "keep-backups", Destructive: true, Default: 3},
			refused: true,
		},
		{
			name:    "string nonzero default omitted",
			option:  Option[string]{Name: "mode", Destructive: true, Default: "x"},
			refused: true,
		},
		{
			name:    "bool supplied bare",
			option:  Option[bool]{Name: "drop", Destructive: true},
			argv:    []string{"--drop"},
			refused: true,
		},
		{
			name:    "bool supplied true",
			option:  Option[bool]{Name: "drop", Destructive: true},
			argv:    []string{"--drop=true"},
			refused: true,
		},
		{
			name:    "bool supplied false",
			option:  Option[bool]{Name: "drop", Destructive: true},
			argv:    []string{"--drop=false"},
			refused: false,
		},
		{
			name:    "bool default true omitted",
			option:  Option[bool]{Name: "drop", Destructive: true, Default: true},
			refused: true,
		},
		{
			name:    "bool default false omitted",
			option:  Option[bool]{Name: "drop", Destructive: true, Default: false},
			refused: false,
		},
		{
			name: "custom bool parser false supplied",
			option: Option[bool]{Name: "drop", Destructive: true, Parse: func(string) (bool, error) {
				return false, nil
			}},
			argv:    []string{"--drop=false"},
			refused: true,
		},
		{
			name: "custom bool parser true default omitted",
			option: Option[bool]{Name: "drop", Destructive: true, Default: true, Parse: func(string) (bool, error) {
				return true, nil
			}},
			refused: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			runs := 0
			root := TypedCommand{
				Name:    "db",
				Options: []OptionDef{tc.option},
				Handler: func(_ context.Context, _ Values) (any, error) {
					runs++
					return 0, nil
				},
			}

			_, problems := root.Parse(tc.argv, Machine, false)
			if tc.refused {
				if problems.ExitCode() != ExitUnauthorized {
					t.Errorf("Parse without authorization: got exit %v (%v), want %v", problems.ExitCode(), problems, ExitUnauthorized)
				}
			} else if len(problems) != 0 {
				t.Errorf("Parse without authorization: got %v, want none", problems)
			}

			result := Run(context.Background(), root, tc.argv, RunOptions{Mode: Machine})
			if tc.refused {
				if result.ExitCode != ExitUnauthorized {
					t.Errorf("Run without authorization: got %v (%v), want %v", result.ExitCode, result.Err, ExitUnauthorized)
				}
				if runs != 0 {
					t.Errorf("Run without authorization ran the handler %d times, want 0", runs)
				}
			} else {
				if result.ExitCode != ExitOK {
					t.Errorf("Run without authorization: got %v (%v), want ok", result.ExitCode, result.Err)
				}
				if runs != 1 {
					t.Errorf("Run without authorization ran the handler %d times, want 1", runs)
				}
			}

			authorized := Run(context.Background(), root, tc.argv, RunOptions{Mode: Machine, Authorized: true})
			if authorized.ExitCode != ExitOK {
				t.Errorf("Run with Authorized: got %v (%v), want ok", authorized.ExitCode, authorized.Err)
			}
		})
	}
}

func TestTypedParseDefaultTrueDestructiveOption(t *testing.T) {
	t.Parallel()

	force := Option[bool]{Name: "force", Destructive: true, Default: true}
	runs := 0
	root := TypedCommand{
		Name:    "purge",
		Options: []OptionDef{force},
		Handler: func(_ context.Context, values Values) (any, error) {
			runs++
			active, _ := force.Value(values)
			return active, nil
		},
	}

	_, problems := root.Parse(nil, Machine, false)
	if problems.ExitCode() != ExitUnauthorized {
		t.Errorf("Parse without authorization: got exit %v, want %v", problems.ExitCode(), ExitUnauthorized)
	}
	if len(problems) != 1 || problems[0].Kind != Unauthorized || problems[0].Subject != "force" {
		t.Errorf("Parse without authorization: got problems %v, want one unauthorized for force", problems)
	}

	invocation, problems := root.Parse([]string{"--authorize"}, Machine, false)
	if len(problems) != 0 {
		t.Fatalf("Parse --authorize: %v", problems)
	}
	if active, ok := force.Value(invocation.Values); !ok || !active {
		t.Errorf("default value: got %v (%v), want true", active, ok)
	}

	if _, authorizedParse := root.Parse(nil, Machine, true); len(authorizedParse) != 0 {
		t.Errorf("Parse authorized: %v", authorizedParse)
	}

	disabled, problems := root.Parse([]string{"--force=false"}, Machine, false)
	if len(problems) != 0 {
		t.Fatalf("Parse --force=false: %v", problems)
	}
	if active, ok := force.Value(disabled.Values); !ok || active {
		t.Errorf("--force=false value: got %v (%v), want false", active, ok)
	}

	result := Run(context.Background(), root, nil, RunOptions{Mode: Machine})
	if result.ExitCode != ExitUnauthorized {
		t.Errorf("Run without authorization: got %v, want %v", result.ExitCode, ExitUnauthorized)
	}
	if len(result.Problems) != 1 || result.Problems[0].Kind != Unauthorized {
		t.Errorf("Run without authorization: got problems %v, want one unauthorized", result.Problems)
	}
	if runs != 0 {
		t.Fatalf("Run without authorization executed the handler %d times", runs)
	}

	authorized := Run(context.Background(), root, nil, RunOptions{Mode: Machine, Authorized: true})
	if authorized.ExitCode != ExitOK {
		t.Errorf("Run with Authorized: got %v (%v), want ok", authorized.ExitCode, authorized.Err)
	}
	if runs != 1 {
		t.Errorf("Run with Authorized: handler runs = %d, want 1", runs)
	}

	flagAuthorized := Run(context.Background(), root, []string{"--authorize"}, RunOptions{Mode: Machine})
	if flagAuthorized.ExitCode != ExitOK {
		t.Errorf("Run with --authorize: got %v (%v), want ok", flagAuthorized.ExitCode, flagAuthorized.Err)
	}
	if runs != 2 {
		t.Errorf("Run with --authorize: handler runs = %d, want 2", runs)
	}

	explicitFalse := Run(context.Background(), root, []string{"--force=false"}, RunOptions{Mode: Machine})
	if explicitFalse.ExitCode != ExitOK {
		t.Errorf("Run with --force=false: got %v (%v), want ok", explicitFalse.ExitCode, explicitFalse.Err)
	}
}
