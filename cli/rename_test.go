package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/rwmyers/agent-director/director"
)

// The tests in this file do not run in parallel, for the reasons given in
// setup_directors_test.go.

func TestRenameChangesWhatDirectorsLists(t *testing.T) {
	scratchEnv(t)
	root := t.TempDir()
	establishRoot(t, root, "fake-alpha")
	id := onlyDirector(t, root)

	stop := captureStdout(t)
	err := runDirector(t, "rename", "--config", root, id, "auth lead")
	out := stop()
	if err != nil {
		t.Fatalf("rename = %v, want no error", err)
	}
	if !strings.Contains(out, id) || !strings.Contains(out, "auth lead") {
		t.Errorf("rename printed %q, want the id and the new name", out)
	}

	stop = captureStdout(t)
	err = runDirector(t, "directors", "--config", root)
	out = stop()
	if err != nil {
		t.Fatalf("directors = %v, want no error", err)
	}
	if !strings.Contains(out, id) || !strings.Contains(out, "auth lead") {
		t.Errorf("directors printed %q, want %s listed under its new name", out, id)
	}
}

func TestRenameJSON(t *testing.T) {
	scratchEnv(t)
	root := t.TempDir()
	establishRoot(t, root, "fake-alpha")
	id := onlyDirector(t, root)

	stop := captureStdout(t)
	err := runDirector(t, "rename", "--config", root, "--json", id, "lead")
	out := stop()
	if err != nil {
		t.Fatalf("rename --json = %v, want no error", err)
	}
	var got director.RenameResult
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json.Unmarshal(%q) = %v", out, err)
	}
	want := director.RenameResult{DirectorID: id, Name: "lead", PreviousName: director.DefaultWorkflow}
	if got != want {
		t.Errorf("rename --json = %+v, want %+v", got, want)
	}
}

func TestRenameFailures(t *testing.T) {
	scratchEnv(t)
	root := t.TempDir()
	establishRoot(t, root, "fake-alpha")
	id := onlyDirector(t, root)

	err := runDirector(t, "rename", "--config", root, "dir_nosuchthing", "lead")
	if err == nil || codeFor(err) != exitNotFound {
		t.Errorf("rename of an unknown director = %v, want the not-found exit code", err)
	}
	// An unquoted name with a space must not be cut down to its first word.
	if err := runDirector(t, "rename", "--config", root, id, "auth", "lead"); err == nil {
		t.Error("rename with three arguments = nil, want a refusal")
	}
}
