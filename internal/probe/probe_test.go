package probe

import (
	"strings"
	"testing"
)

func testTree() Command {
	return Command{
		Name:    "app",
		Summary: "the reference application",
		Flags:   []Flag{{Name: "verbose", Usage: "log every step"}},
		Subcommands: []Command{
			{
				Name:    "db",
				Summary: "database commands",
				Subcommands: []Command{
					{
						Name:    "migrate",
						Summary: "apply migrations",
						Flags: []Flag{
							{Name: "to", Usage: "target version", Required: true},
							{Name: "drop", Usage: "drop before migrating", Destructive: true},
						},
					},
				},
			},
			{
				Name:    "new",
				Summary: "scaffold a project",
				Flags:   []Flag{{Name: "interactive", Usage: "ask questions", InteractiveOnly: true}},
			},
		},
	}
}

func TestMode(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"interactive", "machine"} {
		mode, err := ParseMode(name)
		if err != nil {
			t.Fatalf("ParseMode(%q): %v", name, err)
		}
		if mode.String() != name {
			t.Errorf("String: got %q, want %q", mode.String(), name)
		}
	}
	if _, err := ParseMode("batch"); err == nil {
		t.Error("ParseMode(batch): got nil, want an error")
	}
}

func TestExitCode(t *testing.T) {
	t.Parallel()

	type exitCase struct {
		want string
		code ExitCode
	}

	for _, tc := range []exitCase{
		{"0 ok", ExitOK},
		{"1 failure", ExitFailure},
		{"2 usage", ExitUsage},
		{"3 unauthorized", ExitUnauthorized},
	} {
		if got := tc.code.String(); got != tc.want {
			t.Errorf("String: got %q, want %q", got, tc.want)
		}
	}
	if got := ExitCode(9).String(); got != "9 unknown" {
		t.Errorf("String on an unknown code: got %q", got)
	}
}

func TestCommandValidate(t *testing.T) {
	t.Parallel()

	if err := testTree().Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}

	for _, tc := range []struct {
		name    string
		command Command
	}{
		{"empty name", Command{}},
		{"uppercase", Command{Name: "App"}},
		{"duplicate flag", Command{Name: "app", Flags: []Flag{{Name: "a"}, {Name: "a"}}}},
		{"duplicate subcommand", Command{Name: "app", Subcommands: []Command{{Name: "a"}, {Name: "a"}}}},
		{"destructive and interactive", Command{Name: "app", Flags: []Flag{{Name: "x", Destructive: true, InteractiveOnly: true}}}},
		{"bad nested name", Command{Name: "app", Subcommands: []Command{{Name: "A"}}}},
	} {
		if err := tc.command.Validate(); err == nil {
			t.Errorf("%s: got nil, want an error", tc.name)
		}
	}
}

func TestCommandLookup(t *testing.T) {
	t.Parallel()

	tree := testTree()
	command, ok := tree.Lookup("db", "migrate")
	if !ok {
		t.Fatal("Lookup(db migrate): not found")
	}
	if command.Name != "migrate" {
		t.Errorf("Lookup: got %q, want migrate", command.Name)
	}
	if _, ok := tree.Lookup("db", "drop"); ok {
		t.Error("Lookup(db drop): got true, want false")
	}
	if root, ok := tree.Lookup(); !ok || root.Name != "app" {
		t.Error("Lookup with no path must return the root")
	}
}

func TestCheckSuccess(t *testing.T) {
	t.Parallel()

	code, problems := Check(testTree(), Request{
		Path:   []string{"db", "migrate"},
		Values: map[string]string{"to": "20261202"},
		Mode:   Machine,
	})
	if problems != nil {
		t.Fatalf("Check: %v", problems)
	}
	if code != ExitOK {
		t.Errorf("Check: got %v, want 0 ok", code)
	}
}

func TestCheckProblems(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name     string
		request  Request
		want     ProblemKind
		wantExit ExitCode
	}{
		{
			name:     "unknown command",
			request:  Request{Path: []string{"db", "drop"}},
			want:     UnknownCommand,
			wantExit: ExitUsage,
		},
		{
			name:     "unknown flag",
			request:  Request{Path: []string{"db", "migrate"}, Values: map[string]string{"to": "1", "force": ""}},
			want:     UnknownFlag,
			wantExit: ExitUsage,
		},
		{
			name:     "missing required flag",
			request:  Request{Path: []string{"db", "migrate"}},
			want:     MissingFlag,
			wantExit: ExitUsage,
		},
		{
			name:     "interactive flag in machine mode",
			request:  Request{Path: []string{"new"}, Values: map[string]string{"interactive": "yes"}, Mode: Machine},
			want:     InteractiveOnlyFlag,
			wantExit: ExitUsage,
		},
		{
			name:     "destructive without authorization",
			request:  Request{Path: []string{"db", "migrate"}, Values: map[string]string{"to": "1", "drop": ""}},
			want:     Unauthorized,
			wantExit: ExitUnauthorized,
		},
	}
	for _, tc := range cases {
		code, problems := Check(testTree(), tc.request)
		if problems == nil {
			t.Errorf("%s: got nil problems", tc.name)
			continue
		}
		if code != tc.wantExit {
			t.Errorf("%s: got exit %v, want %v", tc.name, code, tc.wantExit)
		}
		found := false
		for _, problem := range problems {
			if problem.Kind == tc.want {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: %v does not contain %s", tc.name, problems, tc.want)
		}
	}
}

func TestCheckAuthorizedDestructive(t *testing.T) {
	t.Parallel()

	code, problems := Check(testTree(), Request{
		Path:       []string{"db", "migrate"},
		Values:     map[string]string{"to": "1", "drop": ""},
		Mode:       Machine,
		Authorized: true,
	})
	if problems != nil {
		t.Fatalf("Check: %v", problems)
	}
	if code != ExitOK {
		t.Errorf("Check: got %v, want 0 ok", code)
	}
}

func TestCheckDeterministic(t *testing.T) {
	t.Parallel()

	request := Request{Path: []string{"db", "migrate"}, Values: map[string]string{"zzz": "", "aaa": ""}}
	_, first := Check(testTree(), request)
	_, second := Check(testTree(), request)
	if first.Error() != second.Error() {
		t.Errorf("Check is not deterministic:\n%s\n---\n%s", first.Error(), second.Error())
	}
	if !strings.Contains(first.Error(), "console problems:") {
		t.Errorf("Error: got %q", first.Error())
	}
}

func TestProblemsErrorWhenEmpty(t *testing.T) {
	t.Parallel()

	if got := (Problems{}).Error(); got != "" {
		t.Errorf("Error on an empty slice: got %q, want an empty string", got)
	}
}
