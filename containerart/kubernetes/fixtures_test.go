package kubernetes_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hafio/go-deploy-utility/containerart/kubernetes"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// marker stands for a secret pasted into a value. No error message may echo it.
const marker = "hunter2"

// golden is one fixture with the file in testdata it is written to. A refs golden is
// written by Manifest.Refs, any other by Manifest.Render. docs is the number of documents
// the stream holds, and unowned the Kind/name of the documents that carry no ownership.
type golden struct {
	name    string
	m       kubernetes.Manifest
	docs    int
	unowned []string
	refs    bool
}

// goldens lists the six fixtures in the order of the golden table of the R5 plan.
func goldens() []golden {
	return []golden{
		{name: "a_secrets", m: fixtureASecrets(), docs: 3},
		{name: "a_storage", m: fixtureAStorage(), docs: 5},
		{name: "b_secrets", m: fixtureBSecrets(), docs: 3},
		{name: "b_operator", m: fixtureBOperator(), docs: 4, unowned: operatorUnowned()},
		{name: "b_custom", m: fixtureBCustom(), docs: 1},
		{name: "refs", m: fixtureRefs(), docs: 9, refs: true},
	}
}

// operatorUnowned names, as Kind/name, the four documents of the operator stream that carry
// no ownership: three vendor documents and regcred.
func operatorUnowned() []string {
	return []string{
		"Namespace/" + operatorNS, "Secret/regcred",
		"ServiceAccount/pubsubplus-operator-controller-manager", "Deployment/pubsubplus-operator-controller-manager",
	}
}

// output writes the golden's stream: Refs for the refs fixture, Render for the rest.
func (g golden) output(t *testing.T) []byte {
	t.Helper()
	if g.refs {
		b, err := g.m.Refs()
		if err != nil {
			t.Fatalf("%s: Refs refused: %v", g.name, err)
		}
		return b
	}
	return render(t, g.m)
}

// readGolden returns the bytes of testdata/NAME.golden.
func readGolden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name+".golden"))
	if err != nil {
		t.Fatalf("golden %s: %v", name, err)
	}
	return string(b)
}

// render renders m and fails the test on a refusal.
func render(t *testing.T, m kubernetes.Manifest) []byte {
	t.Helper()
	b, err := m.Render()
	if err != nil {
		t.Fatalf("Render refused: %v", err)
	}
	return b
}

// text renders m and returns the stream as text.
func text(t *testing.T, m kubernetes.Manifest) string { return string(render(t, m)) }

// refuse renders m and fails the test unless Render refused it with no bytes and with no
// marker in the message. name labels the row. It returns the error.
func refuse(t *testing.T, name string, m kubernetes.Manifest) error {
	t.Helper()
	b, err := m.Render()
	if err == nil {
		t.Fatalf("%s: rendered, want a refusal:\n%s", name, b)
	}
	if b != nil {
		t.Errorf("%s: a refusal returned %d bytes, want none", name, len(b))
	}
	if strings.Contains(err.Error(), marker) {
		t.Errorf("%s: the error echoed the marker: %q", name, err)
	}
	return err
}

// one is a manifest of the connector's owner with a single document.
func one(d kubernetes.Doc) kubernetes.Manifest {
	return kubernetes.Manifest{Owner: connectorIdentity(), Docs: []kubernetes.Doc{d}}
}

// lines returns the lines of a stream.
func lines(out string) []string { return strings.Split(strings.TrimSuffix(out, "\n"), "\n") }

// connectorIdentity is A's identity: all five values.
func connectorIdentity() workload.Identity {
	return workload.Identity{
		Tool:        "solmq-conn-util",
		Instance:    "primary",
		Solution:    "messaging",
		DevelopedBy: "professional-services",
		Version:     "1.2.3",
	}
}

// brokerIdentity is B's identity.
func brokerIdentity() workload.Identity {
	return workload.Identity{
		Tool:        "solace-util",
		Instance:    "dev-broker",
		Solution:    "event-broker",
		DevelopedBy: "professional-services",
		Version:     "0.9.0",
	}
}

// meta names a namespaced document; a cluster-wide one passes an empty namespace.
func meta(name, ns string) kubernetes.Meta { return kubernetes.Meta{Name: name, Namespace: ns} }

// fixtureASecrets is shaped like A's three Secrets: the credentials Secret (A wrote it as
// stringData, M writes data), the stores Secret and the image-pull Secret for Docker Hub.
func fixtureASecrets() kubernetes.Manifest {
	return kubernetes.Manifest{
		Owner: connectorIdentity(),
		Docs: []kubernetes.Doc{
			kubernetes.Secret{
				Meta: meta("solmq-credentials", "ns"),
				Data: map[string][]byte{"MQ_USER": []byte("mqadmin"), "MQ_PASSWORD": []byte(`sec"ret`)},
			},
			kubernetes.Secret{
				Meta: meta("solmq-stores", "ns"),
				Data: map[string][]byte{"mq-id": []byte("IDDATA\n"), "mq-ca": []byte("CADATA\n")},
			},
			kubernetes.RegistrySecret{
				Meta:     meta("solmq-image-pull", "ns"),
				Registry: kubernetes.DockerHubKey,
				Username: "repo-user",
				Password: "CHANGE-ME-registry",
			},
		},
	}
}

// aConfigs are the four files of A's ConfigMap fixture: a block with an empty line, a
// text with no final newline, a text that starts with a space, and a script.
func aConfigs() []workload.Config {
	return []workload.Config{
		{Name: "app", Target: "/opt/app/application.yml", Content: "spring:\n  x: 1\n\n  y: 2\n"},
		{Name: "status", Target: "/opt/app/status.sh", Key: "status", Content: "#!/bin/sh\necho status\n"},
		{Name: "indented", Target: "/opt/app/indented.txt", Content: "  indented first\nsecond\n"},
		{Name: "flag", Target: "/opt/app/flag", Content: "on"},
	}
}

// fixtureAStorage is shaped like A's Namespace, ConfigMap, libs PersistentVolume and
// claim, and Service.
func fixtureAStorage() kubernetes.Manifest {
	return kubernetes.Manifest{
		Owner: connectorIdentity(),
		Docs: []kubernetes.Doc{
			kubernetes.Namespace{Meta: meta("ns", "")},
			kubernetes.ConfigMap{Meta: meta("solmq-config", "ns"), Configs: aConfigs()},
			kubernetes.PersistentVolume{
				Meta: meta("solmq-libs-ns", ""), Storage: "2Gi", NFSServer: "nfs1.example.com", NFSPath: "/exports/libs",
			},
			kubernetes.PersistentVolumeClaim{Meta: meta("solmq-libs", "ns"), Storage: "2Gi", VolumeName: "solmq-libs-ns"},
			kubernetes.Service{
				Meta:     meta("solmq", "ns"),
				Type:     "ClusterIP",
				Selector: map[string]string{"app": "solmq"},
				Port:     workload.Port{Host: "8080", Container: "8080"},
			},
		},
	}
}

// tlsDigest is the digest B's TLS Secret carries as an annotation: the SHA-256 of the key
// followed by the certificate chain, in hex, 64 characters.
func tlsDigest(cert, key []byte) string {
	sum := sha256.Sum256(append(append([]byte{}, key...), cert...))
	return hex.EncodeToString(sum[:])
}

// fixtureBSecrets is shaped like B's admin, TLS and image-pull Secrets.
func fixtureBSecrets() kubernetes.Manifest {
	cert, key := []byte("CERTDATA\nCADATA\n"), []byte("KEYDATA\n")
	tls := meta("solace-tls-secret", "solace")
	tls.Annotations = []kubernetes.Annotation{{Key: "solace-util.sha256", Value: tlsDigest(cert, key)}}
	return kubernetes.Manifest{
		Owner: brokerIdentity(),
		Docs: []kubernetes.Doc{
			kubernetes.Secret{
				Meta: meta("solace-admin-secret", "solace"),
				Data: map[string][]byte{
					"username_admin_password":   []byte("CHANGE-ME-admin"),
					"username_monitor_password": []byte("CHANGE-ME-monitor"),
					"preshared_auth_key":        []byte("CHANGE-ME-run-openssl-rand-base64-32"),
				},
			},
			kubernetes.TLSSecret{Meta: tls, Cert: cert, Key: key},
			kubernetes.RegistrySecret{
				Meta:     meta("solace-image-pull", "solace"),
				Registry: "registry.example.com",
				Username: "repo-user",
				Password: "CHANGE-ME-registry",
			},
		},
	}
}

// operatorNS is the namespace of B's operator bundle.
const operatorNS = "pubsubplus-operator-system"

// rawNamespace, rawServiceAccount and rawDeployment are three documents of a vendor
// bundle. The Deployment's text has no final newline, as B's bundle has none.
func rawNamespace() kubernetes.Raw {
	text := "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: " + operatorNS + "\n"
	return kubernetes.Raw{
		APIVersion: "v1",
		Kind:       "Namespace",
		Name:       operatorNS,
		Text:       []byte(text),
	}
}

func rawServiceAccount(ns string) kubernetes.Raw {
	name := "pubsubplus-operator-controller-manager"
	text := "apiVersion: v1\nkind: ServiceAccount\nmetadata:\n  name: " + name + "\n  namespace: " + ns + "\n"
	return kubernetes.Raw{
		APIVersion: "v1",
		Kind:       "ServiceAccount",
		Name:       name,
		Namespace:  ns,
		Text:       []byte(text),
	}
}

func rawDeployment() kubernetes.Raw {
	name := "pubsubplus-operator-controller-manager"
	text := "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: " + name + "\n  namespace: " + operatorNS +
		"\nspec:\n  replicas: 1"
	return kubernetes.Raw{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       name,
		Namespace:  operatorNS,
		Text:       []byte(text),
	}
}

// regcred is B's operator pull Secret: the fixed name, no label and no annotation.
func regcred() kubernetes.RegistrySecret {
	return kubernetes.RegistrySecret{
		Meta:     meta("regcred", operatorNS),
		Registry: "registry.example.com",
		Username: "repo-user",
		Password: "CHANGE-ME-registry",
		Unowned:  true,
	}
}

// fixtureBOperator is shaped like B's operator stream: the bundle's Namespace, regcred,
// then the rest of the bundle as given.
func fixtureBOperator() kubernetes.Manifest {
	return kubernetes.Manifest{
		Owner: brokerIdentity(),
		Docs:  []kubernetes.Doc{rawNamespace(), regcred(), rawServiceAccount(operatorNS), rawDeployment()},
	}
}

// brokerSpec is the tree of B's PubSubPlusEventBroker body, cut down: numbers as numbers,
// text quoted, a key with an underscore as a data key, and lists with their dashes two
// under the key.
func brokerSpec() writer.Node {
	str, num, kw := writer.Str, writer.Int, writer.KV
	return writer.Map(
		kw("image", writer.Map(
			kw("repository", str("registry.example.com/solace-pubsub-standard")),
			kw("tag", str("10.26.0.8755")),
			kw("pullPolicy", str("IfNotPresent")),
			kw("pullSecrets", writer.Seq(writer.Map(kw("name", str("solace-image-pull"))))),
		)),
		kw("adminCredentialsSecret", str("solace-admin-secret")),
		kw("redundancy", writer.Bool(true)),
		kw("updateStrategy", str("automatedRolling")),
		kw("podDisruptionBudgetForHA", writer.Bool(true)),
		kw("systemScaling", writer.Map(
			writer.DataKV("system_scaling_maxconnectioncount", num(100)),
			writer.DataKV("system_scaling_maxqueuemessagecount", num(100)),
			writer.DataKV("messagespool_maxspoolusage", num(10000)),
			kw("messagingNodeCpu", str("2")),
			kw("messagingNodeMemory", str("3410Mi")),
		)),
		kw("securityContext", writer.Map(kw("runAsUser", num(1000001)), kw("fsGroup", num(1000002)))),
		kw("brokerContainerSecurity", writer.Map(kw("runAsUser", num(1000001)), kw("runAsGroup", num(1000002)))),
		kw("service", writer.Map(
			kw("type", str("LoadBalancer")),
			kw("annotations", writer.Map(writer.DataKV("metallb.universe.tf/loadBalancerIPs", str("10.0.0.50")))),
			kw("ports", writer.Seq(writer.Map(
				kw("containerPort", num(55555)),
				kw("name", str("tcp-smf")),
				kw("protocol", str("TCP")),
				kw("servicePort", num(55555)),
			))),
		)),
	)
}

// brokerCR is B's custom resource around brokerSpec, in the given namespace.
func brokerCR(ns string) kubernetes.Custom {
	return kubernetes.Custom{
		Meta:       meta("dev-broker", ns),
		APIVersion: "pubsubplus.solace.com/v1beta1",
		Kind:       "PubSubPlusEventBroker",
		Spec:       brokerSpec(),
	}
}

// fixtureBCustom is shaped like B's broker custom resource: the name before the
// namespace, ownership labels, a tool annotation, a quoted apiVersion and kind.
func fixtureBCustom() kubernetes.Manifest {
	cr := brokerCR("solace")
	cr.Meta.Annotations = []kubernetes.Annotation{{Key: "solace-util/note", Value: "dev broker"}}
	return kubernetes.Manifest{Owner: brokerIdentity(), Docs: []kubernetes.Doc{cr}}
}

// rawCRD is a vendor CustomResourceDefinition, which a remove never names.
func rawCRD() kubernetes.Raw {
	name := "pubsubpluseventbrokers.pubsubplus.solace.com"
	text := "apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: " + name + "\n"
	return kubernetes.Raw{
		APIVersion: "apiextensions.k8s.io/v1",
		Kind:       "CustomResourceDefinition",
		Name:       name,
		Text:       []byte(text),
	}
}

// fixtureRefs is a deployed set as a remove names it: a Namespace and a CRD it leaves
// out, a credentials Secret that holds the marker, a stores Secret with no data, and the
// rest. The owner is left unset, since a remove reads none.
func fixtureRefs() kubernetes.Manifest {
	return kubernetes.Manifest{
		Docs: []kubernetes.Doc{
			kubernetes.Namespace{Meta: meta("ns", "")},
			rawCRD(),
			kubernetes.ConfigMap{Meta: meta("solmq-config", "ns"), Configs: aConfigs()},
			kubernetes.Secret{Meta: meta("solmq-credentials", "ns"), Data: map[string][]byte{"MQ_PASSWORD": []byte(marker)}},
			kubernetes.Secret{Meta: meta("solmq-stores", "ns")},
			kubernetes.RegistrySecret{
				Meta: meta("solmq-image-pull", "ns"), Registry: kubernetes.DockerHubKey, Username: "u", Password: marker,
			},
			kubernetes.PersistentVolume{
				Meta: meta("solmq-libs-ns", ""), Storage: "2Gi", NFSServer: "nfs1.example.com", NFSPath: "/exports/libs",
			},
			kubernetes.PersistentVolumeClaim{Meta: meta("solmq-libs", "ns"), Storage: "2Gi", VolumeName: "solmq-libs-ns"},
			kubernetes.Service{
				Meta: meta("solmq", "ns"), Type: "ClusterIP", Selector: map[string]string{"app": "solmq"},
				Port: workload.Port{Host: "8080", Container: "8080"},
			},
			brokerCR("ns"),
			rawServiceAccount("ns"),
		},
	}
}

// ownership returns the labels and annotations lines an owned document of id carries
// under metadata, as Manifest.Render writes them on an unstamped build.
func ownership(id workload.Identity) string {
	s := "  labels:\n"
	for _, l := range id.Labels() {
		s += "    " + strconv.Quote(l.Key) + ": " + strconv.Quote(l.Value) + "\n"
	}
	s += "  annotations:\n    \"deploy.solace.com/lib\": \"go-deploy-devel\"\n"
	if id.Version != "" {
		s += "    \"deploy.solace.com/version\": " + strconv.Quote(id.Version) + "\n"
	}
	return s
}

// okSecret is a Secret that passes every check, with the metadata m.
func okSecret(m kubernetes.Meta) kubernetes.Secret {
	return kubernetes.Secret{Meta: m, Data: map[string][]byte{"k": []byte("v")}}
}

// idx returns the position of the first line that starts with prefix, or -1.
func idx(ls []string, prefix string) int {
	for i, l := range ls {
		if strings.HasPrefix(l, prefix) {
			return i
		}
	}
	return -1
}

// errLines returns the messages of a joined error, one per line.
func errLines(err error) []string { return strings.Split(err.Error(), "\n") }
