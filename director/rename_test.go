package director

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRename(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 8, 31, 9, 0, 0, 0, time.UTC)

	// reload reads the name back from disk, which is what every later command
	// will see.
	reload := func(t *testing.T, d *Director) *State {
		t.Helper()
		state, err := LoadState(d.State.Path)
		if err != nil {
			t.Fatalf("LoadState() = %v, want no error", err)
		}
		return state
	}

	t.Run("only the name changes", func(t *testing.T) {
		t.Parallel()
		d := newTestDirector(t, &fakeAdapter{name: "fake"}, now)
		engagement, err := d.Spawn(context.Background(), SpawnOptions{Task: "investigate", Brief: "look"})
		if err != nil {
			t.Fatalf("Spawn() = %v, want no error", err)
		}

		result, err := Rename(d.Roots, d.State.DirectorID, "  auth lead ")
		if err != nil {
			t.Fatalf("Rename() = %v, want no error", err)
		}
		want := RenameResult{DirectorID: d.State.DirectorID, Name: "auth lead", PreviousName: "tester"}
		if *result != want {
			t.Errorf("Rename() = %+v, want %+v", *result, want)
		}

		state := reload(t, d)
		if state.Name != "auth lead" {
			t.Errorf("saved name = %q, want %q", state.Name, "auth lead")
		}
		if state.DirectorID != d.State.DirectorID || state.Workflow != d.State.Workflow || !state.CreatedAt.Equal(d.State.CreatedAt) {
			t.Errorf("Rename() changed more than the name: %+v", state)
		}
		if _, ok := state.Engagements[engagement.ID]; !ok {
			t.Errorf("Rename() lost engagement %s", engagement.ID)
		}
	})

	t.Run("a name another director has is refused", func(t *testing.T) {
		t.Parallel()
		d := newTestDirector(t, &fakeAdapter{name: "fake"}, now)
		other, err := Init(d.Roots, "test", "keeper", fixedClock(now))
		if err != nil {
			t.Fatalf("Init() = %v, want no error", err)
		}

		_, err = Rename(d.Roots, d.State.DirectorID, "keeper")
		if err == nil || !strings.Contains(err.Error(), other.DirectorID) {
			t.Errorf("Rename() = %v, want a refusal naming %s", err, other.DirectorID)
		}
		if got := reload(t, d).Name; got != "tester" {
			t.Errorf("name after a refusal = %q, want it unchanged", got)
		}
	})

	t.Run("its own name is not a collision", func(t *testing.T) {
		t.Parallel()
		d := newTestDirector(t, &fakeAdapter{name: "fake"}, now)
		if _, err := Rename(d.Roots, d.State.DirectorID, "tester"); err != nil {
			t.Errorf("Rename() to the current name = %v, want no error", err)
		}
	})

	t.Run("an unusable name is refused", func(t *testing.T) {
		t.Parallel()
		d := newTestDirector(t, &fakeAdapter{name: "fake"}, now)
		for _, name := range []string{"", "  ", "two\nlines", "a\tb"} {
			if _, err := Rename(d.Roots, d.State.DirectorID, name); err == nil {
				t.Errorf("Rename(%q) = nil error, want a refusal", name)
			}
		}
		if got := reload(t, d).Name; got != "tester" {
			t.Errorf("name after refusals = %q, want it unchanged", got)
		}
	})

	t.Run("an unknown director reports what does exist", func(t *testing.T) {
		t.Parallel()
		d := newTestDirector(t, &fakeAdapter{name: "fake"}, now)

		_, err := Rename(d.Roots, "dir_nosuchthing", "lead")
		if !errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), d.State.DirectorID) {
			t.Errorf("Rename() = %v, want ErrNotFound listing %s", err, d.State.DirectorID)
		}
		if _, err := Rename(d.Roots, "", "lead"); !errors.Is(err, ErrNotFound) {
			t.Errorf("Rename() with no id = %v, want ErrNotFound", err)
		}
	})

	t.Run("a director whose workflow is gone can still be renamed", func(t *testing.T) {
		t.Parallel()
		d := newTestDirector(t, &fakeAdapter{name: "fake"}, now)
		if err := os.Remove(filepath.Join(d.Roots.Primary, "workflows", "test.conf")); err != nil {
			t.Fatal(err)
		}
		if _, err := Rename(d.Roots, d.State.DirectorID, "lead"); err != nil {
			t.Fatalf("Rename() = %v, want no error", err)
		}
		if got := reload(t, d).Name; got != "lead" {
			t.Errorf("saved name = %q, want %q", got, "lead")
		}
	})
}
