package console_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/concertalis/console"
)

func ExampleCheck() {
	root := console.Command{
		Name: "app",
		Subcommands: []console.Command{{
			Name:  "migrate",
			Flags: []console.Flag{{Name: "to", Required: true}},
		}},
	}
	code, problems := console.Check(root, console.Request{
		Path: []string{"migrate"},
		Mode: console.Machine,
	})
	fmt.Println(code)
	for _, problem := range problems {
		fmt.Println(problem.Kind, problem.Subject)
	}
	// Output:
	// 2 usage
	// missing flag to
}

func ExampleParse() {
	root := console.Command{
		Name: "app",
		Subcommands: []console.Command{{
			Name:  "migrate",
			Flags: []console.Flag{{Name: "to"}},
		}},
	}
	request, problems := console.Parse(root, []string{"migrate", "--to", "42"}, console.Machine, false)
	if len(problems) > 0 {
		panic(problems)
	}
	fmt.Println(request.Path, request.Values["to"], request.Mode)
	// Output: [migrate] 42 machine
}

func ExampleTypedCommand_Parse() {
	count := console.Option[int]{Name: "count", Default: 3}
	label := console.Arg[string]{Name: "label", Required: true}
	cmd := console.TypedCommand{
		Name:    "migrate",
		Args:    []console.ArgDef{label},
		Options: []console.OptionDef{count},
		Handler: func(_ context.Context, _ console.Values) (any, error) {
			return "migrated", nil
		},
	}
	invocation, problems := cmd.Parse([]string{"--count", "5", "nightly"}, console.Machine, false)
	if len(problems) > 0 {
		panic(problems)
	}
	parsedCount, _ := count.Value(invocation.Values)
	parsedLabel, _ := label.Value(invocation.Values)
	fmt.Println(parsedCount, parsedLabel, invocation.Values.Provided("count"))
	// Output: 5 nightly true
}

func ExampleRun() {
	root := console.TypedCommand{
		Name: "app",
		Handler: func(_ context.Context, _ console.Values) (any, error) {
			return "migrated", nil
		},
	}
	var stdout bytes.Buffer
	result := console.Run(context.Background(), root, nil, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
		Stdout: &stdout,
	})
	fmt.Println(result.ExitCode)
	fmt.Print(stdout.String())
	// Output:
	// 0 ok
	// {"schema_version":1,"ok":true,"exit_code":0,"command":["app"],"data":"migrated"}
}

func ExampleRun_failure() {
	root := console.TypedCommand{
		Name: "app",
		Args: []console.ArgDef{console.Arg[string]{Name: "target", Required: true}},
		Handler: func(_ context.Context, _ console.Values) (any, error) {
			return "exported", nil
		},
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	result := console.Run(context.Background(), root, nil, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
		Stdout: &stdout,
		Stderr: &stderr,
	})
	fmt.Println(result.ExitCode)
	fmt.Print(stdout.String())
	fmt.Print(stderr.String())
	// Output:
	// 2 usage
	// {"schema_version":1,"ok":false,"exit_code":2,"command":["app"],"problems":[{"kind":"missing argument","subject":"target","detail":"required by app"}]}
	// missing argument: target: required by app
}

func ExampleRenderJSON() {
	var stdout bytes.Buffer
	result := console.Result{
		ExitCode: console.ExitFailure,
		Command:  []string{"app", "fail"},
		Err:      errors.New("boom"),
	}
	if err := console.RenderJSON(&stdout, result); err != nil {
		panic(err)
	}
	fmt.Print(stdout.String())
	// Output: {"schema_version":1,"ok":false,"exit_code":1,"command":["app","fail"],"error":"boom"}
}

func ExampleRenderText() {
	var stdout bytes.Buffer
	result := console.Result{ExitCode: console.ExitOK, Data: "ready"}
	if err := console.RenderText(&stdout, result); err != nil {
		panic(err)
	}
	fmt.Print(stdout.String())
	// Output:
	// schema_version: 1
	// status: 0 ok
	// data: ready
}

func ExampleRender() {
	var stdout bytes.Buffer
	if err := console.Render(&stdout, console.FormatJSON, console.Result{ExitCode: console.ExitOK}); err != nil {
		panic(err)
	}
	fmt.Print(stdout.String())
	// Output: {"schema_version":1,"ok":true,"exit_code":0}
}

func ExampleComplete() {
	tree := console.Command{
		Name:        "app",
		Subcommands: []console.Command{{Name: "db", Summary: "database commands"}},
	}
	script, err := console.Complete(tree, console.ShellBash)
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Split(script, "\n")[0])
	// Output: # bash completion for app
}

func ExampleWriteCompletion() {
	tree := console.Command{
		Name:        "app",
		Subcommands: []console.Command{{Name: "db", Summary: "database commands"}},
	}
	var out bytes.Buffer
	if err := console.WriteCompletion(&out, tree, console.ShellFish); err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(out.String(), "complete -c app"))
	// Output: true
}

func ExampleExitCodeFor() {
	usage := &console.CommandError{Class: console.ClassUsage, Err: errors.New("missing value")}
	fmt.Println(
		console.ExitCodeFor(usage),
		console.ExitCodeFor(context.Canceled),
		console.ExitCodeFor(nil),
	)
	// Output: 2 usage 1 failure 0 ok
}

func ExampleParseMode() {
	mode, err := console.ParseMode("machine")
	if err != nil {
		panic(err)
	}
	fmt.Println(mode)
	// Output: machine
}

func ExampleParseFormat() {
	format, err := console.ParseFormat("json")
	if err != nil {
		panic(err)
	}
	fmt.Println(format)
	// Output: json
}

func ExampleParseShell() {
	shell, err := console.ParseShell("zsh")
	if err != nil {
		panic(err)
	}
	fmt.Println(shell)
	// Output: zsh
}

func ExampleCommand_Validate() {
	root := console.Command{Name: "app", Flags: []console.Flag{{Name: "verbose"}}}
	fmt.Println(root.Validate())
	// Output: <nil>
}

func ExampleCommand_Lookup() {
	root := console.Command{Name: "app", Subcommands: []console.Command{{Name: "db"}}}
	command, ok := root.Lookup("db")
	fmt.Println(command.Name, ok)
	// Output: db true
}
