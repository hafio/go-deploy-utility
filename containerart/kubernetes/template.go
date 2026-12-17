package kubernetes

import (
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
	"github.com/hafio/go-deploy-utility/internal/posture"
)

// Template is the pod every workload kind shares: one container described by a
// workload.Spec, its init containers, the config Secret its configs mount, its placement and
// mounts, a liveness probe and the keys M does not model. Each kind is its own Meta, its
// own fields and a Template. A zero value writes nothing, except where a rule says it is
// refused: Spec.Root, the Job and CronJob restart word, and the other required fields of
// Spec.
//
// The pod is written from Spec.Check(SinkKubernetes) and the rules below. The Spec.Identity
// must equal Manifest.Owner (refused at `identity` otherwise), since nothing on Kubernetes
// is written from it but the manifest stamps its own. Spec.StartPeriod writes nothing: a
// readiness probe that fails early only keeps the pod out of the Service, so there is no
// failure to grace. A directory mount hides what the image holds at that path, so a tool
// gives secrets a directory of their own.
type Template struct {
	// Spec is the container: name, image, pull policy, run-as user, restart word, root
	// file system, environment, ports and their names, memory, CPU, extra hosts, secrets,
	// configs, health probe and labels. The restart word is checked for the kind. Health
	// is the readiness probe, refused on a Job and a CronJob. CPU and Memory are each
	// written as the request and the limit. The extra hosts are the pod's hostAliases.
	// Labels are the pod template labels.
	Spec workload.Spec

	// Init are the init containers, in order. Every kind has them.
	Init []Init

	// ConfigSecret names the ConfigSecret document that holds the configs and ConfigVolume
	// the volume that mounts it, a Secret volume of mode 0400. Both are required when
	// Spec.Configs is not empty and refused when it is. Manifest.Render refuses a workload
	// whose ConfigSecret is not in the manifest, in the workload's namespace, with the same
	// data keys; an ordinary Secret of that name does not count.
	//
	// Each config is mounted by subPath, and the kubelet never refreshes a subPath mount,
	// so a file keeps the text the pod started with and a changed Secret reaches a pod only
	// through a restart.
	ConfigSecret string
	ConfigVolume string

	// Placement is where the pod runs and the volumes it declares.
	Placement Placement

	// Liveness is a TCP liveness probe. Nil writes none.
	Liveness *TCPProbe

	// ReadinessInitialDelaySeconds is the wait before the first readiness probe, written
	// as the probe's initialDelaySeconds. It is 0 or more; zero writes no line, and a
	// delay above zero needs Spec.Health, the probe it delays.
	ReadinessInitialDelaySeconds int

	// Mounts are mounts of Placement.Volumes into the container, after the Secret and
	// config mounts.
	Mounts []VolumeMount

	// Extra are pod spec keys M does not model, written last in the pod spec. A key M
	// writes, or one that reaches the host, is refused (internal/posture).
	Extra []Setting

	// ContainerExtra are container keys M does not model, written last in the container.
	ContainerExtra []Setting
}

// templateKind names the kind a pod is built for. It decides the restart and probe rules
// and the name the messages use.
type templateKind string

const (
	kindDeployment  templateKind = "Deployment"
	kindStatefulSet templateKind = "StatefulSet"
	kindReplicaSet  templateKind = "ReplicaSet"
	kindDaemonSet   templateKind = "DaemonSet"
	kindJob         templateKind = "Job"
	kindCronJob     templateKind = "CronJob"
	kindPod         templateKind = "Pod"
)

// batch reports whether the kind runs to completion: a Job or a CronJob.
func (k templateKind) batch() bool { return k == kindJob || k == kindCronJob }

// specProblems returns every problem of a Spec for Kubernetes, each renamed with the
// prefix in front of its field. Spec.Check returns only *workload.FieldError values.
func specProblems(prefix string, s workload.Spec) []error {
	var out []error
	for _, e := range flatten(s.Check(workload.SinkKubernetes)) {
		f, _ := e.(*workload.FieldError)
		out = append(out, f.At(prefix+f.Field))
	}
	return out
}

// configKeyOf returns the Secret key a Config writes: its Key, else the basename of its
// Target.
func configKeyOf(c workload.Config) string {
	if c.Key != "" {
		return c.Key
	}
	return path.Base(c.Target)
}

// volumeNames returns the names of the volumes the Template declares: the Secret volumes,
// the config volume when there are configs, and Placement.Volumes.
func (t Template) volumeNames() map[string]bool {
	names := map[string]bool{}
	for _, v := range secretVolumes(t.Spec.Secrets) {
		names[v.name] = true
	}
	if len(t.Spec.Configs) > 0 {
		names[t.ConfigVolume] = true
	}
	for _, v := range t.Placement.Volumes {
		names[v.Name] = true
	}
	return names
}

// problems returns every problem of the Template for the kind, in this order: the Spec,
// the restart word and the probe rule of the kind, the readiness delay, the config names,
// the volumes, the placement, the liveness probe, the mounts, the init containers and
// the extras.
// claims are the names of the claim templates of a StatefulSet, which a mount may name
// like a volume.
func (t Template) problems(kind templateKind, claims []string) []error {
	var errs []error
	add := func(f *workload.FieldError) {
		if f != nil {
			errs = append(errs, f)
		}
	}
	errs = append(errs, specProblems("", t.Spec)...)

	// Spec.Check already refused a word outside the three, so the kind's rule runs only
	// on a word that passed it, and nothing is reported twice.
	if workload.ValidRestart(workload.SinkKubernetes, t.Spec.Restart) == nil {
		add(workload.ValidKubeRestart(string(kind), t.Spec.Restart))
		if kind.batch() && t.Spec.Restart == "" {
			add(fail("restart", "is empty: the pod of a "+string(kind)+" must state OnFailure or Never, because the API "+
				"refuses the default Always"))
		}
	}
	if kind.batch() && t.Spec.Health != nil {
		add(fail("health", "is set on a "+string(kind)+": its pod runs to completion and is no Service endpoint, so a "+
			"readiness probe gates nothing: remove it"))
	}
	if n := t.ReadinessInitialDelaySeconds; n < 0 {
		add(failNum("readinessInitialDelaySeconds", n, "must be 0 or more"))
	} else if n > 0 && t.Spec.Health == nil {
		add(failNum("readinessInitialDelaySeconds", n, "is set with no health check: it delays the readiness probe "+
			"that Spec.Health writes, so set Spec.Health or remove the delay"))
	}

	vols := map[string]string{}
	for _, v := range secretVolumes(t.Spec.Secrets) {
		vols[v.name] = "a Secret volume"
	}
	if len(t.Spec.Configs) > 0 {
		switch {
		case t.ConfigSecret == "":
			add(fail("configSecret", "is empty: name the Secret that holds the configs, which the manifest must also hold"))
		case !workload.ValidDNSSubdomain(t.ConfigSecret):
			add(fail("configSecret", "must be the name of a Secret, a DNS subdomain (the value is not shown)"))
		}
		switch {
		case t.ConfigVolume == "":
			add(fail("configVolume", "is empty: name the volume that mounts the config Secret"))
		case !workload.ValidDNSLabel(t.ConfigVolume):
			add(fail("configVolume", "must be a DNS label: 1 to 63 lower-case letters, digits and '-' (the value is not "+
				"shown)"))
		default:
			if first, dup := vols[t.ConfigVolume]; dup {
				add(fail("configVolume", "is the same volume name as "+first+": give each volume its own name (the name "+
					"is not shown)"))
			} else {
				vols[t.ConfigVolume] = "configVolume"
			}
		}
	} else {
		if t.ConfigSecret != "" {
			add(fail("configSecret", "is set but the Spec has no configs to mount: remove it"))
		}
		if t.ConfigVolume != "" {
			add(fail("configVolume", "is set but the Spec has no configs to mount: remove it"))
		}
	}

	known := map[string]bool{}
	for i, v := range t.Placement.Volumes {
		at := index("placement.volumes", i)
		if !workload.ValidDNSLabel(v.Name) {
			add(fail(at+".name", "must be a DNS label: 1 to 63 lower-case letters, digits and '-' (the value is not shown)"))
		} else if first, dup := vols[v.Name]; dup {
			add(fail(at+".name", "is the same volume name as "+first+": give each volume its own name (the name is not "+
				"shown)"))
		} else {
			vols[v.Name] = at
			known[v.Name] = true
		}
		if v.Claim != "" && !workload.ValidDNSSubdomain(v.Claim) {
			add(fail(at+".claim", "must be the name of a PersistentVolumeClaim, a DNS subdomain (the value is not shown)"))
		}
	}
	for _, c := range claims {
		known[c] = true
	}

	errs = append(errs, placementProblems(t.Placement)...)

	if p := t.Liveness; p != nil {
		if p.Port < 1 || p.Port > 65535 {
			add(failNum("liveness.port", p.Port, "is outside 1 to 65535"))
		}
		if p.InitialDelaySeconds < 0 {
			add(failNum("liveness.initialDelaySeconds", p.InitialDelaySeconds, "must be 0 or more"))
		}
		if p.PeriodSeconds < 1 {
			add(failNum("liveness.periodSeconds", p.PeriodSeconds, "must be above 0"))
		}
	}

	taken := map[string]string{}
	for _, v := range secretVolumes(t.Spec.Secrets) {
		taken[v.dir] = "the directory of Secret volume " + strconv.Quote(v.name)
	}
	for i, c := range t.Spec.Configs {
		if c.Check(workload.SinkKubernetes) == nil {
			taken[c.Target] = index("configs", i) + ".target"
		}
	}
	errs = append(errs, mountProblems("mounts", t.Mounts, known, taken)...)

	names := map[string]string{t.Spec.Name: "name"}
	initKnown := map[string]bool{}
	for _, v := range t.Placement.Volumes {
		initKnown[v.Name] = true
	}
	for i, in := range t.Init {
		at := index("init", i)
		if in.Spec.Identity != (workload.Identity{}) {
			add(fail(at+".identity", "must be empty: an init container takes the identity of its Template, so a tool "+
				"states it once"))
		}
		checked := in.Spec
		checked.Identity = t.Spec.Identity
		// The identity is the Template's, already checked with its Spec, so an init
		// container does not report it again.
		for _, e := range specProblems(at+".", checked) {
			if !strings.HasPrefix(e.(*workload.FieldError).Field, at+".identity") {
				errs = append(errs, e)
			}
		}
		for _, r := range []struct {
			field string
			set   bool
			why   string
		}{
			{"ports", len(in.Spec.Ports) > 0, "an init container publishes no port"},
			{"health", in.Spec.Health != nil, "the API refuses a readiness probe on an init container"},
			{"labels", len(in.Spec.Labels) > 0, "the pod template labels are the Template's"},
			{"restart", in.Spec.Restart != "", "a restart policy on an init container makes it a sidecar"},
			{"secrets", len(in.Spec.Secrets) > 0, "an init container mounts only through Init.Mounts"},
			{"configs", len(in.Spec.Configs) > 0, "an init container mounts only through Init.Mounts"},
			{"memory", in.Spec.Memory != "", "an init container has no resources in this step"},
			{"cpu", in.Spec.CPU != "", "an init container has no resources in this step"},
			{"extraHosts", len(in.Spec.ExtraHosts) > 0, "the pod's hostAliases come from the Template's Spec"},
		} {
			if r.set {
				add(fail(at+"."+r.field, "has no form on an init container: "+r.why+"; remove it"))
			}
		}
		for j, tok := range in.Command {
			add(workload.CheckText(tok).At(index(at+".command", j)))
		}
		if first, dup := names[in.Spec.Name]; dup {
			add(fail(at+".name", "is the same container name as "+first+": the API wants each container named once "+
				"(the name is not shown)"))
		} else {
			names[in.Spec.Name] = at + ".name"
		}
		errs = append(errs, mountProblems(at+".mounts", in.Mounts, initKnown, map[string]string{})...)
	}

	errs = append(errs, checkExtras("extra", "pod spec", t.Extra, posture.KubernetesPodExtra)...)
	return append(errs, checkExtras("containerExtra", "container", t.ContainerExtra, posture.KubernetesContainerExtra)...)
}

// info starts the docInfo of a workload kind: the kind's apiVersion and name rule, and
// what the cross-document pass of walk reads (the config Secret, its keys and the identity).
func (t Template) info(kind templateKind, apiVersion string, rule nameRule, m Meta) docInfo {
	d := typed(string(kind), rule, scopeNamespaced, m)
	d.apiVersion = apiVersion
	data, _ := configData(t.Spec.Configs)
	d.wl = &workloadRef{configSecret: t.ConfigSecret, keys: sortedKeys(data), identity: t.Spec.Identity}
	return d
}

// pairs returns the entries of a map written as data keys, sorted by key.
func pairs(m map[string]string) []writer.Entry {
	es := make([]writer.Entry, 0, len(m))
	for _, k := range sortedKeys(m) {
		es = append(es, writer.DataKV(k, writer.Str(m[k])))
	}
	return es
}

// selectorEntry is `selector: matchLabels:` over the pairs.
func selectorEntry(sel map[string]string) writer.Entry {
	return writer.KV("selector", writer.Map(writer.KV("matchLabels", writer.Map(pairs(sel)...))))
}

// templateNode is the `template:` of a controller or a Job: the pod labels (the selector
// pairs in sorted order, then Spec.Labels) when there are any, and the pod spec.
func (t Template) templateNode(kind templateKind, selector map[string]string) writer.Node {
	labels := pairs(selector)
	for _, l := range t.Spec.Labels {
		labels = append(labels, writer.DataKV(l.Key, writer.Str(l.Value)))
	}
	var es []writer.Entry
	if len(labels) > 0 {
		es = append(es, writer.KV("metadata", writer.Map(writer.KV("labels", writer.Map(labels...)))))
	}
	return writer.Map(append(es, writer.KV("spec", writer.Map(t.podEntries(kind)...)))...)
}

// podEntries returns the lines of the pod spec in the order of the pod table.
func (t Template) podEntries(kind templateKind) []writer.Entry {
	es := []writer.Entry{writer.KV("automountServiceAccountToken", writer.Bool(false))}
	if (kind.batch() || kind == kindPod) && t.Spec.Restart != "" {
		es = append(es, writer.KV("restartPolicy", writer.Word([]string{"Always", "OnFailure", "Never"}, t.Spec.Restart)))
	}
	p := t.Placement
	if len(p.ImagePullSecrets) > 0 {
		items := make([]writer.Node, len(p.ImagePullSecrets))
		for i, n := range p.ImagePullSecrets {
			items[i] = writer.Map(writer.KV("name", writer.Str(n)))
		}
		es = append(es, writer.KV("imagePullSecrets", writer.Seq(items...)))
	}
	if len(t.Spec.ExtraHosts) > 0 {
		// Spec.Check refused host-gateway and gave every entry one host name at least.
		items := make([]writer.Node, len(t.Spec.ExtraHosts))
		for i, h := range t.Spec.ExtraHosts {
			names := make([]writer.Node, len(h.Hostnames))
			for j, n := range h.Hostnames {
				names[j] = writer.Str(n)
			}
			items[i] = writer.Map(writer.KV("ip", writer.Str(h.IP)), writer.KV("hostnames", writer.Seq(names...)))
		}
		es = append(es, writer.KV("hostAliases", writer.Seq(items...)))
	}
	if len(p.NodeSelector) > 0 {
		es = append(es, writer.KV("nodeSelector", writer.Map(pairs(p.NodeSelector)...)))
	}
	if len(p.Tolerations) > 0 {
		items := make([]writer.Node, len(p.Tolerations))
		for i, tol := range p.Tolerations {
			items[i] = tolerationNode(tol)
		}
		es = append(es, writer.KV("tolerations", writer.Seq(items...)))
	}
	if p.Affinity != nil {
		es = append(es, writer.KV("affinity", p.Affinity))
	}
	var sec []writer.Entry
	if p.RunAs.Stated() {
		sec = append(sec, writer.KV("runAsUser", writer.Int(int64(p.RunAs.UID()))),
			writer.KV("fsGroup", writer.Int(int64(p.RunAs.GID()))))
	}
	sec = append(sec, writer.KV("seccompProfile", writer.Map(writer.KV("type", writeWord("RuntimeDefault")))))
	es = append(es, writer.KV("securityContext", writer.Map(sec...)))
	if len(t.Init) > 0 {
		items := make([]writer.Node, len(t.Init))
		for i, in := range t.Init {
			items[i] = initNode(in)
		}
		es = append(es, writer.KV("initContainers", writer.Seq(items...)))
	}
	es = append(es, writer.KV("containers", writer.Seq(t.containerNode())))
	if vs := t.volumeNodes(); len(vs) > 0 {
		es = append(es, writer.KV("volumes", writer.Seq(vs...)))
	}
	return append(es, extraEntries(t.Extra)...)
}

// tolerationNode writes the fields a toleration sets, in the API's order; the operator is
// always stated.
func tolerationNode(t Toleration) writer.Node {
	var es []writer.Entry
	if t.Key != "" {
		es = append(es, writer.KV("key", writer.Str(t.Key)))
	}
	op := t.Operator
	if op == "" {
		op = "Equal"
	}
	es = append(es, writer.KV("operator", writer.Word([]string{"Equal", "Exists"}, op)))
	if t.Value != "" {
		es = append(es, writer.KV("value", writer.Str(t.Value)))
	}
	if t.Effect != "" {
		es = append(es, writer.KV("effect", writer.Word([]string{"NoSchedule", "PreferNoSchedule", "NoExecute"}, t.Effect)))
	}
	if t.Seconds != nil {
		es = append(es, writer.KV("tolerationSeconds", writer.Int(*t.Seconds)))
	}
	return writer.Map(es...)
}

// containerHead returns the first lines of a container: the name, the image and, when
// set, the pull policy (K1).
func containerHead(s workload.Spec) []writer.Entry {
	es := []writer.Entry{writer.KV("name", writer.Str(s.Name)), writer.KV("image", writer.Str(s.Image.String()))}
	if s.PullPolicy != "" {
		es = append(es, writer.KV("imagePullPolicy", writer.Word([]string{"Always", "IfNotPresent", "Never"}, s.PullPolicy)))
	}
	return es
}

// securityNode is a container's securityContext: the posture lines, then
// readOnlyRootFilesystem for a read-only root and the identity lines for a stated user
// (settled point 11). A stated 0:0 writes the root lines and no runAsNonRoot.
func securityNode(s workload.Spec) writer.Node {
	es := []writer.Entry{
		writer.KV("allowPrivilegeEscalation", writer.Bool(false)),
		writer.KV("privileged", writer.Bool(false)),
		writer.KV("capabilities", writer.Map(writer.KV("drop", writer.Seq(writeWord("ALL"))))),
	}
	if s.Root == workload.RootReadOnly {
		es = append(es, writer.KV("readOnlyRootFilesystem", writer.Bool(true)))
	}
	if s.RunAs.Stated() {
		es = append(es, writer.KV("runAsUser", writer.Int(int64(s.RunAs.UID()))),
			writer.KV("runAsGroup", writer.Int(int64(s.RunAs.GID()))))
		if s.RunAs.UID() != 0 {
			es = append(es, writer.KV("runAsNonRoot", writer.Bool(true)))
		}
	}
	return writer.Map(es...)
}

// envEntry is the `env:` list: TZ first when a time zone is set, then Env, each value
// written with '$' doubled (K13). It reports false when there is nothing to write.
func envEntry(s workload.Spec) (writer.Entry, bool) {
	var items []writer.Node
	add := func(name, value string) {
		items = append(items, writer.Map(writer.KV("name", writer.Str(name)), writer.KV("value", writer.StrDollar(value))))
	}
	if s.Timezone != "" {
		add("TZ", s.Timezone)
	}
	for _, e := range s.Env {
		add(e.Name, e.Value)
	}
	if len(items) == 0 {
		return writer.Entry{}, false
	}
	return writer.KV("env", writer.Seq(items...)), true
}

// mountNode is one mount of a pod volume, read-only unless Writable.
func mountNode(m VolumeMount) writer.Node {
	es := []writer.Entry{writer.KV("name", writer.Str(m.Volume)), writer.KV("mountPath", writer.Str(m.Path))}
	if !m.Writable {
		es = append(es, writer.KV("readOnly", writer.Bool(true)))
	}
	return writer.Map(es...)
}

// initNode is an init container: positions 1 to 5, 7 and 8 of the container table.
func initNode(in Init) writer.Node {
	es := containerHead(in.Spec)
	if len(in.Command) > 0 {
		items := make([]writer.Node, len(in.Command))
		for i, tok := range in.Command {
			items[i] = writer.StrDollar(tok)
		}
		es = append(es, writer.KV("command", writer.Seq(items...)))
	}
	es = append(es, writer.KV("securityContext", securityNode(in.Spec)))
	if e, ok := envEntry(in.Spec); ok {
		es = append(es, e)
	}
	if len(in.Mounts) > 0 {
		items := make([]writer.Node, len(in.Mounts))
		for i, m := range in.Mounts {
			items[i] = mountNode(m)
		}
		es = append(es, writer.KV("volumeMounts", writer.Seq(items...)))
	}
	return writer.Map(es...)
}

// containerNode is the one container of the pod: the positions of the container table.
func (t Template) containerNode() writer.Node {
	s := t.Spec
	es := containerHead(s)
	es = append(es, writer.KV("securityContext", securityNode(s)))
	if len(s.Ports) > 0 {
		items := make([]writer.Node, len(s.Ports))
		for i, p := range s.Ports {
			n, _ := strconv.Atoi(p.Container)
			var port []writer.Entry
			if p.Name != "" {
				port = append(port, writer.KV("name", writer.Str(p.Name)))
			}
			port = append(port, writer.KV("containerPort", writer.Int(int64(n))))
			if p.Protocol != "" {
				port = append(port, writer.KV("protocol", writer.Word([]string{"TCP", "UDP"}, strings.ToUpper(p.Protocol))))
			}
			items[i] = writer.Map(port...)
		}
		es = append(es, writer.KV("ports", writer.Seq(items...)))
	}
	if e, ok := envEntry(s); ok {
		es = append(es, e)
	}
	var mounts []writer.Node
	for _, v := range secretVolumes(s.Secrets) {
		mounts = append(mounts, writer.Map(writer.KV("name", writer.Str(v.name)), writer.KV("mountPath", writer.Str(v.dir)),
			writer.KV("readOnly", writer.Bool(true))))
	}
	for _, c := range s.Configs {
		mounts = append(mounts, writer.Map(writer.KV("name", writer.Str(t.ConfigVolume)),
			writer.KV("mountPath", writer.Str(c.Target)), writer.KV("subPath", writer.Str(configKeyOf(c))),
			writer.KV("readOnly", writer.Bool(true))))
	}
	for _, m := range t.Mounts {
		mounts = append(mounts, mountNode(m))
	}
	if len(mounts) > 0 {
		es = append(es, writer.KV("volumeMounts", writer.Seq(mounts...)))
	}
	if p := t.Liveness; p != nil {
		probe := []writer.Entry{writer.KV("tcpSocket", writer.Map(writer.KV("port", writer.Int(int64(p.Port)))))}
		if p.InitialDelaySeconds > 0 {
			probe = append(probe, writer.KV("initialDelaySeconds", writer.Int(int64(p.InitialDelaySeconds))))
		}
		probe = append(probe, writer.KV("periodSeconds", writer.Int(int64(p.PeriodSeconds))))
		es = append(es, writer.KV("livenessProbe", writer.Map(probe...)))
	}
	if h := s.Health; h != nil {
		cmd := make([]writer.Node, len(h.Test))
		for i, tok := range h.Test {
			cmd[i] = writer.StrDollar(tok)
		}
		probe := []writer.Entry{writer.KV("exec", writer.Map(writer.KV("command", writer.Seq(cmd...))))}
		if t.ReadinessInitialDelaySeconds > 0 {
			probe = append(probe, writer.KV("initialDelaySeconds", writer.Int(int64(t.ReadinessInitialDelaySeconds))))
		}
		probe = append(probe,
			writer.KV("periodSeconds", writer.Int(int64(h.Interval/time.Second))),
			writer.KV("timeoutSeconds", writer.Int(int64(h.Timeout/time.Second))),
			writer.KV("failureThreshold", writer.Int(int64(h.Retries))),
		)
		es = append(es, writer.KV("readinessProbe", writer.Map(probe...)))
	}
	if s.CPU != "" || s.Memory != "" {
		var quantities []writer.Entry
		if s.CPU != "" {
			quantities = append(quantities, writer.KV("cpu", writer.Str(s.CPU)))
		}
		if s.Memory != "" {
			quantities = append(quantities, writer.KV("memory", writer.Str(s.Memory)))
		}
		es = append(es, writer.KV("resources", writer.Map(
			writer.KV("requests", writer.Map(quantities...)),
			writer.KV("limits", writer.Map(quantities...)),
		)))
	}
	return writer.Map(append(es, extraEntries(t.ContainerExtra)...)...)
}

// volumeNodes returns the pod's volumes: the config Secret volume, the Secret volumes in
// first-appearance order, then Placement.Volumes in order.
func (t Template) volumeNodes() []writer.Node {
	var vs []writer.Node
	if len(t.Spec.Configs) > 0 {
		vs = append(vs, writer.Map(writer.KV("name", writer.Str(t.ConfigVolume)),
			writer.KV("secret", writer.Map(
				writer.KV("secretName", writer.Str(t.ConfigSecret)),
				writer.KV("defaultMode", writer.Word([]string{"0400"}, "0400"))))))
	}
	for _, v := range secretVolumes(t.Spec.Secrets) {
		sources := make([]writer.Node, len(v.sources))
		for i, src := range v.sources {
			items := make([]writer.Node, len(src.items))
			for j, it := range src.items {
				items[j] = writer.Map(writer.KV("key", writer.Str(it.key)), writer.KV("path", writer.Str(it.file)))
			}
			sources[i] = writer.Map(writer.KV("secret", writer.Map(writer.KV("name", writer.Str(src.name)),
				writer.KV("items", writer.Seq(items...)))))
		}
		vs = append(vs, writer.Map(writer.KV("name", writer.Str(v.name)), writer.KV("projected", writer.Map(
			writer.KV("defaultMode", writer.Word([]string{"0400"}, "0400")),
			writer.KV("sources", writer.Seq(sources...)),
		))))
	}
	for _, v := range t.Placement.Volumes {
		if v.Claim != "" {
			vs = append(vs, writer.Map(writer.KV("name", writer.Str(v.Name)),
				writer.KV("persistentVolumeClaim", writer.Map(writer.KV("claimName", writer.Str(v.Claim))))))
			continue
		}
		vs = append(vs, writer.Map(writer.KV("name", writer.Str(v.Name)), writer.KV("emptyDir", writer.EmptyMap())))
	}
	return vs
}
