// Package compose renders the docker compose file that solmq-conn-util and
// solace-util write the same way, and the file `down` needs.
//
// File.Render is the renderer: one description in, one docker-compose.yml out, in
// one field order. A block here ends in a newline and is written as it is; a scalar
// has none. Both tools put the service at indent 4, so the blocks carry that
// indent. The package's own helpers (the scalar escaping and quoting and the secret
// lines) are private; the renderer is the one way to write a file.
//
// Quoting follows one policy in both tools: a scalar derived from operator input
// or from a name goes through the quote helper, while the image reference, numbers and the
// tool's own constants are written bare.
package compose

import (
	"strconv"
	"strings"
)

// escape doubles every '$'. Docker Compose interpolates the whole document,
// inline config content included, and turns "$$" back into one "$", so an
// escaped value reaches the container exactly as it was written. Unescaped, a
// shell script's variables are blanked, compose refuses a "$(" outright, and a
// "${...}" placeholder meant for the application is filled from the environment
// compose itself runs with, where the secret values are.
//
// A value that is meant to be interpolated, such as a digest label written as
// "${VAR}", must not go through Escape.
func escape(s string) string { return strings.ReplaceAll(s, "$", "$$") }

// quote renders s as a double-quoted YAML scalar with every '$' doubled. It is
// strconv.Quote, which is what fmt's %q produces, so the bytes match what
// solace-util's renderer has always written.
//
// The quotes matter for YAML 1.1 as much as for the charset: bare, a name such as
// yes, off, 0123 or 1.5 is read as a boolean or a number, and a service key or
// container_name stops being the string the operator wrote.
//
// For valid UTF-8 every escape strconv.Quote writes is a YAML escape with the same
// meaning: the single-letter ones, \xNN for a control character, and \u or \U for
// any other rune that does not print. Invalid UTF-8 is the exception. A raw byte
// comes out as \xNN, which YAML reads as the code point U+00NN, a different value.
// A tool checks every value it routes here against the charset package's rules when the
// config is loaded.
func quote(s string) string { return strconv.Quote(escape(s)) }

// flowList renders items as a one-line YAML flow sequence, each item through
// Quote, the way a healthcheck test: or an entrypoint: is written. No items give
// an empty sequence.
func flowList(items []string) string {
	q := make([]string, len(items))
	for i, it := range items {
		q[i] = quote(it)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// secret is one secret the service mounts. Its value never appears in the file:
// compose reads it from the environment it runs with (the environment provider,
// which needs Docker Compose 2.23.1 or later).
type secret struct {
	// Name is the compose secret's name. It is written through Quote.
	Name string

	// Target is the absolute path the secret is mounted at. A bare name would
	// mount it under the engine's own /run/secrets instead, where nothing
	// looks. artifacttest.CheckSecretTargets holds a rendered file to this.
	Target string

	// EnvVar is the environment variable compose reads the value from. It is
	// written bare, so it must be a plain variable name.
	EnvVar string
}

// serviceSecrets renders the service's secrets: block in the long syntax, one
// source and target per secret, in the order given. It is empty when there are no
// secrets, so no key is left holding a null.
func serviceSecrets(secrets []secret) string {
	if len(secrets) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("    secrets:\n")
	for _, s := range secrets {
		b.WriteString("      - source: " + quote(s.Name) + "\n")
		b.WriteString("        target: " + s.Target + "\n")
	}
	return b.String()
}

// topSecrets renders the top-level secrets: map, each entry read through the
// environment provider from its EnvVar. It is empty when there are no secrets.
func topSecrets(secrets []secret) string {
	if len(secrets) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("secrets:\n")
	for _, s := range secrets {
		b.WriteString("  " + quote(s.Name) + ":\n")
		b.WriteString("    environment: " + s.EnvVar + "\n")
	}
	return b.String()
}
