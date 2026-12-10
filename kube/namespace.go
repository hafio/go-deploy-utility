package kube

import "strings"

// MissingNamespace is the error for a namespace known to be absent that this identity may
// not create (err is the refused create probe, wrapped), as the package function words
// it, with the Client's own program and flags in the `create namespace` line: the
// --kubeconfig= and --context= tokens its commands carry, so the admin who runs it asks
// the same cluster.
func (c *Client) MissingNamespace(ns string, err error) error {
	words := []string{c.program}
	if c.contextFile != "" {
		words = append(words, "--kubeconfig="+c.contextFile)
	}
	if c.context != "" {
		words = append(words, "--context="+c.context)
	}
	return missingNamespace(strings.Join(words, " "), ns, err)
}
