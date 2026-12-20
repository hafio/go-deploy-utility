package nsgate

import "strings"

// listing wraps items in a List.
func listing(items ...string) string {
	return `{"apiVersion": "v1", "kind": "List", "items": [` + strings.Join(items, ", ") + `]}`
}
