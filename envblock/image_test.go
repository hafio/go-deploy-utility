package envblock

import (
	"errors"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// digest is a valid sha256 digest.
var digest = "sha256:" + strings.Repeat("ab", 32)

// TestImageCheckPartsAndPairs: each refused part is reported on the key the plan names (the
// repository on name, a tag or a digest on tag), a credential pair on the key its text starts
// with, and a good image has no problem. No message shows the part or the credential.
func TestImageCheckPartsAndPairs(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*Image)
		key    string
		text   string
		hidden string
	}{
		{"registry", func(i *Image) { i.Registry = "bad host" }, "image.registry", "the registry must be a host name", "bad host"},
		{"repository", func(i *Image) { i.Name = "Bad/Name" }, "image.name", "the repository must be a lower-case path", "Bad/Name"},
		{"no tag", func(i *Image) { i.Tag = "" }, "image.tag", "needs a tag or a sha256 digest", ""},
		{"tag", func(i *Image) { i.Tag = "-x-secret" }, "image.tag", "the tag must be 1 to 128", "-x-secret"},
		{"digest", func(i *Image) { i.Tag = "sha256:abc" }, "image.tag", "the digest must be sha256:", "abc"},
		{"user and userEnv", func(i *Image) { i.User, i.UserEnv = "s3cretuser", "SOME_VAR" }, "image.user",
			"image.user and image.userEnv are both set", "s3cretuser"},
		{"pass and passEnv", func(i *Image) { i.Pass, i.PassEnv = "s3cretpass", "SOME_VAR" }, "image.pass",
			"image.pass and image.passEnv are both set", "s3cretpass"},
		{"userEnv reference", func(i *Image) { i.UserEnv = "$TOPSECRET" }, "image.userEnv",
			"holds a variable reference", "TOPSECRET"},
		{"passEnv name", func(i *Image) { i.PassEnv = "1 TOPSECRET" }, "image.passEnv",
			"is not a valid environment variable name", "TOPSECRET"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := goodImage()
			tc.mutate(&i)
			wantOne(t, i.Check("image"), tc.key, tc.text, tc.hidden)
		})
	}
	for _, tc := range []struct {
		name  string
		image Image
	}{
		{"good", goodImage()},
		{"digest", Image{ImageRef: ImageRef{Name: "team/app", Tag: digest}}},
		{"docker hub", Image{ImageRef: ImageRef{Name: "library/nginx", Tag: "latest"}}},
		{"env credentials", Image{ImageRef: goodImage().ImageRef, UserEnv: "REG_USER", PassEnv: "REG_PASS"}},
		{"literal credentials", Image{ImageRef: goodImage().ImageRef, User: "u", Pass: "p"}},
	} {
		if ps := tc.image.Check("image"); len(ps) != 0 {
			t.Errorf("%s: %v", tc.name, ps)
		}
	}
}

// TestImageCheckAtAnotherKey: the keys follow the node the caller names, and a problem comes
// out in the order of the tree: the parts, then the user pair, then the password pair.
func TestImageCheckAtAnotherKey(t *testing.T) {
	i := Image{ImageRef: ImageRef{Registry: "bad host", Name: "Bad", Tag: "t"}, User: "a", UserEnv: "B", PassEnv: "$X"}
	ps := i.Check("sidecar.image")
	// The first refused part ends the part check, so only the registry is reported.
	if got := strings.Join(keysOf(ps), ","); got != "sidecar.image.registry,sidecar.image.user,sidecar.image.passEnv" {
		t.Errorf("keys = %s", got)
	}
	r := ImageRef{Name: "Bad", Tag: "t"}
	wantOne(t, r.Check("sidecar.image"), "sidecar.image.name", "the repository must be", "")
}

// TestImageRefWorkload: a good reference becomes a workload.Image, a digest in the tag goes to
// Digest, and a bad one returns the first problem.
func TestImageRefWorkload(t *testing.T) {
	r := goodImage().ImageRef
	img, err := r.Workload("image")
	if err != nil || img != (workload.Image{Registry: "ghcr.io", Repository: "team/app", Tag: "1.0.0"}) {
		t.Errorf("Workload = %+v, %v", img, err)
	}
	r.Tag = digest
	img, err = r.Workload("image")
	if err != nil || img.Digest != digest || img.Tag != "" {
		t.Errorf("Workload with a digest = %+v, %v", img, err)
	}
	r.Name = "Bad"
	img, err = r.Workload("image")
	var p Problem
	if img != (workload.Image{}) || !errors.As(err, &p) || p.Key != "image.name" {
		t.Errorf("Workload of a bad name = %+v, %v", img, err)
	}
}

// TestImageRefs: the two pairs carry their keys, the literal and the variable name.
func TestImageRefs(t *testing.T) {
	user, pass := Image{User: "u", UserEnv: "UE", Pass: "p", PassEnv: "PE"}.Refs("a.image")
	if user.Field != "a.image.user" || user.EnvKey != "a.image.userEnv" || user.Literal != "u" || user.Name != "UE" {
		t.Errorf("user = %+v", user)
	}
	if pass.Field != "a.image.pass" || pass.EnvKey != "a.image.passEnv" || pass.Literal != "p" || pass.Name != "PE" {
		t.Errorf("pass = %+v", pass)
	}
}
