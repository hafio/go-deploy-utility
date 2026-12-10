package kube

import (
	"context"
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
	"github.com/hafio/go-deploy-utility/runner"
)

// Get reads objects: `get <what...> [--all-namespaces | -n <ns>] [--ignore-not-found]
// [-o <output>]`, on the argv of the Get builder. The bytes are returned as they are,
// and an empty answer is never an error: with IgnoreNotFound it means absent, and a
// list may be empty. A named object that is absent, without IgnoreNotFound, is
// runner.ErrNotFound.
//
// Refused before anything runs, with the value never shown: no word in what; a word that
// fails charset.CheckValue or starts with '-'; an Output that is not empty, name, json,
// wide, or jsonpath= and a template with no control character; a set Selector (the pods
// of a workload come from Pods); IgnoreNotFound with no object name (there is one when
// what holds two or more words, or a word holds a '/'); and a read of a Secret unless
// Output is name, spelled secret or secrets in any case, with or without a group or a
// version, alone, in a comma list or before a '/'.
func (c *Client) Get(ctx context.Context, o GetOptions, what ...string) ([]byte, runner.Result, error) {
	op := c.op("get")
	if err := checkGet(op, o, what); err != nil {
		return nil, notRun(), err
	}
	return c.core.Answer(ctx, op, command(getArgs(o, what...), nil, notFoundRule()))
}

// checkGet is the refusals of Get, as nil or a *runner.Error.
func checkGet(op string, o GetOptions, what []string) error {
	if len(what) == 0 {
		return notStarted(op, errors.New("nothing to get; give a kind, or a kind and names"))
	}
	for _, w := range what {
		if charset.CheckValue("word", w) != nil || strings.HasPrefix(w, "-") {
			return notStarted(op, errors.New("a word to get must be one word, with no control, whitespace or "+
				"shell character and not starting with '-' (the value is not shown)"))
		}
	}
	if !validOutput(o.Output) {
		return notStarted(op, errors.New("Output must be empty, name, json, wide, or jsonpath= and a template "+
			"with no control character (the value is not shown)"))
	}
	if o.Selector != "" {
		return notStarted(op, errors.New("a selector is not accepted: Get finds objects by name; the pods of a "+
			"workload come from Pods"))
	}
	if o.IgnoreNotFound && !namesAnObject(what) {
		return notStarted(op, errors.New("IgnoreNotFound needs an object name: kubectl prints nothing for an "+
			"empty list, so give a name, or leave it off"))
	}
	if readsSecret(what) && o.Output != "name" {
		return notStarted(op, errors.New("a Secret is read only with Output name, which lists names and no "+
			"data; read its keys or a value through the Secret methods"))
	}
	return nil
}

// validOutput reports whether out is a value Get accepts for -o.
func validOutput(out string) bool {
	switch out {
	case "", "name", "json", "wide":
		return true
	}
	tmpl, ok := strings.CutPrefix(out, "jsonpath=")
	return ok && !strings.ContainsFunc(tmpl, charset.IsControl)
}

// namesAnObject reports whether what holds an object name: two or more words, or a word
// with a '/' (kind/name).
func namesAnObject(what []string) bool {
	if len(what) >= 2 {
		return true
	}
	return strings.Contains(what[0], "/")
}

// readsSecret reports whether any word of what names the Secret kind: each word is split
// at commas, each piece is cut at its first '/', lower-cased and cut at its first '.', and
// what is left is secret or secrets.
func readsSecret(what []string) bool {
	for _, w := range what {
		for _, piece := range strings.Split(w, ",") {
			kind, _, _ := strings.Cut(piece, "/")
			kind, _, _ = strings.Cut(strings.ToLower(kind), ".")
			if kind == "secret" || kind == "secrets" {
				return true
			}
		}
	}
	return false
}
