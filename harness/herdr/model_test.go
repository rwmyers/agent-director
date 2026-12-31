package herdr

import (
	"slices"
	"strings"
	"testing"

	"github.com/rwmyers/agent-director/harness"
)

func TestModel(t *testing.T) {
	t.Parallel()
	adapter := &Adapter{Kind: defaultKind}
	if err := harness.SelectsModel(adapter); err != nil {
		t.Errorf("SelectsModel(%s) = %v, want no error", defaultKind, err)
	}
	args := adapter.agentArgs(harness.SpawnRequest{Model: "some-model"})
	if i := slices.Index(args, "--model"); i < 0 || args[i+1] != "some-model" {
		t.Errorf("agentArgs() = %v, want --model some-model", args)
	}
	if args := adapter.agentArgs(harness.SpawnRequest{}); slices.Contains(args, "--model") {
		t.Errorf("agentArgs() = %v, want no --model when none was chosen", args)
	}

	// The flags of any other agent are not known here, so it must not guess.
	err := harness.SelectsModel(&Adapter{Kind: "codex"})
	if err == nil || !strings.Contains(err.Error(), "codex") {
		t.Errorf("SelectsModel(codex) = %v, want a refusal naming the kind", err)
	}
}
