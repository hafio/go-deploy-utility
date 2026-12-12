package workload

import (
	"strings"
	"testing"
)

// TestParseImage: every accepted form splits as E3 says and writes back as it came.
func TestParseImage(t *testing.T) {
	digest := "sha256:" + strings.Repeat("ab12", 16)
	tests := []struct {
		in   string
		want Image
	}{
		{"ubuntu:22.04", Image{"", "ubuntu", "22.04", ""}},
		{"solace/pubsubplus-standard:10.26.0", Image{"", "solace/pubsubplus-standard", "10.26.0", ""}},
		{"registry.example.com/solace-pubsub-standard:latest", Image{"registry.example.com", "solace-pubsub-standard", "latest", ""}},
		{"ghcr.io/solace/pubsubplus-standard:10.26.0", Image{"ghcr.io", "solace/pubsubplus-standard", "10.26.0", ""}},
		{"localhost:5000/team/app:1", Image{"localhost:5000", "team/app", "1", ""}},
		{"reg.example.com:443/app:v1", Image{"reg.example.com:443", "app", "v1", ""}},
		{"ghcr.io/solace/app@" + digest, Image{"ghcr.io", "solace/app", "", digest}},
		{"x/y--z:1", Image{"", "x/y--z", "1", ""}},
		{"x/y__z:1", Image{"", "x/y__z", "1", ""}},
		{"ghcr.io/solace/app:1@" + digest, Image{"ghcr.io", "solace/app", "1", digest}},
		{"my_org/a.b-c/d:_x", Image{"", "my_org/a.b-c/d", "_x", ""}},
		{"a:" + strings.Repeat("a", 128), Image{"", "a", strings.Repeat("a", 128), ""}},
	}
	for _, tc := range tests {
		got, f := ParseImage(tc.in)
		if f != nil {
			t.Errorf("ParseImage(%q) refused: %v", tc.in, f)
			continue
		}
		if got != tc.want {
			t.Errorf("ParseImage(%q) = %+v, want %+v", tc.in, got, tc.want)
		}
		if got.String() != tc.in {
			t.Errorf("Image.String() = %q, want %q", got.String(), tc.in)
		}
	}
}

// TestParseImageRefuses: no tag or digest, a host in the repository, bad grammar
// in each part, and S8: no error repeats the reference.
func TestParseImageRefuses(t *testing.T) {
	reject := []string{
		"", "ubuntu", "ghcr.io/solace/app", "ubuntu:", "ghcr.io/solace/app@", "Ubuntu:1", "ghcr.io/Solace/app:1",
		marker + ".example.com:1", marker + "/App:1", "ghcr.io/" + marker + " x:1", marker + " x:1",
		"a//b:1", "ghcr.io/:1", "a/b:1:2", "ubuntu:-" + marker, "ubuntu:.x", "ubuntu:" + strings.Repeat("a", 129),
		"ubuntu@sha256:abc", "ubuntu@md5:" + strings.Repeat("a", 32), "ubuntu@sha256:" + strings.Repeat("A", 64),
		"ghcr.io:0/x:1", "ghcr.io:70000/x:1", "ghcr.io:/x:1", "-a.io/x:1", "a..b/x:1", "a.b-/x:1",
		":5000/x:1", strings.Repeat("a.", 127) + "io/x:1", "reg_x.io/x:1",
		"x/y_:1", "x/-y:1", "x/y..z:1", "x/y___z:1", "x/y-_z:1", "ghcr.io/solace/" + marker + "!:1",
	}
	for _, in := range reject {
		_, f := ParseImage(in)
		expectRefusal(t, "ParseImage", in, f, true)
	}
}

// TestImageCheck: the grammar ParseImage applies, for an Image built by hand. A part
// that holds the marker is refused and never shown.
func TestImageCheck(t *testing.T) {
	digest := "sha256:" + strings.Repeat("ab12", 16)
	for _, img := range []Image{
		{"", "ubuntu", "22.04", ""},
		{"ghcr.io", "solace/pubsubplus-standard", "10.26.0", ""},
		{"localhost:5000", "team/app", "1", ""},
		{"ghcr.io", "solace/app", "", digest},
		{"ghcr.io", "solace/app", "1", digest},
		{"", "a", strings.Repeat("a", 128), ""},
		{"", "my_org/a.b-c/d", "_x", ""},
	} {
		if f := img.Check(); f != nil {
			t.Errorf("Image{%+v}.Check() refused: %v", img, f)
		}
	}
	for _, img := range []Image{
		{},
		{"", "ubuntu", "", ""},
		{"", "", "1", ""},
		{"ghcr.io", "solace/app", "", ""},
		{marker + " x", "app", "1", ""},
		{"ghcr.io:0", "app", "1", ""},
		{"ghcr.io", "team/" + marker + " x", "1", ""},
		{"ghcr.io", "Team/App", "1", ""},
		{"ghcr.io.example", "x.y/app", "1", ""},
		{"", "app", "-" + marker, ""},
		{"", "app", strings.Repeat("a", 129), ""},
		{"", "app", "", "sha256:" + marker},
		{"", "app", "", "md5:" + strings.Repeat("a", 32)},
		{"", "app", "1", strings.Repeat("A", 64)},
	} {
		f := img.Check()
		expectRefusal(t, "Image.Check", img.String(), f, true)
		if f != nil && f.Field != "image" {
			t.Errorf("Image{%+v}.Check() Field = %q, want image", img, f.Field)
		}
	}
}

// TestImageCheckPart: the part named for each refusal, the empty part for a good image,
// and the same verdict and text as Check (and the unexported check at another field).
func TestImageCheckPart(t *testing.T) {
	digest := "sha256:" + strings.Repeat("ab12", 16)
	for _, tc := range []struct {
		name string
		img  Image
		part string
	}{
		{"good tag", Image{"ghcr.io", "solace/app", "1", ""}, ""},
		{"good digest", Image{"", "app", "", digest}, ""},
		{"bad registry", Image{marker + " x", "app", "1", ""}, "registry"},
		{"bad registry port", Image{"ghcr.io:0", "app", "1", ""}, "registry"},
		{"empty repository", Image{"", "", "1", ""}, "repository"},
		{"bad repository", Image{"ghcr.io", "Team/App", "1", ""}, "repository"},
		{"neither tag nor digest", Image{"", "app", "", ""}, "tag"},
		{"bad tag", Image{"", "app", "-" + marker, ""}, "tag"},
		{"bad digest", Image{"", "app", "", "sha256:" + marker}, "digest"},
		{"bad digest with a tag", Image{"", "app", "1", strings.Repeat("A", 64)}, "digest"},
	} {
		part, f := tc.img.CheckPart()
		if part != tc.part || (f == nil) != (tc.part == "") {
			t.Errorf("%s: CheckPart() = %q, %v; want part %q", tc.name, part, f, tc.part)
			continue
		}
		want := tc.img.Check()
		if f != nil && (want == nil || *f != *want) {
			t.Errorf("%s: CheckPart() = %v, Check() = %v; want the same", tc.name, f, want)
		}
		if f != nil && strings.Contains(f.Error(), marker) {
			t.Errorf("%s: the error shows the value: %v", tc.name, f)
		}
		if g := tc.img.check("tag"); (g == nil) != (f == nil) || g != nil && g.Field != "tag" {
			t.Errorf("%s: check(\"tag\") = %v, want the same verdict at field tag", tc.name, g)
		}
	}
}
