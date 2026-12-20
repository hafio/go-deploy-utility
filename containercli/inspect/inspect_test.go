package inspect

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// dockerInspect is a docker answer (solmq-conn-util's dockerInspectJSON, with a
// mount mode, a second network and an environment added): the leading slash on the
// name, and the health block spelled Health.
const dockerInspect = `[
  {
    "Name": "/solmq-connector",
    "Created": "2026-08-18T04:10:00Z",
    "State": {
      "Status": "running", "Running": true, "ExitCode": 0,
      "StartedAt": "2026-08-18T04:12:07Z", "FinishedAt": "0001-01-01T00:00:00Z",
      "Health": {"Status": "healthy", "FailingStreak": 0}
    },
    "RestartCount": 2,
    "Image": "sha256:localimageid",
    "Config": {
      "Image": "solace/solace-pubsub-connector-ibmmq:2.14.1",
      "Labels": {"com.docker.compose.project": "eg"},
      "Env": ["SOLACE_ADMIN_PASSWORD=hunter2-secret"]
    },
    "HostConfig": {"NanoCpus": 1000000000, "Memory": 1073741824},
    "Mounts": [
      {"Type": "bind", "Source": "/srv/solmq/application.yml", "Destination": "/app/external/spring/config/application.yml", "RW": false},
      {"Type": "volume", "Name": "solmq-libs", "Destination": "/app/external/libs", "RW": true}
    ],
    "NetworkSettings": {"Networks": {"eg_default": {}, "backend": {}}}
  }
]`

// podmanInspect is podman's answer (solace-util's podmanInspect): no slash, the older
// Healthcheck spelling, and the secrets podman lists under Config, each with its ID,
// as libpod's InspectContainerConfig defines them.
const podmanInspect = `[{
  "Name": "solbroker",
  "RestartCount": 0,
  "State": {
    "Status": "exited", "Running": false, "ExitCode": 137, "OOMKilled": true,
    "Error": "container killed",
    "StartedAt": "2026-09-08T10:11:12.13Z", "FinishedAt": "2026-09-08T11:00:00Z",
    "Healthcheck": {"Status": "unhealthy", "FailingStreak": 4}
  },
  "Config": {
    "Image": "solace/solace-pubsub-standard:10.10.1.128",
    "Secrets": [
      {"Name": "solace-admin-password", "ID": "2f1c0a9e8d7b6c5a4f3e2d1c0", "UID": 0, "GID": 0, "Mode": 0},
      {"Name": "solace-tls-servercertificate", "ID": "9a8b7c6d5e4f3a2b1c0d9e8f7", "UID": 0, "GID": 0, "Mode": 0}
    ]
  },
  "Mounts": [{"Source": "/opt/solace/data", "Destination": "/var/lib/solace/jail", "RW": true}]
}]`

func TestDecodeDocker(t *testing.T) {
	cs, err := Decode(dockerInspect)
	if err != nil || len(cs) != 1 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	c := cs[0]
	want := Container{
		Name:         "solmq-connector",
		Created:      "2026-08-18T04:10:00Z",
		Image:        "solace/solace-pubsub-connector-ibmmq:2.14.1",
		Labels:       map[string]string{"com.docker.compose.project": "eg"},
		RestartCount: 2,
		NanoCPUs:     1000000000,
		Memory:       1073741824,
		Mounts: []Mount{
			{Type: "bind", Source: "/srv/solmq/application.yml", Destination: "/app/external/spring/config/application.yml"},
			{Type: "volume", Name: "solmq-libs", Destination: "/app/external/libs", RW: true},
		},
		Networks: []string{"backend", "eg_default"},
		State: State{
			Status: "running", Running: true, StartedAt: "2026-08-18T04:12:07Z",
			FinishedAt: "0001-01-01T00:00:00Z", Health: Health{Status: "healthy"},
		},
	}
	if !reflect.DeepEqual(c, want) {
		t.Errorf("Decode =\n%+v\nwant\n%+v", c, want)
	}
}

func TestDecodePodman(t *testing.T) {
	cs, err := Decode(podmanInspect)
	if err != nil || len(cs) != 1 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	c := cs[0]
	if c.Name != "solbroker" || c.Networks != nil || c.Labels != nil {
		t.Errorf("Decode = %+v", c)
	}
	if want := (State{Status: "exited", ExitCode: 137, OOMKilled: true, Error: "container killed",
		StartedAt: "2026-09-08T10:11:12.13Z", FinishedAt: "2026-09-08T11:00:00Z",
		Health: Health{Status: "unhealthy", FailingStreak: 4}}); c.State != want {
		t.Errorf("State = %+v, want %+v", c.State, want)
	}
	if want := []Secret{{Name: "solace-admin-password", ID: "2f1c0a9e8d7b6c5a4f3e2d1c0"}, {Name: "solace-tls-servercertificate", ID: "9a8b7c6d5e4f3a2b1c0d9e8f7"}}; !reflect.DeepEqual(c.SecretRefs, want) {
		t.Errorf("SecretRefs = %v, want %v", c.SecretRefs, want)
	}
}

// TestDecodePodmanTopLevelSecrets: an answer that lists the secrets beside Config
// rather than inside it, the shape the decoder read before, still gives their
// names; one that lists them in both places takes Config's.
func TestDecodePodmanTopLevelSecrets(t *testing.T) {
	topLevel := `[{"Name": "solbroker", "Config": {"Image": "i"}, "Secrets": [{"Name": "a"}, {"Name": "b"}]}]`
	cs, err := Decode(topLevel)
	if err != nil || len(cs) != 1 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	if want := []Secret{{Name: "a"}, {Name: "b"}}; !reflect.DeepEqual(cs[0].SecretRefs, want) {
		t.Errorf("SecretRefs = %v, want %v", cs[0].SecretRefs, want)
	}
	both := `[{"Name": "solbroker", "Config": {"Image": "i", "Secrets": [{"Name": "c"}]}, "Secrets": [{"Name": "a"}]}]`
	if cs, err = Decode(both); err != nil || len(cs) != 1 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	if want := []Secret{{Name: "c"}}; !reflect.DeepEqual(cs[0].SecretRefs, want) {
		t.Errorf("SecretRefs = %v, want Config's %v", cs[0].SecretRefs, want)
	}
}

// TestDecodeHealthSpellings carries solace-util's TestInspectHealthReadsBothSpellings
// and TestInspectDistinguishesNoHealthcheckFromUnknown: the first spelling with a
// status wins, an empty Health block does not hide a populated Healthcheck, and no
// healthcheck is the zero Health.
func TestDecodeHealthSpellings(t *testing.T) {
	for _, c := range []struct {
		name  string
		state string
		want  Health
	}{
		{"Health", `"Health": {"Status": "starting", "FailingStreak": 1}`, Health{"starting", 1}},
		{"Healthcheck", `"Healthcheck": {"Status": "healthy"}`, Health{Status: "healthy"}},
		{"both, Health first", `"Health": {"Status": "healthy"}, "Healthcheck": {"Status": "unhealthy"}`,
			Health{Status: "healthy"}},
		{"empty Health beside Healthcheck", `"Health": {"Status": ""}, "Healthcheck": {"Status": "unhealthy", "FailingStreak": 2}`,
			Health{"unhealthy", 2}},
		{"null Health", `"Health": null`, Health{}},
		{"no healthcheck", `"Status": "running"`, Health{}},
	} {
		cs, err := Decode(fmt.Sprintf(`[{"Name": "x", "State": {%s}}]`, c.state))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if cs[0].State.Health != c.want {
			t.Errorf("%s: Health = %+v, want %+v", c.name, cs[0].State.Health, c.want)
		}
	}
}

// TestDecodeNeverReadsEnv: the environment holds secrets, so it has no field to land
// in, and nothing decoded carries one.
func TestDecodeNeverReadsEnv(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeFor[Container](), reflect.TypeFor[State](), reflect.TypeFor[Mount]()} {
		for i := range typ.NumField() {
			if strings.Contains(strings.ToLower(typ.Field(i).Name), "env") {
				t.Errorf("%s has a field %s; the environment must never be decoded", typ.Name(), typ.Field(i).Name)
			}
		}
	}
	cs, err := Decode(dockerInspect)
	if err != nil {
		t.Fatal(err)
	}
	if s := fmt.Sprintf("%+v", cs); strings.Contains(s, "hunter2") {
		t.Errorf("a secret from Config.Env reached the decoded value: %s", s)
	}
}

// TestDecodeRefuses: no answer, a broken one and a single object are errors, so a
// failed probe never reads as "no containers" (solace-util's
// TestInspectRejectsAnEmptyReply, solmq-conn-util's TestParseInspectFilterAndErrors).
func TestDecodeRefuses(t *testing.T) {
	for _, out := range []string{"", "  \n", "not json", `{"Name": "x"}`, `[{"Name": 3}]`} {
		if _, err := Decode(out); err == nil {
			t.Errorf("Decode(%q) must fail", out)
		}
	}
	for _, out := range []string{"[]", " [] \n", "null"} {
		if cs, err := Decode(out); err != nil || len(cs) != 0 {
			t.Errorf("Decode(%q) = %+v, %v; want no containers", out, cs, err)
		}
	}
}

// TestDecodePartial carries solace-util's TestInspectDecodesPartialOutput: an
// answer without most fields still decodes, with zero values.
func TestDecodePartial(t *testing.T) {
	cs, err := Decode(`[{"Name": "/x"}, {"Name": "y", "State": {"Status": "created"}}]`)
	if err != nil || len(cs) != 2 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	if cs[0].Name != "x" || cs[0].State != (State{}) || cs[1].State.Status != "created" {
		t.Errorf("Decode = %+v", cs)
	}
}

// TestDecodeSecretRefs: the secrets podman created the container with come back with
// their IDs beside the shipped names, in the engine's order; a listing without IDs gives
// empty ones, and docker, which lists none, gives none.
func TestDecodeSecretRefs(t *testing.T) {
	cs, err := Decode(podmanInspect)
	if err != nil || len(cs) != 1 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	want := []Secret{
		{Name: "solace-admin-password", ID: "2f1c0a9e8d7b6c5a4f3e2d1c0"},
		{Name: "solace-tls-servercertificate", ID: "9a8b7c6d5e4f3a2b1c0d9e8f7"},
	}
	if !reflect.DeepEqual(cs[0].SecretRefs, want) {
		t.Errorf("SecretRefs = %+v, want %+v", cs[0].SecretRefs, want)
	}

	topLevel := `[{"Name": "solbroker", "Config": {"Image": "i"}, "Secrets": [{"Name": "a"}, {"Name": "b", "ID": "9"}]}]`
	if cs, err = Decode(topLevel); err != nil || len(cs) != 1 {
		t.Fatalf("Decode = %+v, %v", cs, err)
	}
	if want := []Secret{{Name: "a"}, {Name: "b", ID: "9"}}; !reflect.DeepEqual(cs[0].SecretRefs, want) {
		t.Errorf("SecretRefs = %+v, want %+v", cs[0].SecretRefs, want)
	}

	if cs, err = Decode(dockerInspect); err != nil || len(cs) != 1 || cs[0].SecretRefs != nil {
		t.Errorf("docker: Decode = %+v, %v; want no SecretRefs", cs, err)
	}
}

// TestFind: the container named exactly name, as Decode spelled it, never a prefix or an
// ID, and never for an empty name.
func TestFind(t *testing.T) {
	cs, err := Decode(`[{"Name": "/solace", "Created": "c1"}, {"Name": "solace-edge", "Created": "c2"}, {"Created": "c3"}]`)
	if err != nil {
		t.Fatal(err)
	}
	if c, ok := Find(cs, "solace"); !ok || c.Created != "c1" {
		t.Errorf("Find(solace) = %+v, %v; want the first container", c, ok)
	}
	if c, ok := Find(cs, "solace-edge"); !ok || c.Created != "c2" {
		t.Errorf("Find(solace-edge) = %+v, %v; want the second container", c, ok)
	}
	for _, name := range []string{"sol", "/solace", "Solace", ""} {
		if c, ok := Find(cs, name); ok || !reflect.DeepEqual(c, Container{}) {
			t.Errorf("Find(%q) = %+v, %v; want nothing", name, c, ok)
		}
	}
	if _, ok := Find(nil, "solace"); ok {
		t.Error("Find over no containers must find nothing")
	}
}

// TestDecodeImages: the digests, entrypoint and command of each image, in the engine's
// order; fields the engine leaves out are empty, and the environment has no field.
func TestDecodeImages(t *testing.T) {
	const out = `[
	  {"RepoDigests": ["solace/x@sha256:aa"], "Config": {"Entrypoint": ["/entry.sh"], "Cmd": ["run", "--now"],
	   "Env": ["TOKEN=hunter2"]}},
	  {"Id": "sha256:bb"},
	  {"RepoDigests": null, "Config": {"Entrypoint": null, "Cmd": null}}
	]`
	is, err := DecodeImages(out)
	if err != nil || len(is) != 3 {
		t.Fatalf("DecodeImages = %+v, %v", is, err)
	}
	want := Image{RepoDigests: []string{"solace/x@sha256:aa"}, Entrypoint: []string{"/entry.sh"}, Cmd: []string{"run", "--now"}}
	if !reflect.DeepEqual(is[0], want) {
		t.Errorf("image 0 = %+v, want %+v", is[0], want)
	}
	if !reflect.DeepEqual(is[1], Image{}) || !reflect.DeepEqual(is[2], Image{}) {
		t.Errorf("images 1 and 2 = %+v and %+v, want empty ones", is[1], is[2])
	}
	if strings.Contains(fmt.Sprintf("%+v", is), "hunter2") {
		t.Errorf("a value from Config.Env reached the decoded image: %+v", is)
	}
}

// TestDecodeImagesRefuses: under Decode's rules, no answer, a broken one and a single
// object are errors, so a failed probe never reads as "no images"; an empty array is none.
func TestDecodeImagesRefuses(t *testing.T) {
	for _, out := range []string{"", "  \n", "not json", `{"RepoDigests": []}`, `[{"RepoDigests": 3}]`} {
		if _, err := DecodeImages(out); err == nil {
			t.Errorf("DecodeImages(%q) must fail", out)
		}
	}
	for _, out := range []string{"[]", " [] \n", "null"} {
		if is, err := DecodeImages(out); err != nil || len(is) != 0 {
			t.Errorf("DecodeImages(%q) = %+v, %v; want no images", out, is, err)
		}
	}
}
