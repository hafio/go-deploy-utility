package quadlet

import (
	"reflect"
	"testing"
)

// TestSecretNames: the names of the [Container] section's Secret= lines, in unit order and once
// each, '%%' read back; comments, other sections, other keys and an empty name are skipped, and
// a unit with none gives nil.
func TestSecretNames(t *testing.T) {
	unit := "# Secret=commented,type=mount\n" +
		"[Unit]\nDescription=x\nSecret=not-container\n" +
		"[Container]\nImage=solace\n" +
		secret("app-cred", "/run/app/cred") + "\n" +
		"  Secret=app-tls ,type=mount,target=/run/app/tls  \n" +
		secret("app-100%", "/run/app/pct") + "\n" +
		"Secret=app-cred,type=mount,target=/other\n" +
		"Secret=,type=mount,target=/empty\n" +
		"SecretX=app-other\n" +
		"[Service]\nSecret=after-container\n"
	want := []string{"app-cred", "app-tls", "app-100%"}
	if got := SecretNames([]byte(unit)); !reflect.DeepEqual(got, want) {
		t.Errorf("SecretNames = %q, want %q", got, want)
	}
	if got := SecretNames([]byte("[Container]\nImage=x\n")); got != nil {
		t.Errorf("no Secret= lines = %q, want nil", got)
	}
	if got := SecretNames(nil); got != nil {
		t.Errorf("nil unit = %q, want nil", got)
	}
}

// TestStaleSecrets: the previous unit's secrets the next one does not mount, in the previous
// unit's order; nothing for a first deploy, for the same unit, or when the next one only adds.
func TestStaleSecrets(t *testing.T) {
	unit := func(names ...string) []byte {
		s := "[Container]\nImage=x\n"
		for _, n := range names {
			s += secret(n, "/run/app/"+n) + "\n"
		}
		return []byte(s)
	}
	for _, tc := range []struct {
		name           string
		previous, next []byte
		want           []string
	}{
		{"dropped two", unit("a", "b", "c", "d"), unit("c", "a"), []string{"b", "d"}},
		{"first deploy", nil, unit("a"), nil},
		{"same unit", unit("a", "b"), unit("a", "b"), nil},
		{"only added", unit("a"), unit("a", "b"), nil},
		{"next has none", unit("a", "b"), unit(), []string{"a", "b"}},
	} {
		if got := StaleSecrets(tc.previous, tc.next); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: StaleSecrets = %q, want %q", tc.name, got, tc.want)
		}
	}
}
