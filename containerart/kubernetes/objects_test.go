package kubernetes_test

import (
	"encoding/base64"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/goldentest"
)

// TestNamespace: the document is the three lines of identity and metadata with the
// ownership labels and annotations, no body, and no namespace line.
func TestNamespace(t *testing.T) {
	got := text(t, one(kubernetes.Namespace{Meta: meta("ns", "")}))
	want := "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: \"ns\"\n" + ownership(connectorIdentity())
	if got != want {
		t.Errorf("Namespace =\n%s\nwant\n%s", got, want)
	}
}

// TestConfigSecret: the document is an Opaque Secret; a data key is the Config's Key or
// else the basename of its Target, the keys are written sorted as base64 under data, the
// text is not in the clear, and Config.Name is not written. Duplicate keys, an unusable
// basename, a bad config and no config are refused.
func TestConfigSecret(t *testing.T) {
	cfg := func(name, target, key, content string) workload.Config {
		return workload.Config{Name: name, Target: target, Key: key, Content: content}
	}
	out := text(t, one(kubernetes.ConfigSecret{Meta: meta("cm", "ns"), Configs: []workload.Config{
		cfg("second-name", "/etc/x/other.conf", "custom", "y\n"),
		cfg("first-name", "/etc/x/app.yml", "", "x"),
		cfg("kept", "/etc/x/keep", "", "a\n\n"),
		cfg("dollar", "/etc/x/dollar", "", "PATH=$HOME:$$\n"),
	}}))
	b64 := base64.StdEncoding.EncodeToString
	want := "type: Opaque\n" +
		"data:\n" +
		"  \"app.yml\": " + strconv.Quote(b64([]byte("x"))) + "\n" +
		"  \"custom\": " + strconv.Quote(b64([]byte("y\n"))) + "\n" +
		"  \"dollar\": " + strconv.Quote(b64([]byte("PATH=$HOME:$$\n"))) + "\n" +
		"  \"keep\": " + strconv.Quote(b64([]byte("a\n\n"))) + "\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("the data is not the sorted keys in base64:\n%s\nwant it to end with:\n%s", out, want)
	}
	if !strings.Contains(out, "kind: Secret\n") || strings.Contains(out, "stringData") {
		t.Errorf("the document is not a Secret with data only:\n%s", out)
	}
	for _, name := range []string{"second-name", "first-name", "kept", "PATH="} {
		if strings.Contains(out, name) {
			t.Errorf("%s was written in the clear:\n%s", name, out)
		}
	}

	c := cfg("c", "/etc/x/app.yml", "", "x")
	for _, r := range []struct {
		name    string
		configs []workload.Config
		want    string
	}{
		{"no config", nil, "configs: is empty"},
		{"same basename", []workload.Config{c, cfg("d", "/opt/app.yml", "", "y")}, "configs[1].key: is the same Secret key as configs[0]"},
		{"key against basename", []workload.Config{c, cfg("d", "/opt/z", "app.yml", "y")}, "configs[1].key: is the same Secret key"},
		{"basename is not a key", []workload.Config{cfg("c", "/etc/a b", "", "x")}, "configs[0].key: is empty and the basename"},
		{"root target", []workload.Config{cfg("c", "/", "", "x")}, "configs[0].key: is empty and the basename"},
		{"relative target", []workload.Config{cfg("c", "etc/x", "", "x")}, "configs[0].target: "},
		{"bad key", []workload.Config{cfg("c", "/etc/x", "a b", "x")}, "configs[0].key: "},
		{"empty content", []workload.Config{cfg("c", "/etc/x", "", "")}, "configs[0].content: "},
		{"bad name", []workload.Config{cfg("A_b", "/etc/x", "", "x")}, "configs[0].name: "},
		{"control character", []workload.Config{cfg("c", "/etc/x", "", "a\rb")}, "configs[0].content: "},
	} {
		err := refuse(t, r.name, one(kubernetes.ConfigSecret{Meta: meta("cm", "ns"), Configs: r.configs}))
		if !strings.Contains(err.Error(), r.want) {
			t.Errorf("%s: err = %v, want it to contain %q", r.name, err, r.want)
		}
	}
}

// TestPersistentVolume: cluster-wide, the reclaim policy, access mode and read-only NFS
// source are stated by M; a bad quantity, server or path is refused; an IPv4 or IPv6
// server is accepted and a zone is not.
func TestPersistentVolume(t *testing.T) {
	pv := func(storage, server, path string) kubernetes.Manifest {
		return one(kubernetes.PersistentVolume{Meta: meta("pv", ""), Storage: storage, NFSServer: server, NFSPath: path})
	}
	out := text(t, pv("500Mi", "nfs1.example.com", "/exports/libs"))
	want := "spec:\n  persistentVolumeReclaimPolicy: Retain\n  capacity:\n    storage: \"500Mi\"\n  accessModes:\n  - ReadWriteMany\n" +
		"  nfs:\n    server: \"nfs1.example.com\"\n    path: \"/exports/libs\"\n    readOnly: true\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("the spec is not the constants and the fixture values:\n%s", out)
	}
	for _, server := range []string{"10.0.0.5", "fd00::5", "nfs1"} {
		render(t, pv("1Gi", server, "/x"))
	}
	for _, c := range []struct {
		name string
		m    kubernetes.Manifest
		want string
	}{
		{"no storage", pv("", "nfs1", "/x"), "storage: "},
		{"milli storage", pv("2m", "nfs1", "/x"), "storage: "},
		{"words for storage", pv("big", "nfs1", "/x"), "storage: "},
		{"no server", pv("1Gi", "", "/x"), "nfsServer: "},
		{"underscore server", pv("1Gi", "nfs_1", "/x"), "nfsServer: "},
		{"zoned server", pv("1Gi", "fe80::1%eth0", "/x"), "nfsServer: "},
		{"relative path", pv("1Gi", "nfs1", "libs"), "nfsPath: must be a clean absolute path"},
		{"dotted path", pv("1Gi", "nfs1", "/a/../b"), "nfsPath: must be a clean absolute path"},
		{"trailing slash", pv("1Gi", "nfs1", "/a/"), "nfsPath: must be a clean absolute path"},
		{"control character in the path", pv("1Gi", "nfs1", "/a\n"+marker), "nfsPath: "},
		{"no path", pv("1Gi", "nfs1", ""), "nfsPath: "},
	} {
		err := refuse(t, c.name, c.m)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

// TestPersistentVolumeClaim: an empty storageClassName so no class is chosen, the volume
// name, ReadWriteMany and the request; a bad quantity or volume name is refused.
func TestPersistentVolumeClaim(t *testing.T) {
	pvc := func(storage, volume string) kubernetes.Manifest {
		return one(kubernetes.PersistentVolumeClaim{Meta: meta("claim", "ns"), Storage: storage, VolumeName: volume})
	}
	out := text(t, pvc("2Gi", "pv-1"))
	want := "spec:\n  storageClassName: \"\"\n  volumeName: \"pv-1\"\n  accessModes:\n  - ReadWriteMany\n" +
		"  resources:\n    requests:\n      storage: \"2Gi\"\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("the spec is not the claim of the fixture:\n%s", out)
	}
	for name, c := range map[string]struct {
		m    kubernetes.Manifest
		want string
	}{
		"no storage":     {pvc("", "pv-1"), "storage: "},
		"bad storage":    {pvc("1x", "pv-1"), "storage: "},
		"no volume name": {pvc("1Gi", ""), "volumeName: must name the PersistentVolume"},
		"upper case":     {pvc("1Gi", "PV"+marker), "volumeName: "},
	} {
		err := refuse(t, name, c.m)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", name, err, c.want)
		}
	}
}

// TestService: the type has no default, the selector is sorted and quoted, an unnamed port
// is two numbers with no name line, a stated protocol is written after them, a named port
// writes its name first, and the golden holds two named ports; a bad type, selector or
// port is refused.
func TestService(t *testing.T) {
	svc := func(typ string, sel map[string]string, ports ...kubernetes.ServicePort) kubernetes.Manifest {
		return one(kubernetes.Service{Meta: meta("svc", "ns"), Type: typ, Selector: sel, Ports: ports})
	}
	sel := map[string]string{"b": "2", "app": "x"}
	out := text(t, svc("NodePort", sel, kubernetes.ServicePort{Port: 30080, TargetPort: 8080, Protocol: "UDP"}))
	want := "spec:\n  type: NodePort\n  selector:\n    \"app\": \"x\"\n    \"b\": \"2\"\n  ports:\n" +
		"  - port: 30080\n    targetPort: 8080\n    protocol: UDP\n"
	if !strings.HasSuffix(out, want) {
		t.Errorf("the spec is not the fixture's:\n%s", out)
	}
	if strings.Contains(out[strings.Index(out, "  ports:\n"):], "name:") {
		t.Errorf("the port has a name line:\n%s", out)
	}
	if !strings.HasSuffix(text(t, svc("LoadBalancer", sel, kubernetes.ServicePort{Port: 80, TargetPort: 80})), "    targetPort: 80\n") {
		t.Errorf("a port with no protocol still wrote one")
	}
	// the same port with another protocol, or another port with the same protocol, is fine
	text(t, svc("ClusterIP", sel, kubernetes.ServicePort{Name: "a", Port: 53, TargetPort: 53, Protocol: "TCP"},
		kubernetes.ServicePort{Name: "b", Port: 53, TargetPort: 53, Protocol: "UDP"},
		kubernetes.ServicePort{Name: "c", Port: 54, TargetPort: 54}))
	p := kubernetes.ServicePort{Port: 80, TargetPort: 80}
	named := func(name string, port int) kubernetes.ServicePort {
		return kubernetes.ServicePort{Name: name, Port: port, TargetPort: port}
	}
	for _, c := range []struct {
		name string
		m    kubernetes.Manifest
		want string
	}{
		{"no type", svc("", sel, p), "type: is empty"},
		{"external name", svc("ExternalName", sel, p), `type "ExternalName"`},
		{"unknown type", svc("Headless"+marker, sel, p), "type: is not a Service type"},
		{"no selector", svc("ClusterIP", nil, p), "selector: is empty"},
		{"bad selector key", svc("ClusterIP", map[string]string{"a b " + marker: "x"}, p), "selector.key: "},
		{"reserved selector key", svc("ClusterIP", map[string]string{"services.solace.com/x": "x"}, p), "selector.key "},
		{"bad selector value", svc("ClusterIP", map[string]string{"a": "x y " + marker}, p), "selector.value: "},
		{"no ports", svc("ClusterIP", sel), "ports: is empty"},
		{"port zero", svc("ClusterIP", sel, kubernetes.ServicePort{TargetPort: 80}), `ports[0].port "0": is outside 1 to 65535`},
		{"port too big", svc("ClusterIP", sel, kubernetes.ServicePort{Port: 70000, TargetPort: 80}), `ports[0].port "70000": is outside`},
		{"target zero", svc("ClusterIP", sel, kubernetes.ServicePort{Port: 80}), `ports[0].targetPort "0": is outside`},
		{"target too big", svc("ClusterIP", sel, kubernetes.ServicePort{Port: 80, TargetPort: 65536}), `ports[0].targetPort "65536": is outside`},
		{"lower-case protocol", svc("ClusterIP", sel, kubernetes.ServicePort{Port: 80, TargetPort: 80, Protocol: "tcp"}), "ports[0].protocol: must be TCP or UDP"},
		{"other protocol", svc("ClusterIP", sel, kubernetes.ServicePort{Port: 80, TargetPort: 80, Protocol: "SCTP"}), "ports[0].protocol: must be TCP or UDP"},
		{"bad name", svc("ClusterIP", sel, named("Web_"+marker, 80)), "ports[0].name: must be a DNS label"},
		{"several unnamed", svc("ClusterIP", sel, named("web", 80), p), "ports[1].name: is empty"},
		{"repeated name", svc("ClusterIP", sel, named("web", 80), named("web", 81)), "ports[1].name: repeats"},
		{"repeated port and protocol", svc("ClusterIP", sel, named("web", 80),
			kubernetes.ServicePort{Name: "tcp", Port: 80, TargetPort: 81, Protocol: "TCP"}),
			`ports[1].port "80": repeats the port and protocol of ports[0]`},
	} {
		err := refuse(t, c.name, c.m)
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

// TestServicePortsGolden: a Service with two named ports writes each entry as name, port,
// targetPort and then the protocol when stated, and matches testdata/service_ports.golden.
func TestServicePortsGolden(t *testing.T) {
	got := text(t, one(kubernetes.Service{
		Meta: meta("solmq", "ns"), Type: "ClusterIP", Selector: map[string]string{"app": "solmq"},
		Ports: []kubernetes.ServicePort{
			{Name: "amqp", Port: 5672, TargetPort: 5672},
			{Name: "metrics", Port: 9100, TargetPort: 9101, Protocol: "TCP"},
		},
	}))
	if err := goldentest.File(filepath.Join("testdata", "service_ports.golden"), []byte(got), false); err != nil {
		t.Error(err)
	}
}
