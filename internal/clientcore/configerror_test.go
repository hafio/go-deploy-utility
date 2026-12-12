package clientcore_test

import (
	"errors"
	"testing"

	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// TestConfigErrorText: the text is Config, the field and the rule, and errors.As reaches
// the two parts through a wrap.
func TestConfigErrorText(t *testing.T) {
	var err error = &clientcore.ConfigError{Field: "CLI", Rule: "must be empty or docker"}
	if got, want := err.Error(), "Config.CLI must be empty or docker"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
	var ce *clientcore.ConfigError
	if !errors.As(err, &ce) || ce.Field != "CLI" || ce.Rule != "must be empty or docker" {
		t.Errorf("errors.As = %v, %+v; want the parts", errors.As(err, &ce), ce)
	}
}
