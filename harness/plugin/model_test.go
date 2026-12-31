package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/rwmyers/agent-director/harness"
)

func TestSelectsModel(t *testing.T) {
	t.Parallel()
	declares := adapterFor(t, "declares", `echo '{"api_version":1,"name":"declares","enforces":[],"models":true}'`)
	if err := harness.SelectsModel(declares); err != nil {
		t.Errorf("SelectsModel() = %v, want no error for a plugin that declares it", err)
	}
	silent := adapterFor(t, "silent", `echo '{"api_version":1,"name":"silent","enforces":[]}'`)
	if err := harness.SelectsModel(silent); err == nil {
		t.Error("SelectsModel() = nil, want a refusal for a plugin that never declared it")
	}
}

// TestModelOnTheWire pins the field name docs/HARNESS-PLUGINS.md promises, and
// that a plugin is sent nothing new when no model was chosen.
func TestModelOnTheWire(t *testing.T) {
	t.Parallel()
	for _, model := range []string{"some-model", ""} {
		seen := filepath.Join(t.TempDir(), "request")
		adapter := adapterFor(t, "records", "")
		script := "#!/bin/sh\nif [ \"$1\" = describe ]; then echo '{\"api_version\":1,\"models\":true}'; exit; fi\ncat > '" + seen + "'\necho '{\"ref\":\"r\"}'\n"
		if err := os.WriteFile(adapter.client.Path, []byte(script), 0o700); err != nil { // #nosec G306 -- a test fixture that must be executable
			t.Fatal(err)
		}
		if _, err := adapter.Spawn(context.Background(), harness.SpawnRequest{ID: "e", Model: model}); err != nil {
			t.Fatalf("Spawn() = %v, want no error", err)
		}
		body, err := os.ReadFile(seen)
		if err != nil {
			t.Fatal(err)
		}
		var request struct {
			Params map[string]any `json:"params"`
		}
		if err := json.Unmarshal(body, &request); err != nil {
			t.Fatal(err)
		}
		got, present := request.Params["Model"]
		if present != (model != "") || (present && got != model) {
			t.Errorf("params.Model = %v (present %v), want %q", got, present, model)
		}
	}
}
