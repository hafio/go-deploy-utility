package clientcore

// ConfigError is a client's refusal of one field of its Config. Field is the field's
// name without the `Config.` prefix and Rule is what the field must be, never the value;
// the text is `Config.<Field> <Rule>`. A client's Config.Check returns it, so a caller
// that holds a Config without a client can read the two parts apart.
type ConfigError struct {
	Field, Rule string
}

// Error reads `Config.<Field> <Rule>`.
func (e *ConfigError) Error() string { return "Config." + e.Field + " " + e.Rule }
