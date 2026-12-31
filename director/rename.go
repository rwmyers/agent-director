package director

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// RenameResult reports what happened.
type RenameResult struct {
	DirectorID   string `json:"director"`
	Name         string `json:"name"`
	PreviousName string `json:"previous_name"`
}

// Rename changes the label a director is listed under.
//
// Only the label changes. Everything refers to a director by its identifier, so
// this is safe while its fleet is running and while a conversation is attached.
//
// It works on the record alone rather than going through Open, because a
// director whose workflow has been removed is still listed by name and can
// still be usefully renamed.
//
// A name another director here already has is refused, where Init would suffix
// it. Init often picks the name itself; here somebody chose it, and answering
// with a different one would be ignoring what they asked for.
func Rename(roots Roots, id, name string) (*RenameResult, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: no director named to rename", ErrNotFound)
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("a director's name cannot be empty")
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return nil, fmt.Errorf("a director's name must be a single line of plain text, not %q", name)
	}

	// Checked before taking the lock, so that a mistyped id gets an explanation
	// rather than leaving a lock beside a record that does not exist.
	state, err := loadDirector(roots, id)
	if err != nil {
		return nil, err
	}

	// An unreadable record has no name to collide with.
	existing, _ := ListDirectors(roots.Primary)
	for _, other := range existing {
		if other.DirectorID != state.DirectorID && other.Name == name {
			return nil, fmt.Errorf("director %s is already named %q under %s; pick another name", other.DirectorID, name, roots.Primary)
		}
	}

	result := &RenameResult{DirectorID: state.DirectorID, Name: name}
	d := &Director{Roots: roots, State: state}
	if err := d.mutate(func(state *State) error {
		result.PreviousName = state.Name
		state.Name = name
		return nil
	}); err != nil {
		return nil, err
	}
	return result, nil
}
