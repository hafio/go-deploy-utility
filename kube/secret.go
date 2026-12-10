package kube

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
	"github.com/hafio/go-deploy-utility/runner"
)

// secretKeysTemplate prints the key names of a Secret's data, one a line, and no value.
const secretKeysTemplate = `{{range $k, $v := .data}}{{$k}}{{"\n"}}{{end}}`

// maxKeyLen is the longest key name a Secret may hold.
const maxKeyLen = 253

// validKey reports whether key is a Kubernetes Secret key: one or more of - . _ A-Z a-z
// 0-9, at most 253 long.
func validKey(key string) bool {
	if key == "" || len(key) > maxKeyLen {
		return false
	}
	for i := 0; i < len(key); i++ {
		b := key[i]
		switch {
		case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b >= '0' && b <= '9', b == '-', b == '.', b == '_':
		default:
			return false
		}
	}
	return true
}

// checkKey holds a Secret key name to validKey, as a refusal that never shows it.
func checkKey(op, key string) error {
	if !validKey(key) {
		return notStarted(op, errors.New("the key must be a Secret key name: 1 to 253 of letters, digits, '-', "+
			"'.' and '_' (the value is not shown)"))
	}
	return nil
}

// SecretKeys lists the key names of the data of the Secret name in ns, in the order
// kubectl prints them: `get secret <name> -n <ns> -o go-template=<t>`. The template
// prints key names and no value, so no value leaves kubectl; the template is a constant,
// so the one path where kubectl prints the object it read (a template that fails to
// execute) takes no input.
//
// ns is a DNS label and name a DNS subdomain, both required, and refused before anything
// runs with the value never shown. Each non-blank line of the answer must be a key name;
// any other line is runner.ErrUnanswered and is not shown. A Secret with no data is an
// empty list and a nil error. kubectl's NotFound line is runner.ErrNotFound and a refused
// read is runner.ErrRefused.
func (c *Client) SecretKeys(ctx context.Context, ns, name string) ([]string, runner.Result, error) {
	op := c.op("get secret")
	if err := checkNamespace(op, ns); err != nil {
		return nil, notRun(), err
	}
	if err := checkObjectName(op, name); err != nil {
		return nil, notRun(), err
	}
	args := getArgs(GetOptions{Namespace: ns, Output: "go-template=" + secretKeysTemplate}, "secret", name)
	out, res, err := c.core.Answer(ctx, op, command(args, nil, notFoundRule()))
	if err != nil {
		return nil, res, err
	}
	var keys []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		if !validKey(line) {
			return nil, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
				Err: errors.New("a line of the answer is not a key name (the line is not shown)")}
		}
		keys = append(keys, line)
	}
	return keys, res, nil
}

// MissingKeys returns the keys of want that are not in have, in want's order and each
// once; it is nil when none is missing.
func MissingKeys(have, want []string) []string {
	var missing []string
	for _, w := range want {
		if !slices.Contains(have, w) && !slices.Contains(missing, w) {
			missing = append(missing, w)
		}
	}
	return missing
}

// CheckSecretKeys reads the key names of the Secret name in ns with SecretKeys and says
// whether each of want is among them. want is not empty and each is a key name, refused
// before anything runs with the value never shown. The error and Result of SecretKeys are
// returned as they are, so a missing Secret is runner.ErrNotFound and a refused read
// runner.ErrRefused. A missing key is runner.ErrNotFound too, naming the Secret, the
// namespace and the missing key names and nothing else; the Result is the command's.
func (c *Client) CheckSecretKeys(ctx context.Context, ns, name string, want ...string) (runner.Result, error) {
	op := c.op("get secret")
	if len(want) == 0 {
		return refused(op, errors.New("no key to check; give at least one"))
	}
	for _, k := range want {
		if err := checkKey(op, k); err != nil {
			return notRun(), err
		}
	}
	have, res, err := c.SecretKeys(ctx, ns, name)
	if err != nil {
		return res, err
	}
	if missing := MissingKeys(have, want); len(missing) > 0 {
		return res, &runner.Error{Op: op, Kind: runner.ErrNotFound,
			Err: fmt.Errorf("the Secret %q in namespace %q has no key %s", name, ns, strings.Join(missing, ", "))}
	}
	return res, nil
}

// SecretValue reads one value of the Secret name in ns: `get secret <name> -n <ns>
// --ignore-not-found -o jsonpath={.data.<key>}`, every '.' of key written `\.`, and the
// base64 answer decoded here. The decoded bytes come back exactly as they are, in a new
// slice, and the caller clears the bytes it is handed. The value reaches no writer,
// Result or error.
//
// ns, name and key are checked as in SecretKeys and key must be a Secret key name; each
// is refused before anything runs with the value never shown. An empty answer is
// runner.ErrNotFound: no such Secret, no such key, or the key is empty, for each of
// which kubectl prints nothing. An answer that is not base64 is runner.ErrUnanswered,
// and the answer is not shown. A refused read is the plain failure and not
// runner.ErrRefused, because the Secret class keeps no stderr for a rule to read;
// kubectl's reason still reaches the client's stderr writer.
func (c *Client) SecretValue(ctx context.Context, ns, name, key string) ([]byte, runner.Result, error) {
	op := c.op("get secret")
	if err := checkNamespace(op, ns); err != nil {
		return nil, notRun(), err
	}
	if err := checkObjectName(op, name); err != nil {
		return nil, notRun(), err
	}
	if err := checkKey(op, key); err != nil {
		return nil, notRun(), err
	}
	path := "jsonpath={.data." + strings.ReplaceAll(key, ".", `\.`) + "}"
	args := getArgs(GetOptions{Namespace: ns, IgnoreNotFound: true, Output: path}, "secret", name)
	out, res, err := c.core.Secret(ctx, op, clientcore.Cmd{Args: args})
	defer clear(out)
	if err != nil {
		return nil, res, err
	}
	enc := bytes.Trim(out, " \t\r\n\v\f")
	if len(enc) == 0 {
		return nil, res, &runner.Error{Op: op, Kind: runner.ErrNotFound,
			Err: errors.New("no such Secret, no such key, or the key is empty: kubectl prints nothing for each")}
	}
	val := make([]byte, base64.StdEncoding.DecodedLen(len(enc)))
	n, derr := base64.StdEncoding.Decode(val, enc)
	if derr != nil {
		clear(val)
		return nil, res, &runner.Error{Op: op, Kind: runner.ErrUnanswered,
			Err: errors.New("the answer is not base64 (the answer is not shown)")}
	}
	return val[:n], res, nil
}
