package kube

import "strings"

// Object names one object by kind and name.
type Object struct {
	Kind, Name string
}

// String is the object as a message names it: the kind in lower case, a slash and the
// name, such as "secret/db".
func (o Object) String() string { return strings.ToLower(o.Kind) + "/" + o.Name }
