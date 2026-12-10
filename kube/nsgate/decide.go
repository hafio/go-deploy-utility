package nsgate

import "github.com/hafio/go-deploy-utility/confirm"

// Facts are what Decide reads: whether the operator can answer at a terminal, and the two
// flags, --no-prompt (confirm.NoPromptName) and --delete-namespace (DeleteNamespaceName).
type Facts struct {
	Terminal, NoPrompt, DeleteNamespace bool
}

// Action is what the gate does next.
type Action int

const (
	// Keep ends the gate: the namespace is kept, with the reason Decide gave as a
	// warning, and nothing is read or probed. It is the zero value.
	Keep Action = iota

	// Delete goes on to the delete without asking anyone: both flags said so.
	Delete

	// Ask goes on to the questions: a yes, then the typed namespace name.
	Ask
)

// Decide is the first step of the gate, a pure table over Facts, so a Keep spares the
// reads and the probe:
//
//	--no-prompt  --delete-namespace  terminal  action
//	yes          yes                 either    Delete, without asking
//	yes          no                  either    Keep
//	no           either              yes       Ask
//	no           either              no        Keep
//
// --no-prompt alone never deletes a namespace, and without a terminal there is nobody to
// ask, so a Keep says which flags delete it. The reason is one sentence, empty for Delete
// and Ask, that names both flags. An Ask is for the tool to word: a yes, then the typed
// namespace name (confirm.Prompter.Ask and AskName).
func Decide(f Facts) (Action, string) {
	noPrompt, del := "--"+confirm.NoPromptName, "--"+DeleteNamespaceName
	switch {
	case f.NoPrompt && f.DeleteNamespace:
		return Delete, ""
	case f.NoPrompt:
		return Keep, noPrompt + " alone never deletes a namespace; pass " + noPrompt + " " + del +
			" to delete it"
	case f.Terminal:
		return Ask, ""
	}
	return Keep, "there is no terminal to ask at; pass " + noPrompt + " " + del + " to delete it"
}
