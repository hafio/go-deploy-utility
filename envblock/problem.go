package envblock

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/internal/clientcore"
)

// Problem is one refused key. Key is a path of Tree, with a list index written ports[1]
// (counted from 0), and Err is the error of the check that refused it, whose text starts with
// Key: `key: rule`, or `key "value": rule` where the check shows the value. Err is always set.
type Problem struct {
	Key string
	Err error
}

// Error returns the text of Err.
func (p Problem) Error() string { return p.Err.Error() }

// Unwrap returns Err, so errors.As finds a *workload.FieldError behind a problem.
func (p Problem) Unwrap() error { return p.Err }

// probs collects the problems of one set, in the order they are found.
type probs struct{ list []Problem }

// index writes a list path such as docker.network.ports[1].
func index(key string, i int) string { return key + "[" + strconv.Itoa(i) + "]" }

// add records f under key, renamed to the key. A nil f records nothing.
func (p *probs) add(key string, f *workload.FieldError) {
	if f != nil {
		p.list = append(p.list, Problem{Key: key, Err: f.At(key)})
	}
}

// rule records a rule of this package, which shows no value.
func (p *probs) rule(key, format string, args ...any) {
	p.list = append(p.list, Problem{Key: key,
		Err: &workload.FieldError{Field: key, Rule: fmt.Sprintf(format, args...)}})
}

// value records a rule of this package that shows a number.
func (p *probs) value(key, value, rule string) {
	p.list = append(p.list, Problem{Key: key, Err: &workload.FieldError{Field: key, Rule: rule, Value: value}})
}

// err records the error of a check outside workload, which names the key itself. A nil error
// records nothing.
func (p *probs) err(key string, err error) {
	if err != nil {
		p.list = append(p.list, Problem{Key: key, Err: err})
	}
}

// when runs check on v when v is set.
func (p *probs) when(key, v string, check func(string) *workload.FieldError) {
	if v != "" {
		p.add(key, check(v))
	}
}

// required records an empty value and reports whether the value is set.
func (p *probs) required(key, v string) bool {
	if v == "" {
		p.rule(key, "is empty: state it; a tool that has a default fills it in before this check")
	}
	return v != ""
}

// config records the refusal of a client's Config.Check under the key keyOf gives for the
// field it names, with the rule only. The refusal is a *clientcore.ConfigError; the text of
// any other error stands in for the rule.
func (p *probs) config(keyOf func(field string) string, err error) {
	ce := &clientcore.ConfigError{Rule: err.Error()}
	_ = errors.As(err, &ce)
	key := keyOf(ce.Field)
	p.rule(key, "%s", ce.Rule)
}

// firstUnder returns the first problem whose key starts with prefix, as an error, or nil.
func firstUnder(ps []Problem, prefix string) error {
	for _, p := range ps {
		if strings.HasPrefix(p.Key, prefix) {
			return p
		}
	}
	return nil
}
