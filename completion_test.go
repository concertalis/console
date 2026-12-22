package console

import (
	"bytes"
	"strings"
	"testing"
)

func completionTree() Command {
	return Command{
		Name:  "app",
		Flags: []Flag{{Name: "verbose", Usage: "log every step"}},
		Subcommands: []Command{
			{
				Name:    "db",
				Summary: "database commands",
				Flags:   []Flag{{Name: "force", Usage: "force the action"}},
				Subcommands: []Command{
					{
						Name:    "migrate",
						Summary: "apply migrations",
						Flags:   []Flag{{Name: "to", Usage: "target version"}},
					},
				},
			},
		},
	}
}

func TestCompleteDeterministic(t *testing.T) {
	t.Parallel()

	tree := completionTree()
	for _, shell := range []Shell{ShellBash, ShellZsh, ShellFish} {
		script, err := Complete(tree, shell)
		if err != nil {
			t.Fatalf("Complete(%s): %v", shell, err)
		}
		if strings.TrimSpace(script) == "" {
			t.Errorf("Complete(%s): empty script", shell)
		}
		if !strings.Contains(script, "app") || !strings.Contains(script, "db") || !strings.Contains(script, "migrate") {
			t.Errorf("Complete(%s): script lacks commands:\n%s", shell, script)
		}
		second, secondErr := Complete(tree, shell)
		if secondErr != nil {
			t.Fatalf("Complete(%s) second call: %v", shell, secondErr)
		}
		if script != second {
			t.Errorf("Complete(%s): output is not deterministic", shell)
		}
		var buffer bytes.Buffer
		if writeErr := WriteCompletion(&buffer, tree, shell); writeErr != nil {
			t.Fatalf("WriteCompletion(%s): %v", shell, writeErr)
		}
		if buffer.String() != script {
			t.Errorf("WriteCompletion(%s): output differs from Complete", shell)
		}
	}
	zsh, err := Complete(tree, ShellZsh)
	if err != nil {
		t.Fatalf("Complete(zsh): %v", err)
	}
	if !strings.Contains(zsh, "#compdef app") || !strings.Contains(zsh, "--to") {
		t.Errorf("zsh script:\n%s", zsh)
	}
	fish, err := Complete(tree, ShellFish)
	if err != nil {
		t.Fatalf("Complete(fish): %v", err)
	}
	if !strings.Contains(fish, "complete -c app") || !strings.Contains(fish, "-l to") {
		t.Errorf("fish script:\n%s", fish)
	}
}

func TestShellAndCompletionErrors(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"bash", "zsh", "fish"} {
		shell, err := ParseShell(name)
		if err != nil {
			t.Fatalf("ParseShell(%q): %v", name, err)
		}
		if shell.String() != name {
			t.Errorf("String: got %q, want %q", shell.String(), name)
		}
	}
	if _, err := ParseShell("powershell"); err == nil {
		t.Error("ParseShell(powershell): got nil, want error")
	}
	if _, err := Complete(Command{}, ShellBash); err == nil {
		t.Error("Complete on invalid tree: got nil, want error")
	}
	if _, err := Complete(completionTree(), Shell(9)); err == nil {
		t.Error("Complete on unknown shell: got nil, want error")
	}
	if err := WriteCompletion(nil, completionTree(), ShellBash); err == nil {
		t.Error("WriteCompletion(nil): got nil, want error")
	}
}
