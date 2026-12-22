package console

import (
	"context"
	"testing"
)

func TestCheckDefaultActiveDestructiveFlagRequiresAuthorization(t *testing.T) {
	t.Parallel()

	root := Command{
		Name:  "purge",
		Flags: []Flag{{Name: "force", Destructive: true, Default: "true"}},
	}

	code, problems := Check(root, Request{Mode: Machine})
	if code != ExitUnauthorized {
		t.Fatalf("without authorization: got %v, want %v", code, ExitUnauthorized)
	}
	if len(problems) != 1 || problems[0].Kind != Unauthorized || problems[0].Subject != "force" {
		t.Fatalf("without authorization: got problems %v, want one unauthorized for force", problems)
	}

	code, problems = Check(root, Request{Mode: Machine, Authorized: true})
	if code != ExitOK || problems != nil {
		t.Errorf("with authorization: got %v %v, want ok", code, problems)
	}

	code, problems = Check(root, Request{Mode: Machine, Values: map[string]string{"force": "false"}})
	if code != ExitOK || problems != nil {
		t.Errorf("explicit false: got %v %v, want ok", code, problems)
	}

	code, problems = Check(root, Request{Mode: Machine, Values: map[string]string{"force": "true"}})
	if code != ExitUnauthorized || len(problems) != 1 || problems[0].Kind != Unauthorized {
		t.Errorf("explicit true without authorization: got %v %v, want unauthorized", code, problems)
	}

	code, problems = Check(root, Request{Mode: Machine, Values: map[string]string{"force": ""}})
	if code != ExitUnauthorized || len(problems) != 1 || problems[0].Kind != Unauthorized {
		t.Errorf("bare flag without authorization: got %v %v, want unauthorized", code, problems)
	}
}

func TestCheckFalseDefaultDestructiveFlagNeedsNoAuthorization(t *testing.T) {
	t.Parallel()

	for _, def := range []string{"", "false", "False", "0"} {
		root := Command{
			Name:  "purge",
			Flags: []Flag{{Name: "force", Destructive: true, Default: def}},
		}
		code, problems := Check(root, Request{Mode: Machine})
		if code != ExitOK || problems != nil {
			t.Errorf("default %q: got %v %v, want ok", def, code, problems)
		}
	}

	explicit := Command{Name: "purge", Flags: []Flag{{Name: "force", Destructive: true}}}
	code, problems := Check(explicit, Request{Mode: Machine, Values: map[string]string{"force": "false"}})
	if code != ExitOK || problems != nil {
		t.Errorf("explicit false without default: got %v %v, want ok", code, problems)
	}
	code, problems = Check(explicit, Request{Mode: Machine, Values: map[string]string{"force": "yes"}})
	if code != ExitUnauthorized || len(problems) != 1 || problems[0].Kind != Unauthorized {
		t.Errorf("explicit non-boolean value: got %v %v, want unauthorized", code, problems)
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
