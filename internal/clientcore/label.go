package clientcore

import (
	"errors"
	"strings"

	"github.com/hafio/go-deploy-utility/charset"
)

// CheckLabel holds a label a find matches on to `key` or `key=value`: the key is letters,
// digits, '_', '.', '-' and '/', starting with a letter or digit, and a value, when
// given, is one non-empty word that passes charset.CheckValue. The error says which rule
// failed and never shows the label.
func CheckLabel(label string) error {
	key, val, hasVal := strings.Cut(label, "=")
	ok := key != ""
	for i := 0; i < len(key); i++ {
		ch := key[i]
		alnum := ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9'
		if !alnum && (i == 0 || ch != '_' && ch != '.' && ch != '-' && ch != '/') {
			ok = false
		}
	}
	if !ok {
		return errors.New("the label key must be letters, digits, '_', '.', '-' and '/', starting with a " +
			"letter or digit (the value is not shown)")
	}
	if hasVal && charset.CheckValue("label value", val) != nil {
		return errors.New("the label value must be one word, with no control, whitespace or shell " +
			"character (the value is not shown)")
	}
	return nil
}

// ImageName is the name of an image reference with its registry, path, tag and digest
// removed: the last path element before any '@' digest and any ':' tag. A registry port
// is not a tag: "localhost:5000/x" is "x".
func ImageName(ref string) string {
	ref, _, _ = strings.Cut(ref, "@")
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		ref = ref[i+1:]
	}
	ref, _, _ = strings.Cut(ref, ":")
	return ref
}
