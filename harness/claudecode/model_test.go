package claudecode

import (
	"slices"
	"testing"

	"github.com/rwmyers/agent-director/harness"
)

func TestModelArgs(t *testing.T) {
	t.Parallel()
	// Spawn and send each start a new process, so each has to name the model.
	build := map[string]func(model string) []string{
		"spawn": func(model string) []string {
			return New().spawnArgs("ref", harness.SpawnRequest{Allow: readOnly, Model: model})
		},
		"send": func(model string) []string {
			return sendArgs(harness.SendRequest{Ref: "ref", Text: "hello", Model: model})
		},
	}
	for name, args := range build {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			with := args("some-model")
			if i := slices.Index(with, "--model"); i < 0 || with[i+1] != "some-model" {
				t.Errorf("args = %v, want --model some-model", with)
			}
			if without := args(""); slices.Contains(without, "--model") {
				t.Errorf("args = %v, want no --model when none was chosen", without)
			}
		})
	}

	args := sendArgs(harness.SendRequest{Ref: "ref", Text: "hello", Model: "m"})
	if args[len(args)-1] != "hello" {
		t.Errorf("sendArgs() = %v, want the text last", args)
	}
}
