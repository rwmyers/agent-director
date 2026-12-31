package director

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rwmyers/agent-director/harness"
)

// modelAdapter is a fake harness that can run a chosen model and be resumed.
type modelAdapter struct {
	*fakeAdapter
	resumes []harness.ResumeRequest
}

func (m *modelAdapter) SelectsModel() error { return nil }

func (m *modelAdapter) Resume(_ context.Context, req harness.ResumeRequest) (harness.SpawnResult, error) {
	m.resumes = append(m.resumes, req)
	return harness.SpawnResult{Ref: req.Ref + "-again"}, nil
}

// loadModels loads a workflow with the given top-level and task lines and
// returns its one task.
func loadModels(t *testing.T, global, task string) (Task, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "w.conf")
	writeFile(t, path, global+"\n[permission.p]\nallow = read\n[task.t]\npermissions = p\n"+task+"\n")
	workflow, err := LoadWorkflow(path)
	if err != nil {
		return Task{}, err
	}
	return workflow.Task("t")
}

func TestModelFor(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name, global, task string
		want               map[string]string
	}{
		{"nothing set", "", "", map[string]string{"a": "", "b": ""}},
		{"plain applies anywhere", "", "model = x", map[string]string{"a": "x", "b": "x"}},
		{"per harness", "", "model.a = x\nmodel.b = y", map[string]string{"a": "x", "b": "y", "c": ""}},
		{"per harness beats plain", "", "model = x\nmodel.b = y", map[string]string{"a": "x", "b": "y"}},
		{"workflow default", "model = x\nmodel.b = y", "", map[string]string{"a": "x", "b": "y"}},
		{"task overrides one harness and keeps the rest", "model = x\nmodel.b = y", "model.a = z", map[string]string{"a": "z", "b": "y", "c": "x"}},
		{"a plain task model beats a specific workflow one", "model.b = y", "model = z", map[string]string{"a": "z", "b": "z"}},
		{"empty means the harness default", "model = x", "model.b =", map[string]string{"a": "x", "b": ""}},
		{"empty plain clears the workflow", "model = x\nmodel.b = y", "model =", map[string]string{"a": "", "b": ""}},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			task, err := loadModels(t, test.global, test.task)
			if err != nil {
				t.Fatalf("LoadWorkflow() = %v, want no error", err)
			}
			got := map[string]string{}
			for name := range test.want {
				got[name] = task.ModelFor(name)
			}
			if !maps.Equal(got, test.want) {
				t.Errorf("ModelFor() = %v, want %v", got, test.want)
			}
		})
	}

	if _, err := loadModels(t, "", "model. = x"); err == nil {
		t.Error("LoadWorkflow() with `model.` = nil error, want a refusal")
	}
}

func modelDirector(t *testing.T, models map[string]string) (*Director, *modelAdapter) {
	t.Helper()
	base := &fakeAdapter{name: "fake", observation: harness.Observation{Found: true, Lifecycle: harness.LifecycleWorking}}
	d := newTestDirector(t, base, time.Date(2026, 8, 31, 9, 0, 0, 0, time.UTC))
	adapter := &modelAdapter{fakeAdapter: base}
	d.Lookup = func(string) (harness.Adapter, error) { return adapter, nil }
	setModels(d, models)
	return d, adapter
}

func setModels(d *Director, models map[string]string) {
	task := d.Workflow.Tasks["investigate"]
	task.Models = models
	d.Workflow.Tasks["investigate"] = task
}

func TestSpawnedModelIsKept(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	d, adapter := modelDirector(t, map[string]string{"fake": "big-1"})

	engagement, err := d.Spawn(ctx, SpawnOptions{Task: "investigate", Brief: "look"})
	if err != nil {
		t.Fatalf("Spawn() = %v, want no error", err)
	}
	if got := adapter.spawns[0].Model; got != "big-1" {
		t.Errorf("SpawnRequest.Model = %q, want big-1", got)
	}
	state, err := LoadState(d.State.Path)
	if err != nil {
		t.Fatal(err)
	}
	if got := state.Engagements[engagement.ID].Model; got != "big-1" {
		t.Errorf("saved model = %q, want big-1", got)
	}

	// The workflow moving on must not move a conversation already under way.
	setModels(d, map[string]string{"fake": "other"})

	if err := d.Send(ctx, engagement.ID, "hello"); err != nil {
		t.Fatalf("Send() = %v, want no error", err)
	}
	if got := adapter.sends[0].Model; got != "big-1" {
		t.Errorf("SendRequest.Model = %q, want big-1", got)
	}
	if _, err := d.Resume(ctx, engagement.ID, ResumeOptions{}); err != nil {
		t.Fatalf("Resume() = %v, want no error", err)
	}
	forked, err := d.Resume(ctx, engagement.ID, ResumeOptions{Fork: true})
	if err != nil {
		t.Fatalf("Resume(fork) = %v, want no error", err)
	}
	for i, req := range adapter.resumes {
		if req.Model != "big-1" {
			t.Errorf("resume %d Model = %q, want big-1", i, req.Model)
		}
	}
	if forked.Model != "big-1" {
		t.Errorf("forked model = %q, want big-1", forked.Model)
	}
}

func TestSpawnOnAHarnessThatCannotChooseAModel(t *testing.T) {
	t.Parallel()
	// fakeAdapter does not implement ModelSelector, like any adapter written
	// before it existed.
	adapter := &fakeAdapter{name: "fake"}
	d := newTestDirector(t, adapter, time.Now())

	setModels(d, map[string]string{AnyHarness: "big-1"})
	_, err := d.Spawn(context.Background(), SpawnOptions{Task: "investigate", Brief: "look"})
	if err == nil {
		t.Fatal("Spawn() = nil error, want a refusal rather than an ignored model")
	}
	for _, want := range []string{"big-1", "fake", "model.fake"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to mention %q", err, want)
		}
	}
	if len(adapter.spawns) != 0 || len(d.State.Engagements) != 0 {
		t.Error("the refused spawn left something behind")
	}

	// Following the advice in the error has to work.
	setModels(d, map[string]string{AnyHarness: "big-1", "fake": ""})
	engagement, err := d.Spawn(context.Background(), SpawnOptions{Task: "investigate", Brief: "look"})
	if err != nil {
		t.Fatalf("Spawn() with the harness default = %v, want no error", err)
	}
	if engagement.Detail["model_note"] != "" {
		t.Errorf("model_note = %q, want none when the default was asked for", engagement.Detail["model_note"])
	}
}

func TestSpawnSaysWhenNoModelIsNamedForTheHarness(t *testing.T) {
	t.Parallel()
	d, adapter := modelDirector(t, map[string]string{"elsewhere": "big-1"})
	engagement, err := d.Spawn(context.Background(), SpawnOptions{Task: "investigate", Brief: "look"})
	if err != nil {
		t.Fatalf("Spawn() = %v, want no error", err)
	}
	if adapter.spawns[0].Model != "" || engagement.Model != "" {
		t.Error("a model named for another harness was used here")
	}
	if note := engagement.Detail["model_note"]; !strings.Contains(note, "elsewhere") || !strings.Contains(note, "fake") {
		t.Errorf("model_note = %q, want it to name both harnesses", note)
	}
}

func TestNoModelLeavesTheStateFileAsItWas(t *testing.T) {
	t.Parallel()
	d, _ := modelDirector(t, nil)
	if _, err := d.Spawn(context.Background(), SpawnOptions{Task: "investigate", Brief: "look"}); err != nil {
		t.Fatalf("Spawn() = %v, want no error", err)
	}
	body, err := os.ReadFile(d.State.Path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "\nmodel = ") || strings.Contains(string(body), "model_note") {
		t.Errorf("state mentions a model when none was chosen:\n%s", body)
	}
}
