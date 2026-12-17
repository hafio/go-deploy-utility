package kubernetes_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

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

// goldens lists the seventeen fixtures in the order of the golden tables of the R5 plan: the
// six of R5a, the four Deployments and the one of plan AG, and the six other kinds.
func goldens() []golden {
	return slices.Concat(storageGoldens(), deploymentGoldens(), kindGoldens())
}

// storageGoldens lists the six fixtures of R5a.
func storageGoldens() []golden {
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

// workload reports whether the golden holds a workload document, which carries the pod
// posture: it is one of the ten of R5b or the Deployment of plan AG.
func (g golden) workload() bool {
	return slices.ContainsFunc(slices.Concat(deploymentGoldens(), kindGoldens()), func(w golden) bool { return w.name == g.name })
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

// aConfigs are the four files of A's config Secret fixture: a block with an empty line, a
// text with no final newline, a text that starts with a space, and a script.
func aConfigs() []workload.Config {
	return []workload.Config{
		{Name: "app", Target: "/opt/app/application.yml", Content: "spring:\n  x: 1\n\n  y: 2\n"},
		{Name: "status", Target: "/opt/app/status.sh", Key: "status", Content: "#!/bin/sh\necho status\n"},
		{Name: "indented", Target: "/opt/app/indented.txt", Content: "  indented first\nsecond\n"},
		{Name: "flag", Target: "/opt/app/flag", Content: "on"},
	}
}

// fixtureAStorage is shaped like A's Namespace, config Secret, libs PersistentVolume and
// claim, and Service.
func fixtureAStorage() kubernetes.Manifest {
	return kubernetes.Manifest{
		Owner: connectorIdentity(),
		Docs: []kubernetes.Doc{
			kubernetes.Namespace{Meta: meta("ns", "")},
			kubernetes.ConfigSecret{Meta: meta("solmq-config", "ns"), Configs: aConfigs()},
			kubernetes.PersistentVolume{
				Meta: meta("solmq-libs-ns", ""), Storage: "2Gi", NFSServer: "nfs1.example.com", NFSPath: "/exports/libs",
			},
			kubernetes.PersistentVolumeClaim{Meta: meta("solmq-libs", "ns"), Storage: "2Gi", VolumeName: "solmq-libs-ns"},
			kubernetes.Service{
				Meta:     meta("solmq", "ns"),
				Type:     "ClusterIP",
				Selector: map[string]string{"app": "solmq"},
				Ports:    []kubernetes.ServicePort{{Port: 8080, TargetPort: 8080}},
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
			kubernetes.ConfigSecret{Meta: meta("solmq-config", "ns"), Configs: aConfigs()},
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
				Ports: []kubernetes.ServicePort{{Port: 8080, TargetPort: 8080}},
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

// deploymentGoldens lists the four Deployment fixtures in the order of the R5b golden table,
// then the Deployment of plan AG.
func deploymentGoldens() []golden {
	return []golden{
		{name: "a_deployment_full", m: fixtureADeployment(), docs: 2},
		{name: "a_deployment_minimal", m: fixtureAMinimal(), docs: 1},
		{name: "a_deployment_image_user", m: fixtureAImageUser(), docs: 1},
		{name: "edges_deployment", m: fixtureEdges(), docs: 2},
		{name: "hosts_deployment", m: fixtureHostsDeployment(), docs: 1},
	}
}

// kindGoldens lists the six fixtures of the other workload kinds, one document each.
func kindGoldens() []golden {
	return []golden{
		{name: "statefulset", m: fixtureStatefulSet(), docs: 1},
		{name: "replicaset", m: fixtureReplicaSet(), docs: 1},
		{name: "daemonset", m: fixtureDaemonSet(), docs: 1},
		{name: "job", m: fixtureJob(), docs: 1},
		{name: "cronjob", m: fixtureCronJob(), docs: 1},
		{name: "pod", m: fixtureBarePod(), docs: 1},
	}
}

// runAs states a uid and gid, for a fixture.
func runAs(uid, gid uint32) workload.RunAs {
	r, f := workload.RunAsIDs(uid, gid)
	if f != nil {
		panic(f)
	}
	return r
}

// podSpec is a Spec with the required fields only: the identity, a name, an image with a
// tag, and a read-only root.
func podSpec(id workload.Identity, name, repository, tag string) workload.Spec {
	return workload.Spec{Identity: id, Name: name, Image: workload.Image{Repository: repository, Tag: tag}, Root: workload.RootReadOnly}
}

// okSpec is the Spec of the smallest valid pod of the connector's identity.
func okSpec() workload.Spec { return podSpec(connectorIdentity(), "app", "solace/connector", "1.2.3") }

// okDeployment is the smallest valid Deployment: a selector and a pod with required fields.
func okDeployment() kubernetes.Deployment {
	return kubernetes.Deployment{
		Meta: meta("app", "ns"), Replicas: 1, Selector: map[string]string{"app": "app"}, Template: kubernetes.Template{Spec: okSpec()},
	}
}

// deployManifest is a manifest of the connector's owner holding the documents given.
func deployManifest(docs ...kubernetes.Doc) kubernetes.Manifest {
	return kubernetes.Manifest{Owner: connectorIdentity(), Docs: docs}
}

// kindManifest is a manifest of the broker's owner with a single document.
func kindManifest(d kubernetes.Doc) kubernetes.Manifest {
	return kubernetes.Manifest{Owner: brokerIdentity(), Docs: []kubernetes.Doc{d}}
}

// fullConfigs are the two files of the full Deployment's config Secret.
func fullConfigs() []workload.Config {
	return []workload.Config{
		{Name: "app", Target: "/app/config/application.yml", Content: "spring:\n  profiles: prod\n"},
		{Name: "status", Target: "/app/config/status.sh", Key: "status", Content: "#!/bin/sh\nexit 0\n"},
	}
}

// fixtureADeployment is shaped like A's Deployment: every pod and container field is set,
// the credentials volume and the stores volume are projected, the libs claim is mounted,
// and the config Secret its configs mount is in the manifest.
func fixtureADeployment() kubernetes.Manifest {
	s := podSpec(connectorIdentity(), "solmq", "solace/connector", "1.2.3")
	s.Image.Registry = "registry.example.com"
	s.RunAs = runAs(1000, 0)
	s.Timezone = "Europe/Paris"
	s.Env = []workload.EnvVar{{Name: "JAVA_TOOL_OPTIONS", Value: "-Xms512m -Xmx1g"}, {Name: "SPRING_PROFILES_ACTIVE", Value: "prod"}}
	s.Ports = []workload.Port{{Host: "8080", Container: "8080"}}
	s.Memory = "2Gi"
	s.CPU = "500m"
	s.Secrets = []workload.Secret{
		{Name: "solmq-credentials", Target: "/app/external/credentials/mq-user", Key: "MQ_USER", Volume: "credentials"},
		{Name: "solmq-credentials", Target: "/app/external/credentials/mq-password", Key: "MQ_PASSWORD", Volume: "credentials"},
		{Name: "solmq-stores", Target: "/app/external/stores/identity.p12", Key: "mq-id", Volume: "stores"},
		{Name: "solmq-ca", Target: "/app/external/stores/ca.p12", Key: "mq-ca", Volume: "stores"},
	}
	s.Configs = fullConfigs()
	s.Health = &workload.Health{
		Test: []string{"sh", "-c", "/app/bin/ready.sh"}, Interval: 10 * time.Second, Timeout: 5 * time.Second,
		StartPeriod: 60 * time.Second, Retries: 3,
	}
	s.Labels = []workload.Label{{Key: "solace-connector/le-mode", Value: "standalone"}}

	libs := podSpec(workload.Identity{}, "libs-init", "solace/libs", "1.0")
	libs.Image.Registry = "registry.example.com"
	libs.RunAs = runAs(1000, 0)

	seconds := int64(300)
	t := kubernetes.Template{Spec: s}
	t.Init = []kubernetes.Init{{
		Spec: libs, Command: []string{"sh", "-c", "cp /dist/*.jar /app/libs/"},
		Mounts: []kubernetes.VolumeMount{{Volume: "libs", Path: "/app/libs", Writable: true}},
	}}
	t.ConfigSecret, t.ConfigVolume = "solmq-config", "config"
	t.Placement.ImagePullSecrets = []string{"solmq-image-pull"}
	t.Placement.NodeSelector = map[string]string{"zone": "a", "disktype": "ssd"}
	t.Placement.Tolerations = []kubernetes.Toleration{
		{Key: "dedicated", Operator: "Equal", Value: "solace", Effect: "NoSchedule"},
		{Key: "spot", Operator: "Exists", Effect: "NoExecute", Seconds: &seconds},
	}
	t.Placement.Affinity = antiAffinity("solmq")
	t.Placement.RunAs = runAs(1000, 2000)
	t.Placement.Volumes = []kubernetes.Volume{{Name: "libs", Claim: "solmq-libs"}, {Name: "scratch"}}
	t.Liveness = &kubernetes.TCPProbe{Port: 8080, InitialDelaySeconds: 30, PeriodSeconds: 10}
	t.Mounts = []kubernetes.VolumeMount{{Volume: "libs", Path: "/app/libs"}, {Volume: "scratch", Path: "/tmp", Writable: true}}

	return deployManifest(
		kubernetes.ConfigSecret{Meta: meta("solmq-config", "ns"), Configs: s.Configs},
		kubernetes.Deployment{Meta: meta("solmq", "ns"), Replicas: 1, Selector: map[string]string{"app": "solmq"}, Template: t},
	)
}

// antiAffinity is a pod anti-affinity tree, a preference to spread the pods of app over nodes.
func antiAffinity(app string) writer.Node {
	str, kw := writer.Str, writer.KV
	return writer.Map(kw("podAntiAffinity", writer.Map(kw("preferredDuringSchedulingIgnoredDuringExecution", writer.Seq(
		writer.Map(
			kw("weight", writer.Int(100)),
			kw("podAffinityTerm", writer.Map(
				kw("topologyKey", str("kubernetes.io/hostname")),
				kw("labelSelector", writer.Map(kw("matchLabels", writer.Map(writer.DataKV("app", str(app)))))),
			)),
		),
	)))))
}

// fixtureAMinimal is shaped like A's smallest Deployment: every optional field at its zero
// value, so nothing but the posture is written around the container.
func fixtureAMinimal() kubernetes.Manifest {
	d := okDeployment()
	d.Meta = meta("solmq-min", "ns")
	d.Selector = map[string]string{"app": "solmq"}
	d.Template.Spec.Name = "solmq"
	return deployManifest(d)
}

// fixtureAImageUser is shaped like A's run-as image: no user is stated in the pod or the
// container, and the root file system is writable, so no identity and no
// readOnlyRootFilesystem line is written.
func fixtureAImageUser() kubernetes.Manifest {
	s := podSpec(connectorIdentity(), "solmq", "solace/connector", "1.2.3")
	s.Root = workload.RootWritable
	s.Ports = []workload.Port{{Host: "8080", Container: "8080"}}
	s.Labels = []workload.Label{{Key: "solace-connector/le-mode", Value: "standalone"}}
	d := kubernetes.Deployment{
		Meta: meta("solmq-img", "ns"), Replicas: 2, Selector: map[string]string{"app": "solmq"}, Template: kubernetes.Template{Spec: s},
	}
	return deployManifest(d)
}

// fixtureEdges is built for the escape rules: '$' in an env value, a probe token and an init
// command; data keys 123, true and .token and an env name NO; a stated 0:0; a pull policy; a
// protocol; one pod extra and one container extra.
func fixtureEdges() kubernetes.Manifest {
	s := podSpec(connectorIdentity(), "edges", "solace/edges", "1.0")
	s.PullPolicy = "IfNotPresent"
	s.RunAs = runAs(0, 0)
	s.Timezone = "UTC"
	s.Env = []workload.EnvVar{{Name: "NO", Value: "x$(date)"}, {Name: "JAVA_OPTS", Value: "-Dhome=$HOME"}}
	s.Ports = []workload.Port{{Host: "9090", Container: "9090", Protocol: "udp"}}
	s.Memory = "512Mi"
	s.Secrets = []workload.Secret{
		{Name: "edge-creds", Target: "/run/edges/a", Key: "123", Volume: "edge-secrets"},
		{Name: "edge-creds", Target: "/run/edges/b", Key: "true", Volume: "edge-secrets"},
		{Name: "edge-creds", Target: "/run/edges/c", Key: ".token", Volume: "edge-secrets"},
	}
	s.Configs = []workload.Config{{Name: "hidden", Target: "/etc/edge/hidden.conf", Key: ".hidden", Content: "x=1\n"}}
	s.Health = &workload.Health{
		Test: []string{"sh", "-c", "exit ${UNSET:-0}"}, Interval: 10 * time.Second, Timeout: 5 * time.Second, Retries: 3,
	}

	ini := podSpec(workload.Identity{}, "edge-init", "solace/libs", "1.0")
	t := kubernetes.Template{Spec: s}
	t.Init = []kubernetes.Init{{
		Spec: ini, Command: []string{"sh", "-c", "cp $SRC /dst"},
		Mounts: []kubernetes.VolumeMount{{Volume: "work", Path: "/work", Writable: true}},
	}}
	t.ConfigSecret, t.ConfigVolume = "edge-config", "edge-config-vol"
	t.Placement.Volumes = []kubernetes.Volume{{Name: "work"}}
	t.Extra = []kubernetes.Setting{{Key: "terminationGracePeriodSeconds", Value: writer.Int(30)}}
	t.ContainerExtra = []kubernetes.Setting{{Key: "workingDir", Value: writer.Str("/opt/app")}}

	return deployManifest(
		kubernetes.ConfigSecret{Meta: meta("edge-config", "ns"), Configs: s.Configs},
		kubernetes.Deployment{Meta: meta("edges", "ns"), Replicas: 1, Selector: map[string]string{"app": "edges"}, Template: t},
	)
}

// fixtureHostsDeployment is the plan AG case: two extra hosts written as hostAliases, a
// named container port beside an unnamed one, a CPU quantity with no memory, a readiness
// probe with a first delay, and two environment names with '-' and '.'.
func fixtureHostsDeployment() kubernetes.Manifest {
	s := podSpec(brokerIdentity(), "solace-hosts", "solace/pubsubplus-standard", "10.9.1")
	s.Env = []workload.EnvVar{
		{Name: "redundancy_group_node_solace-primary_connectvia", Value: "solace-primary"},
		{Name: "logging.level", Value: "debug"},
	}
	s.Ports = []workload.Port{{Host: "8080", Container: "8080", Name: "management"}, {Host: "55555", Container: "55555"}}
	s.CPU = "1.5"
	s.ExtraHosts = []workload.ExtraHost{
		{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}},
		{IP: "2001:db8::10", Hostnames: []string{"mq2.internal"}},
	}
	s.Health = &workload.Health{Test: []string{"/usr/sbin/healthcheck"}, Interval: 10 * time.Second, Timeout: 5 * time.Second, Retries: 3}
	t := kubernetes.Template{Spec: s, ReadinessInitialDelaySeconds: 15}
	return kindManifest(kubernetes.Deployment{
		Meta: meta("solace-hosts", "ns"), Replicas: 1, Selector: map[string]string{"app": "solace-hosts"}, Template: t,
	})
}

// fixtureStatefulSet is built for the kind: a governing Service name, a claim template with a
// class and one without, both mounted writable, and a readiness probe.
func fixtureStatefulSet() kubernetes.Manifest {
	s := podSpec(brokerIdentity(), "dbstore", "solace/store", "2.0")
	s.Ports = []workload.Port{{Host: "5000", Container: "5000"}}
	s.Health = &workload.Health{Test: []string{"/bin/check"}, Interval: 10 * time.Second, Timeout: 5 * time.Second, Retries: 3}
	s.Labels = []workload.Label{{Key: "solace-util/tier", Value: "data"}}
	t := kubernetes.Template{Spec: s}
	t.Mounts = []kubernetes.VolumeMount{
		{Volume: "data", Path: "/var/lib/data", Writable: true}, {Volume: "scratch", Path: "/var/scratch", Writable: true},
	}
	return kindManifest(kubernetes.StatefulSet{
		Meta: meta("dbstore", "ns"), Replicas: 3, Selector: map[string]string{"app": "dbstore"}, ServiceName: "dbstore-hl",
		ClaimTemplates: []kubernetes.ClaimTemplate{{Name: "data", Storage: "10Gi", StorageClass: "fast"}, {Name: "scratch", Storage: "1Gi"}},
		Template:       t,
	})
}

// fixtureReplicaSet is built for the kind: a minimal template.
func fixtureReplicaSet() kubernetes.Manifest {
	t := kubernetes.Template{Spec: podSpec(brokerIdentity(), "echo", "solace/echo", "1.0")}
	return kindManifest(kubernetes.ReplicaSet{Meta: meta("echo", "ns"), Replicas: 2, Selector: map[string]string{"app": "echo"}, Template: t})
}

// fixtureDaemonSet is built for the kind: a node selector, a toleration and a liveness probe.
func fixtureDaemonSet() kubernetes.Manifest {
	s := podSpec(brokerIdentity(), "agent", "solace/agent", "1.0")
	s.Ports = []workload.Port{{Host: "9100", Container: "9100"}}
	t := kubernetes.Template{Spec: s}
	t.Placement.NodeSelector = map[string]string{"kubernetes.io/os": "linux"}
	t.Placement.Tolerations = []kubernetes.Toleration{{Key: "node-role", Operator: "Exists", Effect: "NoSchedule"}}
	t.Liveness = &kubernetes.TCPProbe{Port: 9100, PeriodSeconds: 20}
	return kindManifest(kubernetes.DaemonSet{Meta: meta("agent", "ns"), Selector: map[string]string{"app": "agent"}, Template: t})
}

// fixtureJob is built for the kind: a stated zero backoff limit, a ttl, one template label and
// a liveness probe.
func fixtureJob() kubernetes.Manifest {
	s := podSpec(brokerIdentity(), "migrate", "solace/migrate", "1.0")
	s.Restart = "OnFailure"
	s.Ports = []workload.Port{{Host: "8080", Container: "8080"}}
	s.Labels = []workload.Label{{Key: "solace-util/job", Value: "migrate"}}
	t := kubernetes.Template{Spec: s}
	t.Liveness = &kubernetes.TCPProbe{Port: 8080, PeriodSeconds: 15}
	backoff, ttl := 0, 600
	return kindManifest(kubernetes.Job{Meta: meta("migrate", "ns"), BackoffLimit: &backoff, TTLSecondsAfterFinished: &ttl, Template: t})
}

// fixtureCronJob is built for the kind: a schedule, a concurrency policy, the job's run policy
// and no label, so its template has no metadata.
func fixtureCronJob() kubernetes.Manifest {
	s := podSpec(brokerIdentity(), "nightly", "solace/nightly", "1.0")
	s.Restart = "Never"
	backoff, ttl := 2, 3600
	return kindManifest(kubernetes.CronJob{
		Meta: meta("nightly", "ns"), Schedule: "0 3 * * *", ConcurrencyPolicy: "Forbid", BackoffLimit: &backoff,
		TTLSecondsAfterFinished: &ttl, Template: kubernetes.Template{Spec: s},
	})
}

// fixtureBarePod is built for the kind: a stated restart word, a tool label after the
// ownership labels, and a readiness probe.
func fixtureBarePod() kubernetes.Manifest {
	s := podSpec(brokerIdentity(), "probe", "solace/probe", "1.0")
	s.Restart = "Always"
	s.Health = &workload.Health{Test: []string{"/bin/check"}, Interval: 10 * time.Second, Timeout: 5 * time.Second, Retries: 3}
	s.Labels = []workload.Label{{Key: "solace-util/role", Value: "probe"}}
	return kindManifest(kubernetes.Pod{Meta: meta("probe", "ns"), Template: kubernetes.Template{Spec: s}})
}
