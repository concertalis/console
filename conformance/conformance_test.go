package conformance_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/concertalis/console"
	"github.com/concertalis/console/conformance"
)

func sampleTree() console.TypedCommand {
	drop := console.Option[bool]{Name: "drop", Destructive: true}
	target := console.Arg[string]{Name: "target", Required: true}
	return console.TypedCommand{
		Name: "app",
		Subcommands: []console.TypedCommand{{
			Name:    "migrate",
			Args:    []console.ArgDef{target},
			Options: []console.OptionDef{drop},
			Handler: func(_ context.Context, values console.Values) (any, error) {
				label, _ := target.Value(values)
				dropped, _ := drop.Value(values)
				return map[string]any{"target": label, "drop": dropped}, nil
			},
		}},
	}
}

func TestVerifyTree(t *testing.T) {
	t.Parallel()

	conformance.RequireTree(t, sampleTree())
	if err := conformance.VerifyTree(console.TypedCommand{}); err == nil {
		t.Error("VerifyTree on an empty tree: got nil, want error")
	}
}

func TestJSONInvocationSuccessAndFailure(t *testing.T) {
	t.Parallel()

	success := conformance.Run(context.Background(), sampleTree(), []string{"migrate", "nightly"}, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
	})
	conformance.RequireExit(t, success, console.ExitOK)
	envelope := conformance.RequireJSONInvocation(t, success)
	if !envelope.OK || envelope.ExitCode != 0 {
		t.Errorf("success envelope: ok=%v exit_code=%d", envelope.OK, envelope.ExitCode)
	}

	failure := conformance.Run(context.Background(), sampleTree(), []string{"migrate"}, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
	})
	conformance.RequireExit(t, failure, console.ExitUsage)
	failedEnvelope := conformance.RequireJSONInvocation(t, failure)
	if failedEnvelope.OK || failedEnvelope.ExitCode != int(console.ExitUsage) {
		t.Errorf("failure envelope: ok=%v exit_code=%d", failedEnvelope.OK, failedEnvelope.ExitCode)
	}
	if failure.Stderr == "" {
		t.Error("failure stderr: got empty, want diagnostics")
	}

	unauthorized := conformance.Run(context.Background(), sampleTree(), []string{"migrate", "nightly", "--drop"}, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
	})
	conformance.RequireExit(t, unauthorized, console.ExitUnauthorized)
	conformance.RequireJSONInvocation(t, unauthorized)

	authorized := conformance.Run(context.Background(), sampleTree(), []string{"migrate", "nightly", "--drop", "--authorize"}, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
	})
	conformance.RequireExit(t, authorized, console.ExitOK)
	conformance.RequireJSONInvocation(t, authorized)
}

func TestJSONInvocationHandlerErrorAndCancellation(t *testing.T) {
	t.Parallel()

	boom := console.TypedCommand{
		Name: "boom",
		Handler: func(_ context.Context, _ console.Values) (any, error) {
			return nil, errors.New("boom")
		},
	}
	failed := conformance.Run(context.Background(), boom, nil, console.RunOptions{
		Mode:   console.Machine,
		Format: console.FormatJSON,
	})
	conformance.RequireExit(t, failed, console.ExitFailure)
	envelope := conformance.RequireJSONInvocation(t, failed)
	if envelope.Error != "boom" {
		t.Errorf("error: got %q, want boom", envelope.Error)
	}

	started := make(chan struct{})
	slow := console.TypedCommand{
		Name: "slow",
		Handler: func(ctx context.Context, _ console.Values) (any, error) {
			close(started)
			<-ctx.Done()
			return nil, ctx.Err()
		},
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	type captured struct {
		invocation conformance.Invocation
	}
	done := make(chan captured, 1)
	go func() {
		done <- captured{invocation: conformance.Run(ctx, slow, nil, console.RunOptions{
			Mode:   console.Machine,
			Format: console.FormatJSON,
		})}
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("handler did not start")
	}
	cancel()
	select {
	case out := <-done:
		conformance.RequireExit(t, out.invocation, console.ExitFailure)
		conformance.RequireJSONInvocation(t, out.invocation)
	case <-time.After(2 * time.Second):
		t.Fatal("canceled command did not return")
	}
}

func TestDecodeEnvelopeRejectsBadInput(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name  string
		input string
	}{
		{"empty", ""},
		{"not json", "usage: app\n"},
		{"wrong version", `{"schema_version":2,"ok":true,"exit_code":0}`},
		{"trailing data", `{"schema_version":1,"ok":true,"exit_code":0} {}`},
	} {
		if _, err := conformance.DecodeEnvelope(tc.input); err == nil {
			t.Errorf("%s: got nil, want error", tc.name)
		}
	}
	if _, err := conformance.DecodeEnvelope(`{"schema_version":1,"ok":true,"exit_code":0}`); err != nil {
		t.Errorf("valid envelope: %v", err)
	}
}

func TestRequireFailureMessages(t *testing.T) {
	t.Parallel()

	invocation := conformance.Invocation{
		Format: console.FormatText,
		Result: console.Result{ExitCode: console.ExitOK},
		Stdout: "schema_version: 1\nstatus: 0 ok\n",
	}
	if err := conformance.VerifyJSONInvocation(invocation); err == nil || !strings.Contains(err.Error(), "want json") {
		t.Errorf("VerifyJSONInvocation on text: got %v", err)
	}
}
