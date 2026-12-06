package runner_test

import (
	"testing"

	"github.com/hafio/go-deploy-utility/runner"
)

// TestResultStringMasksEnv: the environment shows as keys with every value replaced,
// a key that needs quoting is quoted, and a Result with no keys prints no env part.
func TestResultStringMasksEnv(t *testing.T) {
	tests := []struct {
		name string
		r    runner.Result
		want string
	}{
		{"none", runner.Result{Argv: []string{"docker", "compose", "up"}, Stdin: -1}, "docker compose up"},
		{"one key", runner.Result{Argv: []string{"docker", "up"}, Stdin: -1, EnvKeys: []string{"ADMIN_PASSWORD"}},
			"docker up  <<< (env: ADMIN_PASSWORD=***)"},
		{"two keys", runner.Result{Argv: []string{"docker", "up"}, Stdin: -1, EnvKeys: []string{"A", "B"}},
			"docker up  <<< (env: A=*** B=***)"},
		{"a key that needs quoting", runner.Result{Argv: []string{"docker", "up"}, Stdin: -1, EnvKeys: []string{"a b"}},
			"docker up  <<< (env: 'a b'=***)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestResultStringStdinIsACount: stdin shows as its size, an empty body as 0 bytes, and -1
// (none) shows nothing; a Result with no argv prints only what it has.
func TestResultStringStdinIsACount(t *testing.T) {
	argv := []string{"kubectl", "apply", "-f", "-"}
	tests := []struct {
		name string
		r    runner.Result
		want string
	}{
		{"412 bytes", runner.Result{Argv: argv, Stdin: 412}, "kubectl apply -f -  <<< (412 bytes on stdin)"},
		{"empty body", runner.Result{Argv: argv, Stdin: 0}, "kubectl apply -f -  <<< (0 bytes on stdin)"},
		{"none", runner.Result{Argv: argv, Stdin: -1}, "kubectl apply -f -"},
		{"no argv", runner.Result{Stdin: -1}, ""},
		{"stdin and env together", runner.Result{Argv: argv, Stdin: 5, EnvKeys: []string{"K"}},
			"kubectl apply -f -  <<< (5 bytes on stdin)  <<< (env: K=***)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.r.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
