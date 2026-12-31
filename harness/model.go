package harness

import "fmt"

// ModelSelector is the optional ability to run a conversation on a chosen
// model.
//
// It is optional so that an adapter written before it existed still compiles
// and still spawns when no model is chosen. What it may not do is have a choice
// silently dropped: an agent on the wrong model looks exactly like one on the
// right model, so nobody would find out.
type ModelSelector interface {
	// SelectsModel returns nil when this adapter honours SpawnRequest.Model,
	// and otherwise an error saying why it cannot.
	//
	// It is a method rather than a marker because the answer can depend on more
	// than the adapter's type: a plugin has to be asked, and herdr depends on
	// which agent it launches. It says nothing about whether a particular model
	// exists, which only the harness knows and reports when it starts.
	SelectsModel() error
}

// SelectsModel reports whether an adapter can run a chosen model, returning nil
// when it can and the reason when it cannot.
func SelectsModel(adapter Adapter) error {
	selector, ok := adapter.(ModelSelector)
	if !ok {
		return fmt.Errorf("%s does not support choosing a model", adapter.Name())
	}
	return selector.SelectsModel()
}
