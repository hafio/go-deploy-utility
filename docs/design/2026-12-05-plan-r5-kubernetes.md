# Plan R5: the Kubernetes renderer

Approved by the owner 2026-12-05 with the answers to open points 1 to 4 below, and with R5b and R5c
folded into one part (see the next paragraph). Drafted and reviewed the same day (corrections marked
"review"). R5a shipped as `8275bd4` (2026-12-05, coverage 99.8%); the R5b text was checked
against it in "R5b settled at its go-ahead" below. R5b passed its gates on 2026-12-06 (coverage
99.9%). R5 is the
fifth build step of the rendering work (design note 2026-11-15, sections 8 to 11, where 11 wins;
consolidation draft [2026-11-17-container-description.md](2026-11-17-container-description.md),
sections 2, 3, 3.1, 4 (the K column), 5.1, 5.4, 5.5, 6, 7.3, 7.6, 8.1 and 8.2; surface review
questions K1 to K18, N36, N37, N58 and N59). It adds the `containerart/kubernetes` package: the
documents both tools write, the seven workload kinds (Deployment, StatefulSet, ReplicaSet,
DaemonSet, Job, CronJob, Pod) that take a `workload.Spec` through one pod builder, the Kubernetes
hardening lines and deny lists, the ownership labels and annotations, and the Kubernetes checks of
`artifacttest`. It changes no tool and no tag. The plan follows R1
([plan](2026-11-17-plan-r1-workload-checks.md)), R2 ([plan](2026-11-27-plan-r2-writer.md)), R3
([plan](2026-11-28-plan-r3-spec-compose.md)) and R4 ([plan](2026-12-05-plan-r4-quadlet.md)), and
reuses the shapes of `compose.File.Render` and `quadlet.Unit.Render`.

Split in three, each part its own review, its own gate and its own go-ahead, the way R3 split into
R3a and R3b (revised after the owner's answer to open 1, which types all seven workload kinds):

| Part | Holds | New exported names | New test files | Goldens |
| --- | --- | --- | --- | --- |
| R5a, the documents | `Manifest` (`Render`, `Refs`, `Objects`), `Meta`, `Annotation`, `Object`, `Namespace`, `Secret`, `TLSSecret`, `RegistrySecret`, `DockerHubKey`, `ConfigMap`, `PersistentVolume`, `PersistentVolumeClaim`, `Service`, `Custom`, `Raw`, `ObjectLimit`, the `Doc` interface; `workload.ValidDNSSubdomain`, `workload.ValidDataKey`; `artifacttest.CheckKubernetesOwnership` and its `Assert`; the link-time variable | 23 | 9 in `kubernetes` (plus 3 edited) | 6 |
| R5b, Deployment and the pod builder | `Template`, `Placement`, `Init`, `Toleration`, `TCPProbe`, `Volume`, `VolumeMount`, `Setting`, `Deployment`; the posture constants and pod and container deny lists in `internal/posture`; `workload.ValidKubeCPU`, `workload.CheckContainerPath` and the Kubernetes cross-field checks of `Spec.Check`; `artifacttest.CheckKubernetesPosture`, its `Assert`, and `KubernetesWidening` | 22 | 8 in `kubernetes` (plus 4 edited) | 4 |
| R5c, the six other kinds | `StatefulSet`, `ClaimTemplate`, `ReplicaSet`, `DaemonSet`, `Job`, `CronJob`, `Pod`, each a wrapper of R5b's pod builder with its own body, restart rule and probe rule | 7 | 4 in `kubernetes` (plus 2 edited) | 6 |

R3 was about 70 new names, 20 test files and 6 goldens; R3b alone was about 35 names, the largest
review so far; R4 was 5 names and 6 goldens. With all seven kinds R5 is 52 names and 16 goldens, so
one review would be half again as large as R3b. R5b with the six kinds folded in would be 29 names,
12 test files and 10 goldens, still near R3b with six goldens no tool can be compared with, so the
plan splits them: R5b ends with a pod builder
whose only users are Deployment's tests and goldens, and R5c adds six thin wrappers plus the
branches they need (a restart line, a selector-less template, a probe refusal), each with its test
in the same part so no branch is written without one. R5a has no dependency on R5b (a document
needs no container); R5b needs R5a's `Manifest`, `Meta` and ownership stamping; R5c needs R5b. The
order of work inside each part is in "Order of work" below. If the owner prefers one review for R5b
and R5c, they fold into one part of 29 names and 10 goldens, and nothing else changes.

Executor: Sonnet agents launched by this session. This session reviews the diff. The owner runs
every gate.

## Why this step fifth

R3 shipped `Spec` and the compose renderer, R4 the quadlet renderer. Kubernetes is the third sink
and the first with documents that hold no container: Secrets, a ConfigMap, a Namespace, volumes, a
Service, B's custom resource and its vendor bundle. Both tools write Kubernetes today (A
`internal/deploy/deploy.go`, B `internal/k8s` and `internal/render`), so the renderer can be
compared line by line with what they produce, as compose and quadlet were. It is also the step that
makes four rulings real that nothing has yet exercised: the ownership labels on every object
(gdu 1), the lib annotation stamped at link time (ruling 10), data-only Secrets (K2) and name-only
references for a remove (K3).

Points the R2 to R4 reviews corrected, applied here: every claim about shipped code, a list or a
test is checked against the code and quoted where it matters; a test row names what it asserts.
This plan found eleven places where the shipped code and the draft disagree; they are in
"Conflicts between sources" and "Found in the shipped code" below.

## Owner's open points

Owner's answers (2026-12-05): **open 1, option B** -- R5 types all seven workload kinds
(Deployment, StatefulSet, ReplicaSet, DaemonSet, Job, CronJob, Pod) as wrappers of one pod builder;
the eleven other kinds of K6 still wait. The plan is revised for it (R5b and the new R5c, settled
points 20 to 27). **Open 2, option A** -- `StartPeriod` writes nothing on Kubernetes. **Open 3** -- a
`StatefulSet` takes `ServiceName` and `ClaimTemplates`, both optional (owner: "service name +
claim but should be optional"). **Open 4, option A** -- the safe-run fields. **Split** -- the owner
folded R5b and R5c into one part, R5b (29 names, 10 goldens): wherever this plan says R5c, read R5b;
the order is R5a, then R5b, each built, reviewed and gated on its own.

Four points, the first two answered, each with options and a recommendation. Everything else is a
build note, decided in "Settled at drafting" and marked so.

1. **The cut: which kinds R5 builds.** K6 (owner, 2026-11-17) says M types every workload kind
   (Deployment, StatefulSet, ReplicaSet, DaemonSet, Job, CronJob, Pod) and eleven more (Ingress,
   NetworkPolicy, PodDisruptionBudget, HorizontalPodAutoscaler, ServiceAccount, Role,
   RoleBinding, ResourceQuota, LimitRange, PriorityClass, StorageClass), "overriding K18 for these
   kinds", and leaves the build order to the plan. K18 says build nothing ahead of need. What the
   two tools write today, from the code:

   | Kind | A | B | Home |
   | --- | --- | --- | --- |
   | Namespace | A:deploy.go:347-354 (`kube.NamespaceManifest`) | B:prep.go:108, :403 | `Namespace` |
   | Secret, Opaque | credentials (A:deploy.go:376-386, `stringData`), stores (:391-401) | admin, additional users (B:secrets.go:93, :139) | `Secret` |
   | Secret, TLS | none | B:secrets.go:168-198, annotation `solace-util.sha256` (:188) | `TLSSecret` |
   | Secret, registry | image pull (A:deploy.go:408-419) | broker pull and `regcred` (B:secrets.go:249-296) | `RegistrySecret` |
   | ConfigMap | A:deploy.go:495-527 | none | `ConfigMap` |
   | PersistentVolume, PVC | A:deploy.go:424-474, libs only | none | `PersistentVolume`, `PersistentVolumeClaim` |
   | Deployment | A:deploy.go:530-773 | none (the operator makes it) | `Deployment` |
   | Service | A:deploy.go:775-790 | none (the operator makes it) | `Service` |
   | StatefulSet, ReplicaSet, DaemonSet, Job, CronJob, Pod | none | none (the operator makes B's StatefulSets) | `StatefulSet`, `ReplicaSet`, `DaemonSet`, `Job`, `CronJob`, `Pod` (owner's answer B: built for the kind) |
   | custom resource | none | `PubSubPlusEventBroker`, B:render.go:70-226 | `Custom` |
   | vendor bundle | none | operator bundle, eight kinds (B:operator.go:153-157) | `Raw` |

   Options:
   - A: build the ten rows above, no more. `Custom` refuses the names of every kind K6 types, built
     or not, so nobody writes a Deployment around the hardening lines (K6's guarantee needs the
     name list, not the builder). StatefulSet, ReplicaSet, DaemonSet, Job, CronJob, Pod and the
     eleven others each get their own later step, which removes the name from the "refused, not yet
     built" list and adds its builder; a third tool that needs one waits for that step.
   - B: type the seven workload kinds in R5 (one pod builder, seven document wrappers). About 9
     more names and 3 more test files for kinds no tool writes, and each one needs a golden no tool
     can be compared with.

   Recommendation: A. Reason: K18 and "a package exists only when both tools use it" cover the kinds
   nobody writes, and the K6 guarantee is kept by the refusal list. R5b's pod builder is shaped so
   a later kind is a wrapper around it (settled point 14).

   Answer (owner): B. The seven workload kinds are built in R5, the eleven others of K6 still wait
   and `Custom` keeps refusing their names. No tool writes a StatefulSet, ReplicaSet, DaemonSet, Job,
   CronJob or Pod, so each of their goldens is built for the kind from the Kubernetes API reference
   and the Deployment golden, not compared with a tool's output; the R5c split is the plan's answer
   to the extra size.
2. **The readiness probe's start period.** P3 (owner, 2026-11-27) maps `Spec.Health` to the
   Kubernetes readiness probe: "period = interval, timeoutSeconds = timeout, stated since
   Kubernetes defaults it to 1s, failureThreshold = retries". It says nothing about
   `Health.StartPeriod`, which A and B set to 60s everywhere else and which a readiness probe has no
   field for (`startupProbe` is a different probe that M does not write). A writes
   `initialDelaySeconds: 15` today (A:deploy.go:698-709). Options:
   - A: write nothing for `StartPeriod` on Kubernetes, and say so in the `Template` doc. A
     readiness probe that fails early only keeps the pod out of the Service; it restarts nothing,
     so there is no failure to grace.
   - B: write `initialDelaySeconds: <n>` when `StartPeriod` is above 0 (60 for A's new timing),
     which delays the first probe and so every rollout by that long.

   Recommendation: A. The one line that changes in A's golden is the loss of
   `initialDelaySeconds: 15`.

   Answer (owner): A. It holds for every kind that writes a readiness probe (settled point 22).
3. **StatefulSet storage and its governing Service** (new; raised by typing the seven kinds). A
   StatefulSet exists for stable identity and per-replica storage. Its API (apps/v1
   `StatefulSetSpec`) requires `serviceName` (the governing Service the pods' DNS names hang under)
   and takes `volumeClaimTemplates`, one claim per replica per template. `Placement.Volumes` can name
   only a claim made beforehand, which every replica would share, so it cannot give each replica its
   own storage. M's `Service` writes no `clusterIP: None`. Options:
   - A: `StatefulSet` takes `ServiceName` (required) and `ClaimTemplates []ClaimTemplate{Name,
     Storage, StorageClass string}`: written as `volumeClaimTemplates` with `accessModes:
     - ReadWriteOnce` stated by M (the same kind of constant as the PV's `ReadWriteMany`),
     `storageClassName` only when set, and a template name usable in `Mounts` like a volume. The
     governing Service stays the tool's own; a headless Service is not built (it needs a
     `clusterIP: None` field on `Service`, nothing asks for one).
   - B: `ServiceName` only, no claim templates; a StatefulSet's storage is the tool's problem.

   Recommendation: A. Reason: a StatefulSet without claim templates is a Deployment with ordinal
   names, so B types the kind without the part that makes it one; A is about 25 lines and 5 test
   rows.

   Answer (owner): A, with both fields optional. An empty `ServiceName` writes no `serviceName`
   line and an empty `ClaimTemplates` writes no `volumeClaimTemplates`. The executor checks the
   apps/v1 reference at the release `posture.KubernetesCheckedAgainst` names: if `serviceName` is
   required there, it reports that to this session before building the field, rather than refusing
   an empty one on its own (the owner's answer stands until the owner changes it).
4. **Run policy of a Job and a CronJob** (new). A Job (batch/v1 `JobSpec`) retries a failed pod
   `backoffLimit` times (API default 6) and keeps a finished Job and its pods until someone deletes
   them unless `ttlSecondsAfterFinished` is set; a CronJob (`CronJobSpec`) needs `schedule`, and
   `concurrencyPolicy` defaults to `Allow`, which lets runs overlap. The pod and container extras
   cannot reach these fields (they are above the pod). Options:
   - A: build the fields a safe run needs, each written only when set: Job `BackoffLimit *int` and
     `TTLSecondsAfterFinished *int`; CronJob `Schedule` (required), `ConcurrencyPolicy` (`Allow`,
     `Forbid` or `Replace`) and the same two for its `jobTemplate`. A stated `0` is a value
     (`backoffLimit: 0` means no retry), hence the pointers. Nothing else of the Job or CronJob spec
     (`completions`, `parallelism`, `activeDeadlineSeconds`, `suspend`, history limits,
     `startingDeadlineSeconds`, `timeZone`) is built: K18.
   - B: only what the API requires (`schedule`); every other field keeps the cluster's default, and a
     tool that needs one adds it in a later step.

   Recommendation: A. Reason: the two defaults A leaves to the cluster (six retries; finished pods
   kept for ever) are the ones a first Job user trips on, and a tool cannot set them any other way;
   the cost is two pointer fields and a closed word list. B is acceptable if the owner wants nothing
   ahead of a tool's need, since no tool writes a Job.

   Answer (owner): A.

## Settled at drafting (build notes, no owner decision)

The R3b plan listed the points a renderer plan must decide up front. The Kubernetes answers:

1. **`Manifest.Render` sequence.** Checks, in order and collecting every problem: `Owner` with
   `Identity.Check(SinkKubernetes)`; each document in the given order through its own check (a nil
   document is a problem); the cross-document rule (two documents of one kind, namespace and name
   are refused, naming both by index); then, only when nothing was found, each document is built
   as a `writer` tree and written with `writer.Marshal(..., writer.Kubernetes)` and the results
   joined with `writer.Join`. A `Marshal` error at that stage goes through the same prefixing
   helper, so a spec value is never reported twice and no branch is left that a test cannot reach
   (the R3b rule). A manifest with no document is refused. `Render` returns nil with an error,
   never a partial stream.
2. **Message prefix and wrapping.** Every problem reads `kubernetes: KIND "NAME": ...`, or
   `kubernetes: KIND: ...` when the name failed its check (the name is not shown), `kubernetes:
   owner: ...` for the identity and `kubernetes: docs[N]: ...` for a nil document. It wraps its
   cause with `%w`, so `errors.As` reaches `*workload.FieldError` and `*writer.Error`. A problem of
   an extra reads `extra[N]: ...` (pod) or `containerExtra[N]: ...`; of an init container,
   `init[N].` is put in front of the `FieldError` field with `At`. A denied key is echoed only when
   it is on the deny list, else `(the key is not shown)`. No message holds free text (S8): not a
   Secret value, a registry login, ConfigMap or Raw text, an environment value, a label or
   annotation value, the image reference, an extra, or a custom-body scalar.
3. **Extras.** `Setting{Key string, Value writer.Node}`, as compose: checked in this order: empty
   key, the deny list (`posture.KubernetesPodExtra` or `KubernetesContainerExtra`, exact
   case-sensitive match, since Kubernetes keys are case sensitive), a repeated key in the same list,
   then the writer's verdict by scratch-marshalling `writer.Map(writer.KV(key, value))` with
   `writer.Kubernetes`. An `Interp` node needs no check of its own: the writer already refuses it
   on this dialect (yaml.go:195-196). Pod extras are written last in the pod spec,
   container extras last in the container; there are no init-container extras.
4. **A zero value writes nothing**, except where a ruling states a word: `Restart` per kind
   (settled point 21: the Always-only kinds write no line, a Job and a CronJob refuse an empty word,
   a Pod writes a stated word and nothing for an empty one); `Root` has no default, so
   unset is refused, read-only writes `readOnlyRootFilesystem: true` and writable writes nothing
   (ruling 9); `Replicas` has no default (below 1 is refused); `PullPolicy` empty writes no line
   (K1); a zero `RunAs` writes no identity line, in the container or in the pod; `CPU` and
   `Memory` empty write no `resources:`. M states by constant: `automountServiceAccountToken:
   false`, the container and pod posture, `defaultMode: 0400`, `readOnly: true` on every mount,
   the PV reclaim policy `Retain`, and the claim access mode `ReadWriteMany` with the NFS volume
   `readOnly: true` (A:deploy.go:435-443; K17: NFS only).
5. **Metadata** is written in the order name, namespace, labels, annotations for every kind
   (the "no decision needed" list under K18). A cluster-wide kind (Namespace, PersistentVolume)
   writes no namespace line.
6. **Quoting.** Every text value a tool supplies is quoted (ruling 9): names, namespaces, keys,
   env names and values, selector and label values, paths, quantities. Words M owns are bare:
   `apiVersion`, `kind`, `type: Opaque`, `RuntimeDefault`, `Retain`, `ReadWriteMany`, `TCP`,
   written with `writer.Word` over a closed list. Numbers are bare numbers (`replicas`,
   `containerPort`, `port`, `targetPort`, probe seconds, `runAsUser`). `defaultMode: 0400` is the
   one octal literal, written as `writer.Word([]string{"0400"}, "0400")` (K14), so it needs no new
   writer node. Env values, exec-probe commands and an init container's `command` go through
   `writer.StrDollar` (K13); every other text value through `writer.Str`, which leaves `$` alone on
   this dialect (node.go:81-86).
7. **Name rules per kind** (the "no decision needed" list): a Namespace name is a DNS label, a
   Service name a letter-first DNS label, everything else a DNS subdomain. `workload.ValidDNSLabel`
   exists (names.go:13); R5a adds `ValidDNSSubdomain` (N59) and exports `ValidDataKey`, which
   `files.go:138` holds privately as `validDataKey`. The renames touch three call sites.
8. **Health to readiness** (P3): `exec: command:` is the `Test` argv as a block list of
   `StrDollar` items, `periodSeconds` = `Interval`, `timeoutSeconds` = `Timeout`,
   `failureThreshold` = `Retries`, each in whole seconds, and no `initialDelaySeconds` (open 2).
   A nil `Health` writes no readiness probe. The draft's second field `Deployment.Readiness` is not
   built: no tool has a readiness that is not its `Health` (K18); the draft's check that the two are
   not both set therefore has no case and is not written. Liveness is the tool's own and stays a
   field: `TCPProbe{Port, InitialDelaySeconds, PeriodSeconds}` (A:deploy.go:682-686; HTTP probes
   wait for a tool that needs one, K18). A `$` in a probe token is doubled.
9. **Secret mount layout.** All Secrets that name one `Volume` are one `projected` volume
   (`workload.Secret` doc, files.go:60) with `defaultMode: 0400`, one `secret:` source per distinct
   Secret name in first-appearance order, each with its items (`key` from `Secret.Key`, `path` the
   basename of `Target`); the volume is mounted once, `readOnly: true`, at the directory the
   Targets share. This is A's stores volume today (A:deploy.go:722-745) and is A's credentials
   volume with items listed, which P2's removal asks for ("every Secret mount lists its keys").
   Consequences, checked at load (settled point 18): the Targets of one Volume share one parent directory
   and have distinct basenames. The doc says a directory mount hides what the image holds at that
   path, so a tool gives secrets a directory of their own, as A does.
10. **Config mount layout.** One ConfigMap per workload, named by `Template.ConfigMap`,
    volume `Template.ConfigVolume`, written by `ConfigMap{Meta, Configs}` from the same
    `[]workload.Config` the Deployment holds. Each Config is one data key (`Config.Key`, else the
    basename of `Target`), mounted by `subPath` at its `Target`, `readOnly: true`, as A does
    (A:deploy.go:639-678). `Config.Name` is checked (it is a unique name on every sink) and not
    written. The ConfigMap name and volume name are required when `Configs` is not empty and
    refused when it is. It is a field of `Template`, so every kind has it. In R5b `Manifest.Render`
    also refuses a workload whose `ConfigMap` names no `ConfigMap` document of the same namespace in the manifest, or whose config data keys differ
    from that document's, so a mount cannot name a key the map lacks (review).
11. **Pod identity** (P11): container `securityContext` carries `runAsUser`, `runAsGroup` and, for
    a stated uid other than 0, `runAsNonRoot: true`; `Placement.RunAs` (a `workload.RunAs` built with
    `RunAsIDs(uid, fsGroup)`) writes the pod `runAsUser` and `fsGroup`. A stated `0:0` writes the
    root lines and no `runAsNonRoot`. B's refusal of a stated 0 stays in B.
12. **One Service port.** `Service{Meta, Type, Selector, Port workload.Port}`: `port` is `Host`,
    `targetPort` is `Container`, no name line, `protocol` only when stated. A has one Service port
    (A:deploy.go:785-788); a second port needs a name rule (Kubernetes requires names when there
    are several) that nobody has asked for (K18). `Port.Check` allows a host different from the
    container here, and refuses a bind address and a range.
13. **Tests are an external package** `kubernetes_test`, since `artifacttest` imports `kubernetes`
    (an internal test file cannot import it: cycle).
14. **The pod builder and its wrappers** (revised for open 1, answer B): `Template` (below) holds
    everything a pod needs, and one private `podNode(kind, owner, t Template)` builds the pod
    `spec` from private `podSpecNode` and `containerNode`, the same for all seven kinds. A kind is
    a struct of `Meta`, its own fields and a `Template`, and a private function that writes the
    lines around the pod (settled points 20 to 27). R5b writes the builder with Deployment as its
    one user and the kind switch with one case; R5c adds six cases, each with its test.
15. **`flatten`** is copied into `kubernetes` (eight lines), for the reason given in R4 settled
    point 12.
16. **No `Join` is added**: `writer.Join` exists (yaml.go:42) and does what draft 5.1 asks of
    it (one `---` between documents, empty ones dropped, a final newline).
17. **Coverage floor 99.8%**, the R5a total recorded in `docs/test.md` ("Coverage"; R4 was the
    same).
18. **The Kubernetes cross-field rules live in `workload`** (drafted as an open point; review: the
    owner answered the same question for quadlet on 2026-12-05, putting the target and name rules in
    `Spec.Check`, and S10 asks every value rule to be a check the tool calls at load).
    `Spec.Check(SinkKubernetes)` refuses today only a published host port that differs from the
    container port (spec.go:211). Its Kubernetes branch gains, in one private function: a
    container port with a bind address or a range (`containerPort` is one number); two Configs that
    write one ConfigMap key (the key or the basename of the target); the Secrets of one `Volume`
    that do not share one directory or whose target basenames collide (settled point 9); a Secret
    volume directory equal to a Config target or to another volume's directory. A path used twice
    against `Template.Mounts`, which `Spec` does not hold, is checked by `Template`. About 40
    lines and 6 test rows in `spec_test.go`; nothing exported is added.
19. **What an init container writes and refuses** (review). A's one init container
    (A:deploy.go:591-605) has a name, an image, a `sh -c` command, a writable mount of the libs
    volume and the container posture. `Init` writes container positions 1 to 5, 7 and 8: `name`,
    `image`, `imagePullPolicy`, `command` (when set), `securityContext` (the posture,
    `readOnlyRootFilesystem` and the identity lines as for the main container), `env`, and
    `volumeMounts` from `Init.Mounts` only, each naming a `Placement.Volumes` entry. Each `Init.Spec`
    field with no init form is refused at `init[N].<field>`, never ignored: `ports`, `health` (the
    API refuses a readiness probe on an init container), `labels` (pod template labels are the
    Deployment's), `restart` (on an init container it makes a sidecar), `secrets` and `configs` (an
    init container mounts only through `Init.Mounts` in this step) and `memory` (A's init has no
    resources; K18). `Init.Spec.Identity` must be zero: the Deployment checks each init `Spec` with
    its own `Spec.Identity`, so a tool states the identity once. Init containers are in every
    kind's pod (core/v1 `PodSpec.initContainers`). Container names are unique across
    the init containers and the main one, as the API requires.
20. **`Template` and the seven kinds** (open 1, answer B). `Template` is the pod every kind
    shares: `Spec workload.Spec`, `Init []Init`, `ConfigMap`, `ConfigVolume string`, `CPU string`,
    `Placement Placement`, `Liveness *TCPProbe`, `Mounts []VolumeMount`, `Extra []Setting` (pod) and
    `ContainerExtra []Setting`. Each kind is `Meta Meta`, its own fields and `Template Template`:

    | Kind (API group) | Own fields | Checks |
    | --- | --- | --- |
    | `Deployment` (apps/v1) | `Replicas int`, `Selector map[string]string` | replicas 1 or more; selector rules below |
    | `StatefulSet` (apps/v1) | `Replicas int`, `Selector`, `ServiceName string`, `ClaimTemplates []ClaimTemplate` | as Deployment; `ServiceName` a DNS label when set, empty writes no line (open 3); claim template names DNS labels, unique, not a name used by `Placement.Volumes`, a Secret volume or `ConfigVolume`; storage a Kubernetes quantity (open 3) |
    | `ReplicaSet` (apps/v1) | `Replicas int`, `Selector` | as Deployment |
    | `DaemonSet` (apps/v1) | `Selector` | selector rules; no replicas field (one pod per node) |
    | `Job` (batch/v1) | `BackoffLimit *int`, `TTLSecondsAfterFinished *int` (open 4) | restart words (point 21); `Health` refused (point 22); a stated value 0 or more |
    | `CronJob` (batch/v1) | `Schedule string`, `ConcurrencyPolicy string`, `BackoffLimit *int`, `TTLSecondsAfterFinished *int` (open 4) | as Job; schedule grammar (point 25); concurrency word `Allow`, `Forbid`, `Replace` or empty |
    | `Pod` (core/v1) | none | restart words (point 21); no selector, no replicas |

    The selector rule, for the four kinds that have one (the selector is immutable on a live object
    and must match the template labels, apps/v1 `selector`): not empty, each pair a label key
    (`CheckLabelKey`) and value (`CheckLabelValue`) for Kubernetes, and no `Spec.Labels` key
    repeating a selector key. The template labels are the selector pairs in sorted key order, then
    `Spec.Labels` in order, never an ownership label. A Job, a CronJob and a Pod have no `Selector`
    field: for a Job the API generates the selector and adds `controller-uid` and `job-name`
    labels to the pod itself (batch/v1 `JobSpec.selector`, `manualSelector` unset), so M writes no
    `selector` and the template labels are `Spec.Labels` alone.
21. **`Restart` for each kind**, through `workload.ValidKubeRestart(kind, w)` (words.go:116), which
    allows the words of the kind and the empty word, and `restartPolicy` on the pod deny list for
    every kind, because M writes it where the kind has a choice:

    | Kind | Words (`ValidKubeRestart`) | Empty `Restart` | What `Render` writes |
    | --- | --- | --- | --- |
    | Deployment, StatefulSet, ReplicaSet, DaemonSet | `Always` | accepted | no `restartPolicy` line, for `Always` too: it is the one legal value, the API default |
    | Job, CronJob | `OnFailure`, `Never` | refused | `restartPolicy: OnFailure` or `Never`, a bare word |
    | Pod | `Always`, `OnFailure`, `Never` | accepted | the stated word, `Always` included; nothing when empty (the API default is `Always`) |

    A Job's and a CronJob's pod template must state `OnFailure` or `Never`: the API refuses the
    default `Always` for them (batch/v1: a Job's `template.spec.restartPolicy` must be `OnFailure` or
    `Never`). `ValidKubeRestart` accepts the empty word and so cannot catch it; the Job and CronJob
    wrappers add one check, `restart: is empty: a Job's pod must state OnFailure or Never, because
    the API refuses the default Always`, as a `*workload.FieldError` at `restart`. That is the one
    place a Kubernetes kind refuses a zero value instead of writing nothing, and it is stated rather
    than inherited, as the owner asked of every artifact (R4 open 1). The line is pod position 2
    (the pod table below). A Pod with an empty word inherits the API default, as P9 says ("Empty
    writes nothing"); a tool that wants it stated passes `Always`.
22. **Probes for each kind.** `Health` is the readiness probe where readiness has a meaning: it
    gates a pod's membership in a Service's endpoints and a rollout (core/v1 `Probe`, container
    `readinessProbe`). So `Health` is written for Deployment, StatefulSet, ReplicaSet, DaemonSet and
    Pod (a Service can select a bare pod), and **refused** for Job and CronJob with `health: a
    Job's pod runs to completion and is no Service endpoint, so a readiness probe gates nothing:
    remove it`. `Liveness` (`TCPProbe`) is written for every kind: it restarts a hung container,
    which is meaningful for a batch pod too. `Health.StartPeriod` writes nothing on any kind
    (open 2, answer A).
23. **Name rules per kind**, added to point 7: Deployment, ReplicaSet, DaemonSet and Pod a DNS
    subdomain; Job a DNS label (its name becomes the pod's `job-name` label value, 63 characters);
    StatefulSet a DNS label of at most 52 characters (review: each of its pods carries
    `controller-revision-hash: <name>-<10-character hash>`, a label value of at most 63, so a longer
    name is accepted by the API but creates no pod); CronJob a DNS subdomain of at most 52
    characters (the API refuses a longer one because the Job names it derives add 11). The executor checks the three length rules
    against the API reference at the release `posture.KubernetesCheckedAgainst` names, and reports a
    difference to this session.
24. **What each kind writes around the pod** (after `apiVersion`, `kind` and `metadata`; every
    field cited from the API object it belongs to). Everything else of each spec keeps the cluster's
    default and is not written (K18):

    | Kind | `spec` lines, in order |
    | --- | --- |
    | Deployment | `replicas` (apps/v1 `DeploymentSpec.replicas`), `selector: matchLabels`, `template` |
    | StatefulSet | `replicas`, `selector: matchLabels`, `serviceName` (`StatefulSetSpec.serviceName`), `template`, `volumeClaimTemplates` (`StatefulSetSpec.volumeClaimTemplates`): per template `metadata: name`, `spec`: `accessModes: - ReadWriteOnce`, `resources: requests: storage`, `storageClassName` when set |
    | ReplicaSet | `replicas`, `selector: matchLabels`, `template` (`ReplicaSetSpec`) |
    | DaemonSet | `selector: matchLabels`, `template` (`DaemonSetSpec`) |
    | Job | `backoffLimit` when set (batch/v1 `JobSpec.backoffLimit`), `ttlSecondsAfterFinished` when set (`JobSpec.ttlSecondsAfterFinished`), `template` |
    | CronJob | `schedule` (`CronJobSpec.schedule`), `concurrencyPolicy` when set (`CronJobSpec.concurrencyPolicy`), `jobTemplate: spec:` holding the Job's lines (`CronJobSpec.jobTemplate` is a `JobTemplateSpec` with `spec` a `JobSpec`) |
    | Pod | the pod `spec` itself (core/v1 `Pod.spec` is a `PodSpec`): no `template` |

    `template` is `metadata: labels` (omitted when there are none, the writer refuses an empty map)
    and `spec`, the pod spec of the pod table. A Pod has no template: its `metadata.labels` are the
    five ownership labels, then `Spec.Labels` (the object is the pod, so nothing is held out of a
    template), and its `annotations` are the usual ones. The ownership labels and annotations of
    every other kind are on the kind's own `metadata`, never on the template, so a tool upgrade
    restarts no pod. The pod `spec` sits at a different depth in each kind (Pod 0, the four
    controllers and Job 4 under `template`, CronJob 8), so the posture constants are written
    relative and checked relative (hardening lines section).
25. **CronJob schedule grammar.** `Schedule` is required and checked by a private function: five
    space-separated fields of the characters `0-9 * / , - ?` and letters (month and day names), or
    one of `@yearly`, `@annually`, `@monthly`, `@weekly`, `@daily`, `@midnight`, `@hourly`; a
    `CRON_TZ=` or `TZ=` prefix is refused (a time zone is a `spec.timeZone` field, not built, K18). M
    checks the shape only; the API validates the ranges. Written quoted (it is text a tool supplies,
    ruling 9). The value is not echoed.
26. **Counts and numbers.** `Replicas`, `BackoffLimit` and `TTLSecondsAfterFinished` are bare
    integers. `BackoffLimit` and `TTLSecondsAfterFinished` are `*int` so that a stated 0 (no retry;
    delete a finished Job at once) is a value and nil writes nothing (open 4, A). `ConcurrencyPolicy`
    is a bare word through `writer.Word` over `Allow`, `Forbid`, `Replace`.
27. **Kinds the owner left out** (open 1: the eleven others of K6) are not built. `Custom`'s refusal
    list names them already, so no tool can write an `Ingress` or a `ClusterRole` through it; each
    later step moves a name from "refused, not yet built" to "built".

## Conflicts between sources, and how the plan reads them

- **Where the package lives.** Draft section 2 and P10 name `containerart/kubernetes`; N58 says a
  package "under `kube`" (for example `kube/manifest`) so that `kube` imports no documents package
  (`rbac` and `nsgate` import `kube`). Draft section 2 is later and its import graph has no cycle
  (`kubernetes` imports `workload`, `writer` and `posture` only). The plan builds
  `containerart/kubernetes`. `kube.NamespaceManifest` (kube.go:55) stays, with a doc line saying
  `kubernetes.Namespace` replaces it, until the last adoption step (the R3b open 5 rule).
- **What Kubernetes reads of the one-sink inputs.** D2 and the brief list five inputs; the shipped
  code shows four: `Secret.Key`, `Secret.Volume`, `Config.Key`, `Identity.Version`. `DigestLabel`
  is not read: `DigestLabel.Check` refuses a set digest on Kubernetes (labels.go:263-265), and
  `EnvVar` is compose-only (labels.go:250-255). `Secret.EnvVar` is ignored here (D2).
- **The draft sketch of `Deployment`** (section 3.1) uses undefined types and `Extra writer.Map`,
  `ContainerExtra writer.Map` and `Resources *Resources`. The shipped renderers use
  `[]Setting`, and P7 (later) says `Spec.Memory` and the Kubernetes resources are one value. The
  plan uses `[]Setting` and a `CPU string` field beside `Spec.Memory`. The sketch's `Readiness`
  field is dropped (settled point 8).
- **The lib annotation value.** `decisions.md:106` says `go-deploy-v<this module's version>`;
  findings 3.3 says `go-deploy-devel` on a workspace build; ruling 10 says the variable reads
  `devel` unstamped. The three agree if the variable holds the whole version (`v1.4.0` or
  `devel`) and the annotation is the fixed text `go-deploy-` followed by the variable. The tools
  stamp `v1.4.0`, so the value is `go-deploy-v1.4.0`; a test run reads `go-deploy-devel`.
- **Pod identity.** A writes `runAsUser`, `runAsGroup`, `fsGroup` and `runAsNonRoot` in the pod
  `securityContext` (A:deploy.go:249-261); P11 puts `runAsUser` and `fsGroup` in the pod and
  `runAsUser`, `runAsGroup` and `runAsNonRoot` in the container. P11 is the owner's later ruling
  and wins; A's golden moves the lines.
- **K18 against K6** was open point 1; the owner chose B, so K6 stands for the seven workload
  kinds (K18's "nothing ahead of need" now applies to the eleven others and to the fields of each
  kind, settled point 24).
- **`ValidKubeRestart` against the API.** `ValidKubeRestart` (words.go:116) allows the empty word
  for every kind, and P9 says "empty writes nothing". The API refuses a Job or CronJob pod with the
  default `Always`, so for those two kinds an empty word cannot be left to write nothing. The plan
  refuses it there (settled point 21) and keeps P9's rule for the rest.
- **The name `Pod`.** The draft's `Pod` struct holds placement (node selector, tolerations,
  identity, volumes); K6 now makes `Pod` a workload kind. The placement struct is `Placement` and
  `Pod` is the kind.
- **A flat `Deployment`.** The draft sketch (3.1) puts the pod fields on `Deployment`. Seven kinds
  share them, so they move to `Template` (settled point 20).
- **Pod deny list.** Draft 6.9 omits `nodeSelector` and `affinity`, which M writes (`Pod` fields),
  so a tool could pass them twice. They join the pod list. 6.9 lists `command` and `args` as keys M
  writes, and no field of the main container writes either (P4: not common fields; K18: no `args`),
  so a tool cannot set a command on the main container until a later step adds the field. Neither
  tool needs one, so the lists stay as drafted and the plan reports it (see "Not in this step").
- **`pod-security.kubernetes.io/`.** `ReservedLabelPrefixes` says the Namespace-only prefix "waits
  for the Kubernetes step" (labels.go:63-64) and 6.9 lists it. A tool passes no label on a
  Namespace: `Namespace` carries `Meta` (annotations only) and the ownership labels. The prefix
  therefore cannot be reached, and the plan adds no prefix; the doc line is corrected, and the
  prefix is added when a step gives `Namespace` tool labels.
- **K10 and annotations.** K10 says `regcred` carries no ownership labels and is "treated like the
  raw operator bundle"; K9 gives the bundle an exception from the lib annotation too. The plan reads
  K10 the same: `regcred` carries no labels and no annotations (`RegistrySecret.Unowned`).
- **Custom's `apiVersion`.** Findings 3.3 writes it bare after a grammar check; ruling 9 (later)
  quotes every text value a tool supplies. Quoted wins: B's golden changes by those quotes.
- **Line references in draft 7.3 and 7.6** are within a few lines of the files as they are today
  (for example affinity is A:deploy.go:210, not :205); the plan cites the code read for it.

## Found in the shipped code (contradicts or is missing from the draft)

1. **No Kubernetes posture lines or lists exist.** `internal/posture` header: "The Kubernetes lists
   and posture lines wait for the Kubernetes step" (posture.go:15-16). R5b adds them, with the
   version they were checked against, as R2 did for compose and podman (posture.go:44, :49).
2. **No link-time variable exists.** Nothing in the module reads a version. It is added in R5a
   (below).
3. **`Spec.Check` has no Kubernetes rule for ports, configs or secret layout** beyond the host-port
   test (spec.go:211). Settled point 18.
4. **`Spec.Check` runs `ValidRestart`**, the union of the three Kubernetes words, not the per-kind
   check (spec.go:184). `ValidKubeRestart(kind, w)` exists (words.go:116) and each kind's wrapper
   must call it with its own kind name, so a Deployment refuses `OnFailure`; it also allows the empty
   word for every kind, which a Job and a CronJob cannot accept (settled point 21).
5. **`workload.Port` has no `Name`** (port.go:12-17), though the draft sketch has one. The
   container port and the Service port are written without a name (settled point 12); A's
   `name: management` (A:deploy.go:612, :785) goes.
6. **Only memory has a Kubernetes quantity check** (`ValidMemory` at limits.go:167 over the private
   `kubeQuantity`, limits.go:132, which refuses a bare `m`). CPU needs its own grammar (`500m`
   is right for CPU), so R5b adds `ValidKubeCPU`.
7. **`Identity.Check` holds `Version` to the label-value grammar on Kubernetes** (labels.go:115),
   although it is written as an annotation (63 characters, letters, digits, `-`, `_`, `.`). A
   version such as `v0.4.1` passes; one with `+` does not. Left as shipped; the plan does not
   widen it, and the doc of `Annotation` says a tool's own annotation value takes `CheckText`
   only (B's TLS digest is 64 hex characters, which the 63-character label grammar would refuse).
8. **`writer.Join` exists** (yaml.go:42), so there is no `kubernetes.Join` (settled point 16).
9. **The writer is ready for this dialect.** `Kubernetes` is a dialect (node.go:14); a keyword
   key is letters and digits only there (yaml.go:319-320), which every Kubernetes key M writes
   satisfies; `Block` never writes `|+` on it (yaml.go:240-242); `Interp` is refused (yaml.go:195).
10. **`artifacttest` leaves Kubernetes out** (`Widening` doc, artifacttest.go:31-32) and
    imports `compose` and `quadlet` only (artifacttest.go:20-21). R5 adds the
    Kubernetes checks beside them, as N37 asks.
11. **Today A and B write no ownership label on any Kubernetes object** (A:deploy.go, no `labels`
    under any `metadata`; B:secrets.go:35-62 writes annotations only for the TLS digest). Every
    golden of both tools gains the labels and annotations at adoption, which is gdu 1's decided
    cost (design note 8.4: "Every golden in both tools changes once").

## Order of work

R5a:
1. `workload` edits (`ValidDNSSubdomain`, `ValidDataKey`) and their rows; `internal/libver`.
2. `kubernetes`: `Meta`, ownership stamping, `Manifest`, then the document kinds one by one.
3. The goldens, written from the tables below.
4. `artifacttest.CheckKubernetesOwnership`, the tests, then the docs.

R5b (after R5a is gated):
1. `internal/posture` constants and lists; `workload` edits (`ValidKubeCPU`, `CheckContainerPath`,
   the Kubernetes branch of `Spec.Check`) and their rows.
2. `kubernetes`: `Template`, `Placement` and the pod builder, then `Deployment` as its one wrapper.
3. The goldens, then `artifacttest` posture and widening checks, the tests, then the docs.

R5c (after R5b is gated):
1. `ClaimTemplate` and `StatefulSet`, then `ReplicaSet`, `DaemonSet`, `Pod`.
2. The restart-line and `Health` refusal branches, then `Job` and `CronJob`.
3. The six goldens (each built for its kind), the tests, then the docs.

## R5a files and names

| File | Contents |
| --- | --- |
| `containerart/kubernetes/manifest.go` (new) | `Manifest`, `Doc`, `Manifest.Render`, `Manifest.Refs`, `Manifest.Objects`, `Object`, `ObjectLimit`; private `flatten`, `docNode`, `refNode`, `stamp` |
| `containerart/kubernetes/meta.go` (new) | `Meta`, `Annotation`; private `metaNode`, `checkMeta`, the name rules per kind |
| `containerart/kubernetes/secret.go` (new) | `Secret`, `TLSSecret`, `RegistrySecret`, `DockerHubKey` |
| `containerart/kubernetes/objects.go` (new) | `Namespace`, `ConfigMap`, `PersistentVolume`, `PersistentVolumeClaim`, `Service` |
| `containerart/kubernetes/custom.go` (new) | `Custom`, `Raw`; private `typedKinds` |
| `internal/libver/libver.go` (new) | the one package variable `value`, `Annotation() string` |
| `containerart/workload/names.go` (edit) | `ValidDNSSubdomain` |
| `containerart/workload/files.go` (edit) | `validDataKey` becomes `ValidDataKey` (three call sites), doc line; the Kubernetes branch of `checkObjectName` (files.go:113-128) calls `ValidDNSSubdomain` instead of its own loop, so there is one subdomain rule (review) |
| `containerart/workload/labels.go` (edit) | doc line about `pod-security.kubernetes.io/` corrected (conflicts above) |
| `containerart/artifacttest/artifacttest.go` (edit) | `CheckKubernetesOwnership`, `AssertKubernetesOwnership` |
| `kube/kube.go` (edit) | doc line on `NamespaceManifest` only |

| Name | Signature | Refuses, and what it says |
| --- | --- | --- |
| `Manifest` | struct: `Owner workload.Identity`, `Docs []Doc` | doc: documents are written in the given order; the owner stamps every document but `Raw` and an unowned `RegistrySecret` |
| `Doc` | interface with one unexported method | sealed: only this package's kinds. A nil `Doc` is refused as `docs[N]` |
| `Manifest.Render` | `() ([]byte, error)` | order and messages as settled points 1 and 2; one `---` between documents, one final newline |
| `Manifest.Refs` | `() ([]byte, error)` | K3: kind, name and namespace only, in reverse order, for a remove. Leaves out, and says so in its doc, a `Namespace` (a namespace goes only through the namespace gate and its own delete) and a `Raw` whose kind is `CustomResourceDefinition` (K4) or `Namespace`, so the manifest a tool deploys is the one it removes (review); refuses a `Raw` whose kind cannot be read. Checks names, never data, so a `Secret` with no data is accepted here and refused by `Render` |
| `Manifest.Objects` | `() ([]Object, error)` | K15: one `Object` per typed document, from the same checks as `Render` (the same errors); a `Raw` is not listed (M knows its kind only) |
| `Object` | struct: `Kind`, `Name`, `Namespace string`, `ClusterWide bool`, `Size int` | `Size` is the bytes of that document as `Render` writes it, for K16 |
| `ObjectLimit` | `const ObjectLimit = 262144 - 4096` | K16: the `kubectl apply` annotation allowance A already holds (`kubeApplyAllowance`, A:internal/gen/gen.go:1115 is the 4096). The apply method's refusal and `generate`'s warning belong to the tool and the `kube` client, not here |
| `Meta` | struct: `Name`, `Namespace string`, `Annotations []Annotation` | `Name` by the kind's rule; `Namespace` a DNS label, refused on a cluster-wide kind and required on the others |
| `Annotation` | struct: `Key`, `Value string` | key: `workload.CheckLabelKey(SinkKubernetes, k)` (qualified name, never under a reserved prefix, so `deploy.solace.com/lib` cannot be set by a tool); value: `workload.CheckText`; a repeated key refused. Value not echoed |
| `Namespace` | struct: `Meta Meta` | the name is a DNS label. No tool labels (conflicts above) |
| `Secret` | struct: `Meta Meta`, `Data map[string][]byte` | `Data` not empty; each key `ValidDataKey`; written `type: Opaque`, `data:` with each key through `DataKV` (S5) and its value base64 through `Str` (K2); keys sorted by byte value |
| `TLSSecret` | struct: `Meta Meta`, `Cert []byte`, `Key []byte` | both not empty; `type: kubernetes.io/tls`, keys `tls.crt` then `tls.key` |
| `RegistrySecret` | struct: `Meta Meta`, `Registry`, `Username`, `Password string`, `Unowned bool` | each of the three not empty (K11: "M will refuse an empty key"); `type: kubernetes.io/dockerconfigjson`, key `.dockerconfigjson`, payload `{"auths":{"<registry>":{"username":...,"password":...,"auth":"<base64 user:pass>"}}}` from `encoding/json`. `Unowned` writes no label and no annotation (K10) |
| `DockerHubKey` | `const DockerHubKey = "https://index.docker.io/v1/"` | K11. A holds the same text (A:internal/spec/image.go:9). The tool passes it when the image names no registry |
| `ConfigMap` | struct: `Meta Meta`, `Configs []workload.Config` | each `Config.Check(SinkKubernetes)`; data keys unique (`Key`, else basename of `Target`); written sorted, `DataKV` over `Block` (S5, P8) |
| `PersistentVolume` | struct: `Meta Meta`, `Storage`, `NFSServer`, `NFSPath string` | cluster-wide; `Storage` a Kubernetes quantity; server `workload.ValidHostName` or an IP literal; path a clean absolute path; NFS only (K17) |
| `PersistentVolumeClaim` | struct: `Meta Meta`, `Storage`, `VolumeName string` | `VolumeName` a DNS subdomain; `storageClassName: ""` so no class is chosen, as A writes (A:deploy.go:451) |
| `Service` | struct: `Meta Meta`, `Type string`, `Selector map[string]string`, `Port workload.Port` | `workload.ValidServiceType` (no default); selector not empty, keys `CheckLabelKey`, values `CheckLabelValue` for Kubernetes; the port per settled point 12 |
| `Custom` | struct: `Meta Meta`, `APIVersion`, `Kind string`, `Spec writer.Node` | `APIVersion` group and version grammar, `Kind` an upper-camel name; refuses every kind M types (built or not, `typedKinds`), `CustomResourceDefinition`, `ClusterRole` and `ClusterRoleBinding`; `Spec` scratch-marshalled under `spec` so a body error is a `*writer.Error`; scalars never echoed (K5, K6) |
| `Raw` | struct: `APIVersion`, `Kind`, `Name`, `Namespace string`, `Text []byte` | K9: one vendor document written as given, no label, no annotation. `Text` passes `workload.CheckInlineText`, holds no `---` line, and holds one `apiVersion:` and one `kind:` line at column 0 equal to the fields (a line scan, not a parser); a mismatch is refused |
| `internal/libver.Annotation` | `() string` | returns `go-deploy-` + `value`; `value` is `devel` unless the tool's build stamps it |

### The ownership labels, the annotations, and how the link-time variable is added

Every document `Manifest.Render` writes, but a `Raw` and an unowned `RegistrySecret`, gets in its
metadata (never in a selector or a pod template: the K column of `Spec.Identity`):

- `labels:` the five ownership labels in the order `Identity.Labels()` returns (labels.go:84-95):
  `app.kubernetes.io/managed-by`, `services.solace.com/product`, then `solution` and `developed-by`
  when set, then `deploy.solace.com/instance`. A `Spec.Labels` entry never goes here: those are pod
  template labels (labels.go:34-35).
- `annotations:` `deploy.solace.com/lib` = `libver.Annotation()`; `deploy.solace.com/version` =
  `Identity.Version` when set; then `Meta.Annotations` in the given order. The lib and version
  annotations are "for information, never read back" (decisions.md:101-106).

The variable (ruling 10): `internal/libver` holds one unexported `var value = "devel"` and
`func Annotation() string { return annotation(value) }`, where `annotation(v string)` is private so
a test can pass a stamped value without writing the variable. It is the module's one package
variable, which conflicts with "no globals" (CLAUDE.md, docs/developer.md "Rules for shared
code"); ruling 10 prescribes it, `-ldflags -X` can set nothing else, and `debug.ReadBuildInfo` was
rejected because a tool's goldens would then move with every pin of the module. The exception is
written into the developer.md rules in this step. A tool's `build` task stamps it with
`-X github.com/hafio/go-deploy-utility/internal/libver.value=<version>`, the version being the
module's version from the tool's `go.mod` (`go list -m` prints it; a `go.work` build prints none
and the flag is left out, so it reads `devel`). That script change belongs to the init-devops
skeleton and to each tool's `dev.sh` and `dev.ps1` at adoption (ruling 10: "the init-devops
skeleton gains the flag"); R5 changes no script and no tool. Nothing in M's own build or tests
stamps it, so every golden carries `go-deploy-devel`.

### Secrets rules

| Rule | Where it is held |
| --- | --- |
| K2: data only, from raw bytes M encodes; no `stringData` | `Secret`, `TLSSecret`, `RegistrySecret` write `data:` only; `CheckAbsent(["stringData"])` over every Secret golden |
| S5: data keys quoted so `123`, `true`, `NO` stay text | `DataKV` for every Secret and ConfigMap key |
| S9 and K14: files mounted `defaultMode: 0400`, an octal literal | R5b; settled point 6; each secret golden line is `defaultMode: 0400` and `CheckAbsent(["defaultMode: 400"])` guards the decimal misread |
| K11: Docker Hub key constant, empty key refused | `DockerHubKey`; `RegistrySecret` refuses an empty `Registry` |
| K9 and K10: bundle and `regcred` unlabelled, handled by name | `Raw` and `RegistrySecret.Unowned`; the ownership check takes both as named exemptions |
| K3: name-only references | `Manifest.Refs` writes `apiVersion`, `kind`, `metadata.name` (and `namespace`) and nothing else, so no value of a Secret is reachable from a remove |
| K4: a CRD is never deleted or modelled | `Refs` leaves it out and `Custom` refuses it; `Raw` may carry the bundle's CRD to an apply |
| No Secret value in any message or error | `hunter2` rows in `secret_test.go` and `manifest_test.go` |
| S1 and K8: no `envFrom`, no `secretKeyRef` | R5b deny list and the fact that no field writes either |

### D1 to D4: exactly what each input writes

D2 (an input a sink does not read is ignored there) and D3 (label keys per sink; a qualified name
on Kubernetes) are shipped in `workload`. What the renderer writes from each input:

| Input | Written as |
| --- | --- |
| `Secret.Key` (D1, read on Kubernetes only) | the `key:` of the item: `items: - key: "<Key>"` and `path: "<basename of Target>"`, under the `secret:` source named `Secret.Name` (R5b) |
| `Secret.Volume` | the volume `name: "<Volume>"` (a `projected` volume, one per distinct value) and the mount `name: "<Volume>"`, `mountPath: "<directory of Target>"`, `readOnly: true`; one mount per volume (settled point 9) |
| `Config.Key` | the ConfigMap data key `"<Key>"`, or `"<basename of Target>"` when empty; the mount `subPath: "<that key>"`, `mountPath: "<Target>"`, `readOnly: true` |
| `Identity.Version` | the annotation `deploy.solace.com/version: "<Version>"` on every owned document; empty omits it; never in the pod template, so a tool upgrade restarts no pod |
| `Secret.EnvVar`, `DigestLabel.EnvVar`, `Label.Var` | ignored (`EnvVar`); `Label.Var` and a set digest are refused (labels.go:45, :263) |
| D3 label keys | `Spec.Labels` keys held to the qualified name by `Label.Check` (labels.go:232); an annotation key by the same check |
| D4 (empty config, clean absolute targets) | `Config.Check` already refuses an empty content and an unclean target; extras cannot interpolate because the dialect refuses `Interp` |

## R5b settled at its go-ahead (2026-12-06)

Approved by the owner 2026-12-06 with the eight points below, point 2 as written (the identity
equals the owner).

The R5b text, with R5c folded in, was checked against the shipped R5a code (`kubernetes`,
`workload`, `writer`, `internal/posture`, `artifacttest`). What R5b builds on is there: `typed`
starts a document with the word `v1`, which a workload kind replaces with `apps/v1` or `batch/v1`;
`writer.EmptyMap` writes the `{}` of `emptyDir: {}` and of an empty affinity; the reserved label
prefixes keep a `Spec.Labels` key off the ownership keys (labels.go:66-70); `posture` takes the
Kubernetes constants and lookups beside the compose and podman ones. Eight points were wrong or
left open:

1. **A bare Pod and `CheckKubernetesOwnership`.** The shipped check wants a document's labels to
   equal `Identity.Labels` exactly (artifacttest.go:475), and a Pod's `metadata.labels` are the
   ownership labels then `Spec.Labels` (settled point 24), so `pod.golden` would fail it. R5b
   changes the check for `kind: Pod` only: its labels must begin with the ownership labels, in
   order; every other kind stays exact. Rows: a Pod with tool labels passes, a Pod whose labels do
   not begin with them fails, a Deployment with an extra metadata label still fails.
2. **`Template.Spec.Identity` against `Manifest.Owner`.** `Spec.Check` requires an identity
   (spec.go:173), and nothing on Kubernetes is written from it, so the two could differ unseen. A
   workload's `Template.Spec.Identity` must equal `Manifest.Owner`, field by field, refused at
   `identity` with `differs from the manifest owner: build both from one Identity` (the values are
   not shown). A tool builds one `Identity` for its load check and its manifest, so this costs it
   nothing. `Init.Spec.Identity` stays zero (settled point 19).
3. **Where the cross-document rules run.** The ConfigMap rule of settled point 10 and point 2 above
   need the other documents and the owner, which a document's own `check` does not see.
   `walk(full)` gains one pass after the per-document loop and the repeat check: a workload
   document carries its ConfigMap name and data keys and its `Spec.Identity` in private `docInfo`
   fields, a `ConfigMap` document its data keys, and the pass compares them (same namespace, same
   name, same key set) and reports through the workload's prefix. It reads only documents that had
   no problem of their own, and compares the identity only when the owner passed, so nothing is
   reported twice. `Refs` does not run it (names only).
4. **Restart reported twice, and a wrong hint.** `Spec.Check` already runs `ValidRestart`
   (spec.go:184), which refuses a word outside the three, so the kind's wrapper calls
   `ValidKubeRestart(kind, w)` only when that passed. `ValidKubeRestart`'s sentence ends `or leave
   it empty to write nothing` for every kind (words.go:126-127), which is wrong for a Job and a
   CronJob, whose documents refuse the empty word (settled point 21): for those two kinds it ends
   `an empty word is refused, since the API refuses its default for this kind` (it names no
   restart word, so a refused `Always` is not shown back). `ValidKubeRestart` keeps
   accepting the empty word for all seven kinds (words_test.go:97 pins it). One row in
   `TestValidKubeRestart`.
5. **A Pod's labels in metadata.** `metaEntry` writes `Identity.Labels` only (meta.go:176). A Pod
   document carries its `Spec.Labels` in a private `docInfo` field, written after the ownership
   labels; no other kind sets it.
6. **Name rules.** `nameRule` gains two private values: a DNS label of at most 52 characters
   (StatefulSet) and a DNS subdomain of at most 52 (CronJob). A Job takes `nameLabel` (settled
   point 23).
7. **The container posture block.** `CheckKubernetesPosture` finds each container's
   `securityContext:` at n+4 and wants its block to *begin with* `KubernetesContainerLines`: the
   block goes on with `readOnlyRootFilesystem` and the identity lines (container position 5). The
   hardening-lines section said "equal"; corrected in place.
8. **Coverage floor** 99.8%, the R5a total; settled point 17 and "R5 coverage" corrected in place.

The executor reads every "R5c" of this plan as R5b (the owner's split answer). Commit headline
when the gates pass: `add the pod builder and the seven workload kinds with the hardening lines,
pod and container deny lists, per-kind restart and probe rules, and goldens shaped like A's
manifest and built for each kind`.

## R5b files and names

| File | Contents |
| --- | --- |
| `containerart/kubernetes/template.go` (new) | `Template`, its check and `podNode`; private `podSpecNode`, `containerNode`, `volumesNode`, `resourcesNode`, `readinessNode`, `templateKind` |
| `containerart/kubernetes/deployment.go` (new) | `Deployment` and its body |
| `containerart/kubernetes/pod.go` (new) | `Placement`, `Toleration`, `Init`, `Volume`, `VolumeMount`, `TCPProbe`, `Setting`; private `checkExtras` |
| `internal/posture/posture.go` (edit) | `KubernetesContainerLines`, `KubernetesSeccompLines`, `KubernetesAutomountLine`, `KubernetesCheckedAgainst`, `KubernetesPodExtra`, `KubernetesContainerExtra`, `KubernetesPodExtraKeys`, `KubernetesContainerExtraKeys`; header sentence corrected |
| `containerart/workload/limits.go` (edit) | `ValidKubeCPU` |
| `containerart/workload/files.go` (edit) | `CheckContainerPath` (an exported wrapper of `checkTarget`) |
| `containerart/workload/spec.go` (edit) | Kubernetes branch of `Spec.Check` (settled point 18), doc order sentence |
| `containerart/artifacttest/artifacttest.go` (edit) | `CheckKubernetesPosture`, `AssertKubernetesPosture`, `KubernetesWidening`; `Widening` doc names it |

| Name | Signature | Refuses, and what it says |
| --- | --- | --- |
| `Template` | struct: `Spec workload.Spec`, `Init []Init`, `ConfigMap`, `ConfigVolume string`, `CPU string`, `Placement Placement`, `Liveness *TCPProbe`, `Mounts []VolumeMount`, `Extra []Setting` (pod), `ContainerExtra []Setting` | doc: the pod every kind shares (settled point 20). `Spec.Check(SinkKubernetes)` plus `ValidKubeRestart(kind, Restart)`; `CPU` by `ValidKubeCPU`; `ConfigMap` and `ConfigVolume` per settled point 10; volume and mount names DNS labels and unique across the Secret volumes, `ConfigVolume` and `Placement.Volumes`; container names unique across init and main; the extras per settled point 3 |
| `Deployment` | struct: `Meta Meta`, `Replicas int`, `Selector map[string]string`, `Template Template` | `Replicas` below 1; the selector rule of settled point 20; the kind's name rule (point 23) |
| `Placement` | struct: `ImagePullSecrets []string`, `NodeSelector map[string]string`, `Tolerations []Toleration`, `Affinity writer.Node`, `RunAs workload.RunAs`, `Volumes []Volume` | pull-secret names DNS subdomains, unique; node selector keys `CheckLabelKey`, values `CheckLabelValue`; `Affinity` scratch-marshalled; doc says the `RunAs` UID is the pod `runAsUser` and its GID the `fsGroup` (P11) |
| `Toleration` | struct: `Key`, `Operator`, `Value`, `Effect string`, `Seconds *int64` | an empty toleration; operator `Equal` or `Exists` (empty writes `Equal`, always stated); effect `NoSchedule`, `PreferNoSchedule`, `NoExecute` or empty (left out); `Exists` with a value |
| `Init` | struct: `Spec workload.Spec`, `Command []string`, `Mounts []VolumeMount` | an init container is a `Spec` with the same checks and the same posture, and an optional command (A's libs download, A:deploy.go:591-605); command tokens `CheckText` and written `StrDollar`; what it writes and refuses is settled point 19 |
| `Volume` | struct: `Name`, `Claim string` | `Claim` names a PersistentVolumeClaim; empty writes `emptyDir: {}` (A:deploy.go:753) |
| `VolumeMount` | struct: `Volume`, `Path string`, `Writable bool` | `Path` by `CheckContainerPath`; unknown volume; the zero value is `readOnly: true` (ruling 9) |
| `TCPProbe` | struct: `Port`, `InitialDelaySeconds`, `PeriodSeconds int` | port 1 to 65535; delays 0 or more, period above 0 |
| `Setting` | struct: `Key string`, `Value writer.Node` | extras, settled point 3 |
| `posture.KubernetesPodExtra`, `KubernetesContainerExtra` | `(key string) (reason string, denied bool)` | exact-match deny lists, below |
| `workload.ValidKubeCPU` | `(s string) *FieldError` | digits with an optional fraction, then nothing or `m`; `0` and a bare unit refused; not echoed |
| `workload.CheckContainerPath` | `(field, p string) *FieldError` | the `checkTarget` rule: clean absolute path, no `:`; not echoed |

`templateKind` is a private word naming the kind a pod is built for; in R5b it has one value
(Deployment), and the restart, probe and selector switches have one case. R5c adds the other six
values and their cases.

### The hardening lines (one copy)

`internal/posture` holds the text once, written relative: indent 0 is the indent of the line that
holds the block's first key, because the pod `spec` sits at a different depth in each kind (settled
point 24). The renderer indents each constant to its place; the check finds the place and compares
(below). The layout is A's (A:deploy.go:249-273), so a golden line is traceable to A's:

```
KubernetesAutomountLine   "automountServiceAccountToken: false\n"
KubernetesContainerLines  "securityContext:\n"
                          "  allowPrivilegeEscalation: false\n"
                          "  privileged: false\n"
                          "  capabilities:\n"
                          "    drop:\n"
                          "      - ALL\n"
KubernetesSeccompLines    "seccompProfile:\n"
                          "  type: RuntimeDefault\n"
```

Every container (each init container and the main one) carries `KubernetesContainerLines` as its
`securityContext`, and the lines that vary come after them so the block stays whole:
`readOnlyRootFilesystem: true`, `runAsUser`, `runAsGroup`, `runAsNonRoot`. The pod `securityContext`
ends with `KubernetesSeccompLines` after the identity lines; `KubernetesAutomountLine` is the first
pod line. There is no `hostNetwork`, `hostPID` or `hostIPC` line anywhere (ruling 13). The renderer
builds these as `writer` nodes, and `TestPostureBytes` (`deployment_test.go`) pins that the bytes it
writes, at the Deployment's depth, equal the constants indented by that depth; R5c's goldens pin the
other depths. `artifacttest.CheckKubernetesPosture` reads the same constants. It reads a document as
lines: each `containers:` or `initContainers:` line at indent n opens a list whose items start with
`- ` at n+2; each item's `securityContext:` is at n+4 and its block must begin with
`KubernetesContainerLines` indented by n+4, exactly once (counted by the block's first line, as
`CheckComposePosture` does, so an adjacent second copy is caught); the pod's `securityContext:` at n
must end with `KubernetesSeccompLines` indented by n+2, and the line `automountServiceAccountToken:
false` must sit at n. So a Deployment (n = 6), a CronJob (n = 10) and a bare Pod (n = 2) are read by
one rule, and a tool's test and M's renderer cannot drift. `posture.KubernetesCheckedAgainst` names
the Kubernetes release the lists were written against (draft 8.2; the build checks them once
against the Pod reference as R4 did against podman, and reports a missing key to this session
instead of adding it silently).

### The pod and container deny lists (draft 6.9, with the corrections above)

- Pod: `hostNetwork`, `hostPID`, `hostIPC`, `hostUsers`, `shareProcessNamespace`, `securityContext`,
  `volumes`, `ephemeralContainers`, `nodeName`, `runtimeClassName`, `priorityClassName`,
  `containers`, `initContainers`, `serviceAccountName`, `serviceAccount`,
  `automountServiceAccountToken`, `schedulerName`, `resourceClaims`, `resources`, `os`,
  `restartPolicy` (M writes it for a Job, a CronJob and a Pod, and states the default for the rest,
  settled point 21), `schedulingGates`, `activeDeadlineSeconds`, `priority`, `tolerations`,
  `imagePullSecrets`, and, added here, `nodeSelector` and `affinity`.
- Container: `securityContext`, `envFrom`, `volumeDevices`, `env`, `volumeMounts`, `ports`,
  `lifecycle`, `startupProbe`, `livenessProbe`, `readinessProbe`, `restartPolicy`, and every key M
  writes: `name`, `image`, `imagePullPolicy`, `command`, `args`, `resources`.

Each denied key carries the reason sentences the other two lists use (`reasonOwn`, `reasonHost`).
`artifacttest.KubernetesWidening` returns `allowPrivilegeEscalation: true`, `hostNetwork`,
`hostPID`, `hostIPC` and the other spellings A's test forbids today (draft N37), and the compose
and quadlet `Widening` tokens that apply (`privileged: true`, `SYS_ADMIN`, `unconfined`).

## R5c files and names

| File | Contents |
| --- | --- |
| `containerart/kubernetes/statefulset.go` (new) | `StatefulSet`, `ClaimTemplate` |
| `containerart/kubernetes/workloads.go` (new) | `ReplicaSet`, `DaemonSet`, `Pod` |
| `containerart/kubernetes/jobs.go` (new) | `Job`, `CronJob`; private `checkSchedule`, `jobSpecNode` |
| `containerart/kubernetes/template.go` (edit) | the six other `templateKind` values; the `restartPolicy` line; the `Health` refusal; the selector-less label rule |

| Name | Signature | Refuses, and what it says |
| --- | --- | --- |
| `StatefulSet` | struct: `Meta Meta`, `Replicas int`, `Selector map[string]string`, `ServiceName string`, `ClaimTemplates []ClaimTemplate`, `Template Template` | as `Deployment`; `ServiceName` optional, a DNS label when set; claim templates optional, per settled point 20 (open 3) |
| `ClaimTemplate` | struct: `Name`, `Storage`, `StorageClass string` | `Name` a DNS label usable in `Mounts`; `Storage` a Kubernetes quantity (the `kubeQuantity` grammar through the PV's check); `StorageClass` a DNS subdomain when set, else no line |
| `ReplicaSet` | struct: `Meta Meta`, `Replicas int`, `Selector map[string]string`, `Template Template` | as `Deployment` |
| `DaemonSet` | struct: `Meta Meta`, `Selector map[string]string`, `Template Template` | selector rule; no replicas field |
| `Job` | struct: `Meta Meta`, `BackoffLimit *int`, `TTLSecondsAfterFinished *int`, `Template Template` | restart one of `OnFailure`, `Never`, empty refused (point 21); `Spec.Health` set refused (point 22); a stated number below 0 refused |
| `CronJob` | struct: `Meta Meta`, `Schedule`, `ConcurrencyPolicy string`, `BackoffLimit *int`, `TTLSecondsAfterFinished *int`, `Template Template` | as `Job`; schedule grammar (point 25); concurrency word `Allow`, `Forbid`, `Replace` or empty |
| `Pod` | struct: `Meta Meta`, `Template Template` | restart one of the three words or empty (point 21); the metadata rule of point 24 |

## What `Render` writes, in order (draft 5.4 and the K column of section 4)

Every document: `apiVersion`, `kind`, `metadata` (settled point 5 and the stamping above), then the
body. Documents join with `---`; the stream ends in one LF. The apiVersion words are `apps/v1`
(Deployment, StatefulSet, ReplicaSet, DaemonSet), `batch/v1` (Job, CronJob) and `v1` (Pod, and the
R5a kinds), each a closed word list.

| Kind | Body, in order |
| --- | --- |
| Namespace | none |
| Secret | `type`, `data` |
| ConfigMap | `data` (sorted keys, `Block` values) |
| PersistentVolume | `spec`: `persistentVolumeReclaimPolicy: Retain`, `capacity: storage`, `accessModes: - ReadWriteMany`, `nfs`: `server`, `path`, `readOnly: true` |
| PersistentVolumeClaim | `spec`: `storageClassName: ""`, `volumeName`, `accessModes`, `resources: requests: storage` |
| Service | `spec`: `type`, `selector`, `ports`: `port`, `targetPort`, `protocol` when stated |
| Custom | `spec` (the tool's tree) |
| the seven workload kinds | `spec` as the table of settled point 24, around `template` (below) |

Pod template (`template:` under the kind's `spec`; a Pod has `spec` only): `metadata: labels` (the
`Selector` pairs, then `Spec.Labels` in order; never an ownership label, K column of
`Spec.Identity`; omitted when there are none); `spec`:

| Position | Pod line | Rule |
| --- | --- | --- |
| 1 | `automountServiceAccountToken: false` | constant (`KubernetesAutomountLine`) |
| 2 | `restartPolicy` | Job, CronJob and Pod only, per settled point 21 (R5c) |
| 3 | `imagePullSecrets` | `Placement.ImagePullSecrets`, one `- name:` each |
| 4 | `nodeSelector` | sorted by key, quoted |
| 5 | `tolerations` | the five fields each only when set; operator always stated |
| 6 | `affinity` | `Placement.Affinity` tree (K12) |
| 7 | `securityContext` | pod `runAsUser`, `fsGroup` (when `Placement.RunAs` is stated), then `KubernetesSeccompLines` |
| 8 | `initContainers` | `Init` in order |
| 9 | `containers` | the one container |
| 10 | `volumes` | the ConfigMap volume, the Secret volumes in first-appearance order, then `Placement.Volumes` in order (a StatefulSet's claim templates are `volumeClaimTemplates`, not here) |
| 11 | pod extras | `Extra` in order |

Container (`containerNode`; an init container writes positions 1 to 5, 7 and 8 only, its mounts
from `Init.Mounts`, settled point 19):

| Position | Container line | Rule |
| --- | --- | --- |
| 1 | `name` | `Spec.Name`, quoted |
| 2 | `image` | `Image.String()`, quoted |
| 3 | `imagePullPolicy` | `PullPolicy` when set (K1) |
| 4 | `command` | init containers only |
| 5 | `securityContext` | `KubernetesContainerLines`, then `readOnlyRootFilesystem: true` for `RootReadOnly`, then `runAsUser`, `runAsGroup`, `runAsNonRoot` (settled point 11) |
| 6 | `ports` | `- containerPort: <Container>` and `protocol: TCP` or `UDP` when stated, per `Spec.Ports` |
| 7 | `env` | `TZ` first when `Timezone` is set, then `Env`; `- name: "N"`, `value:` through `StrDollar` |
| 8 | `volumeMounts` | Secret directory mounts, then Config `subPath` mounts, then `Mounts` in order (claim template names count as volumes) |
| 9 | `livenessProbe` | `Liveness`: `tcpSocket: port`, `initialDelaySeconds`, `periodSeconds` |
| 10 | `readinessProbe` | settled points 8 and 22 |
| 11 | `resources` | `requests` then `limits`, each `cpu` then `memory` (A's order, A:deploy.go:758-773), the same value in both (P7) |
| 12 | container extras | `ContainerExtra` in order |

## R5: what A and B write today, and what changes (draft 7.3 and 7.6)

Same bytes after adoption, apart from the quoting of text values (ruling 9) and the labels and
annotations added to every owned object: the object order and kinds of A's stream (A:deploy.go:343-
:790), the PV and PVC bodies, the ConfigMap data with `|` blocks, the Service numbers, the
Deployment's `replicas`, `matchLabels`, `automountServiceAccountToken: false`, `imagePullSecrets`,
`nodeSelector`, tolerations, affinity, init container, TZ and Java environment, `containerPort`,
the mounts, the liveness probe, `resources`, and `emptyDir: {}`; B's Secret types, keys and base64
payloads (B:secrets.go:35-62), the TLS annotation, and `regcred`.

Decided differences, each with the golden line it changes in the tools at adoption:

| Difference | Decided by | A golden | B golden |
| --- | --- | --- | --- |
| five ownership labels and the lib and version annotations on every owned object | gdu 1, ruling 10, K7 | every document, PV included | every document but `regcred` and the bundle |
| quoted names, namespaces, keys, env, paths and quantities | ruling 9 | `name: "x"` everywhere | secrets, CR (B:render.go:81-82, :91-98) |
| metadata order name, namespace, labels, annotations | "no decision needed" | none | the CR moves `namespace` after `name` (B:render.go:81-82) |
| credentials Secret `data` base64, keys sorted | K2, S5 | A:deploy.go:383 `stringData` goes; `generate` stops showing passwords | none (B is `data` already) |
| the Namespace document carries labels and annotations | N58, gdu 1 | replaces the five lines of `kube.NamespaceManifest` (kube.go:55) | the same |
| pod identity split | P11 | `runAsGroup`, `runAsNonRoot` move to the container; pod keeps `runAsUser`, `fsGroup` (A:deploy.go:249-261) | none |
| container ports and the Service port lose `name: management` | settled point 12 | A:deploy.go:612, :785 | none |
| credentials volume is `projected` with items | P2 gone, settled point 9 | A:deploy.go:718-721 `secret:` becomes `projected:` | none |
| readiness from `Spec.Health`, timings 10s, 5s, 3, no initial delay | P3, open 2 | A:deploy.go:698-709 (15, 10, 5, 3) | none |
| `Always` or empty restart writes no line | settled point 4 | none | none |
| the CR body is a tree: numbers as numbers, `pullPolicy` quoted | K5, ruling 9 | none | B:render.go:91-95 bare word; list dashes move to two under the key (render.go:97-98) |
| `Custom`'s `apiVersion` and `kind` are quoted | ruling 9 | none | B:render.go:78-79 |
| `regcred` written with no label or annotation, name-only for a remove | K10, K3 | none | none in bytes (it carries neither today) |
| the operator bundle through `Raw`: text as given, stream ends with a newline | K9 | none | the stream gains the final newline the bundle lacks |
| the remove stream is `Refs`: no `application.yml`, no CR | K3 | A:deploy.go:483-489 already names Secrets only; the ConfigMap and Deployment lose their bodies | the CR stops being carried (B's remove is B's step) |
| the registry payload comes from `RegistrySecret` | K11 | A builds the JSON itself and passes it base64 (A:deploy.go:408-419); the bytes are compared at adoption | B:secrets.go:249-276; `DockerHubKey` replaces the empty key |

Each tool's redeploy compares nothing in this step: the first apply after adoption changes every
document (labels, annotations, quotes), so every pod template that changes restarts (the Deployment
template changes only by the container and pod identity split, the probe timings, and the volume
shape; the ownership labels and annotations are on the Deployment, not the pod template).

## Goldens

In `containerart/kubernetes/testdata/`, one fixture per golden, built in `fixtures_test.go`,
shaped like the tools' current output and like the compose and quadlet fixtures, with no import of
either tool; real names and paths are copied as strings. There is no update switch: the text is
written by hand from the tables above and reviewed in the diff (R3b rule). The base64 of a Secret
payload and the JSON of a registry payload are computed once by the executor with `base64` and
`printf` (read-only), and the tests recompute them in Go from the fixture, so a wrong hand-written
line fails. Every line of every golden is one of: a line of a table above, a quoted fixture value,
or a computed base64 payload; the executor lists in the diff which golden line maps to which table
row (the traceability the R4 review asked for).

Every golden is held to `artifacttest`: `CheckKubernetesOwnership` (the ownership labels in `Identity.Labels` order -- managed-by,
product and instance always, solution and developed-by when set -- and
the lib annotation on each owned document; the named exemptions pass only if they carry none),
`CheckAbsent` over `Widening()` and over `HostNetwork()`, and `CheckAbsent(["stringData"])`.
The R5b goldens add `CheckKubernetesPosture` and `CheckAbsent` over `KubernetesWidening()`, and
`CheckAbsent(["defaultMode: 400"])`.

R5a:

| Golden and fixture | Shaped like | What it pins |
| --- | --- | --- |
| `a_secrets.golden`, `fixtureASecrets` | A credentials, stores and image-pull Secrets (A:deploy.go:376-419), `TestRenderFull_ExactDocument` (A:deploy_test.go:87) | `data:` only; keys sorted; each key quoted; base64 values; `type: Opaque` and `kubernetes.io/dockerconfigjson`; the registry key is `DockerHubKey`; five labels, `lib` and `version` annotations |
| `a_storage.golden`, `fixtureAStorage` | A Namespace, PV, PVC, ConfigMap, Service (A:deploy.go:343-358, :424-474, :495-527, :775-790) | Namespace labelled; cluster-wide PV with no `namespace`, `Retain`, NFS `readOnly: true`; PVC `storageClassName: ""`; ConfigMap with `|` blocks and a `|2` block for a text that starts with a space, keys sorted; Service `type: ClusterIP`, `port`, `targetPort`, no name |
| `b_secrets.golden`, `fixtureBSecrets` | B `admin_secret.golden`, `tls_secret.golden`, `docker_registry_secret.golden` (B:internal/k8s/testdata) | admin Secret with the monitor key; TLS Secret `tls.crt` then `tls.key` and the tool annotation `solace-util.sha256` (a 64-character value, B:secrets.go:188) after `lib` and `version`; registry Secret with a named registry |
| `b_operator.golden`, `fixtureBOperator` | B `operator_regcred.golden` and the stream of B:operator.go:153-157 | `regcred` with no label and no annotation; a `Raw` document written as given; a `Raw` namespace document; one `---` between each, one final newline |
| `b_custom.golden`, `fixtureBCustom` | B `k8s_broker_cr.golden`, `k8s_broker_cr_security.golden` (B:internal/render/testdata) | metadata `name` before `namespace`; labels and annotations; quoted `apiVersion` and `kind`; numbers bare (`runAsUser`, `containerPort`); `pullPolicy` quoted; the list dash two under its key |
| `refs.golden`, `fixtureRefs` | A `TestTeardownReversesTheDocumentOrder` and `TestTeardownNamesSecretsOnly` (A:deploy_test.go:983, :1020); B's ownership list | reverse order; the fixture's Namespace and a `Raw` CRD left out; kind, name, namespace only; the PV with no namespace; no data, no labels, no annotations in any document; a stores Secret with no data accepted |

R5b:

| Golden and fixture | Shaped like | What it pins |
| --- | --- | --- |
| `a_deployment_full.golden`, `fixtureADeployment` | A `renderDeployment` (A:deploy.go:530-773), `TestRenderFull_ExactDocument` (A:deploy_test.go:87), `TestStoresVolumeProjectsEverySource` (:638), `TestProbesSplitLivenessFromReadiness` (:697) | replicas; selector `app` only; pod labels; automount; pull secret; node selector; tolerations; affinity tree; pod `runAsUser`, `fsGroup`, seccomp; init container with the full container block and `command` through `StrDollar`; container posture then `runAsUser`, `runAsGroup`, `runAsNonRoot`; port; `TZ` then Java environment; secret directory mounts; config `subPath` mounts; liveness; readiness from `Health`; `requests` and `limits`; volumes: ConfigMap, credentials projected with `0400`, stores projected from two Secrets, libs claim |
| `a_deployment_minimal.golden`, `fixtureAMinimal` | A `TestRenderNoSecretsNoServiceNoTLS` (:384), `TestRenderNoResources` (:816) | zero values write nothing: no `imagePullSecrets`, `nodeSelector`, `tolerations`, `affinity`, `initContainers`, `env`, `resources`, probes, no `imagePullPolicy`; posture, seccomp and automount still written; a container with no mounts has no `volumeMounts` line |
| `a_deployment_image_user.golden`, `fixtureAImageUser` | A `run-as: image` (A:deploy.go:249-251) | zero `RunAs` in both places: no identity line in the pod or container, only the posture and seccomp; `RootWritable` writes no `readOnlyRootFilesystem` |
| `edges_deployment.golden`, `fixtureEdges` | built for the escape rules (K13, K14, S5) | `$` doubled in an env value, a probe token and an init `command`; data keys `123` and `true` and an env name `NO` quoted (each valid for its field: an env name is a variable name, so never `123`); `defaultMode: 0400` bare; `RootReadOnly` writes `readOnlyRootFilesystem: true`; stated `0:0` writes root and no `runAsNonRoot`; `PullPolicy: IfNotPresent`; one pod extra and one container extra, each after its section; a Secret and a ConfigMap data key beginning with `.` |

R5c. No tool writes any of these six kinds, so none is "shaped like" a tool's output. Each is built
for its kind from the Kubernetes API field list of settled point 24 and from `a_deployment_full.golden`
(the pod part is the same text at the kind's depth), and every line is traceable to a row of the
tables of settled points 20 to 24, to the pod and container tables, or to the posture constants:

| Golden and fixture | Built for | What it pins |
| --- | --- | --- |
| `statefulset.golden`, `fixtureStatefulSet` | apps/v1 `StatefulSet` (open 3) | `replicas`, `selector`, `serviceName`, `template`, then `volumeClaimTemplates` with `ReadWriteOnce`, `storage` and a `storageClassName`; a second template with no class writes no class line; the claim template name mounted writable; no `restartPolicy` line; readiness from `Health`; ownership labels on the StatefulSet's metadata only |
| `replicaset.golden`, `fixtureReplicaSet` | apps/v1 `ReplicaSet` | the Deployment body under `kind: ReplicaSet`; a minimal template (zero values write nothing) |
| `daemonset.golden`, `fixtureDaemonSet` | apps/v1 `DaemonSet` | no `replicas` line; `selector` then `template`; a toleration and a node selector in the pod; liveness |
| `job.golden`, `fixtureJob` | batch/v1 `Job` (open 4) | `backoffLimit: 0` (a stated zero is written) and `ttlSecondsAfterFinished`; no `selector`; `restartPolicy: OnFailure` as pod line 2; template labels are the tool's labels only, and a Job with none has no `metadata` under `template`; no `readinessProbe`; a liveness probe |
| `cronjob.golden`, `fixtureCronJob` | batch/v1 `CronJob` (open 4, point 25) | `schedule` quoted, `concurrencyPolicy: Forbid`, `jobTemplate: spec:` holding the Job's lines; `restartPolicy: Never`; the pod `spec` at depth 8, so the posture constants appear indented by 14 (container) and 10 (pod) |
| `pod.golden`, `fixtureBarePod` | core/v1 `Pod` | no `template`: `spec` holds the pod lines at depth 0; `metadata.labels` are the five ownership labels then the tool's; `restartPolicy: Always` stated; readiness from `Health`; the posture constants indented by 6 (container) and 2 (pod) |

Each is held to `CheckKubernetesOwnership`, `CheckKubernetesPosture` (which reads all three depths
by one rule), `CheckAbsent` over `Widening()`, `KubernetesWidening()` and `HostNetwork()`, and
`CheckAbsent(["defaultMode: 400"])`.

## R5 tests

External package `kubernetes_test` (settled point 13). Marker and S8 rules as in R3 and R4: each
refusal row is built around `hunter2` and asserts the message holds neither it nor the whole input,
except for echoed names, keys and fixed-list words, which are pinned where echoed. No test touches
a cluster.

R5a, `containerart/kubernetes/`:

- `manifest_test.go`: `TestRenderGolden` (the six fixtures byte for byte, each twice; one final
  LF; `---` count); `TestRenderOrderAndJoin` (given order kept, one `---`, empty list refused);
  `TestRenderCollectsEveryProblem` (owner, a nil document, a bad secret and a duplicate document in
  one joined error; `errors.As` reaches a `*workload.FieldError` and a `*writer.Error`);
  `TestRenderErrorPrefix` (`kubernetes: Secret "NAME": ...`, `kubernetes: Secret: ...` with the bad
  name not shown, `kubernetes: owner: ...`, `kubernetes: docs[N]: ...`); `TestRenderDuplicates`
  (two documents of one kind, namespace and name refused naming both indexes; same name in two
  namespaces accepted); `TestRenderRefusesNeverEchoesFreeText` (the marker in a Secret value, a
  registry password, a ConfigMap text, an annotation value, a custom body scalar, a `Raw` text:
  absent from every message).
- `meta_test.go`: `TestMetaOrder` (name, namespace, labels, annotations; cluster-wide kinds write
  no namespace); `TestOwnershipLabels` (five in order; three when `Solution` and `DevelopedBy` are
  empty); `TestAnnotations` (lib first, version when set, tool annotations after in order; a
  repeated key, a key under `deploy.solace.com/` and an invalid key refused; a 64-character value
  accepted); `TestUnownedWritesNothing` (a `RegistrySecret` with `Unowned` and a `Raw`);
  `TestNameRules` (Namespace label, Service letter-first, the rest subdomain; the bad name not
  shown).
- `secret_test.go`: `TestSecretDataOnly` (no `stringData`; keys sorted by byte value; each key
  quoted, `"123"` and `"true"` included; the base64 is the standard one); `TestSecretRefusals`
  (empty data, a key that is not a Secret key, `.`, `..`); `TestTLSSecret` (both parts required,
  key order, type); `TestRegistrySecret` (payload recomputed in Go; an empty registry, username or
  password refused; `DockerHubKey` written as given; `Unowned`); `TestDockerHubKey` (the text).
- `objects_test.go`: `TestNamespace`, `TestConfigMap` (keys by `Key` then basename; duplicates
  refused; `Block` shapes and the `|2` indicator; a text that needs `|+` is a quoted string, P8),
  `TestPersistentVolume` (cluster-wide, constants, a bad server or path refused),
  `TestPersistentVolumeClaim`, `TestService` (the type has no default; port rule; selector rules;
  no name line).
- `custom_test.go`: `TestCustomBody` (tree numbers bare, words quoted; empty map refused as the
  writer says); `TestCustomRefusesTypedKinds` (every kind of `typedKinds`, built or not, plus a CRD,
  `ClusterRole` and `ClusterRoleBinding`; the kind is echoed, being a fixed-list word);
  `TestCustomGrammar` (api version and kind); `TestRawText` (written as given, `---` and a kind
  mismatch refused, an invalid byte refused); `TestRawInRender` (carries no label).
- `refs_test.go`: `TestRefsReverseOrder`, `TestRefsNameOnly` (no data, label or annotation byte of
  any document; the marker in a Secret value never appears), `TestRefsLeavesOutNamespace`,
  `TestRefsLeavesOutCRD` (as `Raw`; a `Raw` with an unreadable kind refused), `TestRefsAcceptsEmptySecret`,
  `TestRefsClusterWide`.
- `objects_list_test.go`: `TestObjects` (kind, name, namespace, `ClusterWide` for Namespace and PV,
  `Size` equal to the written document length, `Raw` not listed, the same errors as `Render`),
  `TestObjectLimit` (the constant).
- `fixtures_test.go`: the fixtures, `marker`, helpers, the golden list.
- `golden_test.go`: `TestGoldenArtifactChecks` (every checked item in "Goldens").

Other packages:

- `internal/libver/libver_test.go` (new): `TestUnstampedIsDevel` (`Annotation()` is
  `go-deploy-devel`), `TestStampedValue` (`annotation("v1.4.0")` is `go-deploy-v1.4.0`).
- `containerart/workload/names_test.go`: `TestValidDNSSubdomain` (a dotted subdomain of labels
  passes; empty, an upper-case letter, `_`, a leading or trailing `.` or `-`, a part over 63 and a
  name over 253 fail).
- `containerart/workload/files_test.go`: `TestValidDataKey` (the existing rows under the exported
  name).
- `containerart/artifacttest/artifacttest_test.go`: `TestCheckKubernetesOwnership` (a document
  missing a label, one with the labels out of order, one without `lib`, a named exemption that
  carries a label, and a `Raw` exemption that passes; a stream of one document).

R5b, `containerart/kubernetes/`:

- `deployment_test.go`: `TestDeploymentGolden` (the four fixtures byte for byte, twice);
  `TestPostureBytes` (the written container, seccomp and automount bytes equal the `posture`
  constants); `TestDeploymentLineOrder` (a fixture with every field set: the pod and container
  positions of the tables); `TestDeploymentZeroValues` (each optional field at its zero value
  removes exactly its lines); `TestDeploymentRestart` (empty and `Always` write no line;
  `OnFailure` and `Never` refused through `ValidKubeRestart("Deployment", ...)`); `TestDeploymentReplicasAndSelector` (0 and
  negative refused; a selector key repeated by `Spec.Labels` refused; the template labels are the
  selector then the tool's labels, no ownership label); `TestDeploymentErrorPrefix` and
  `TestDeploymentCollectsEveryProblem`; `TestDeploymentRefusesNeverEchoesFreeText` (the marker in an
  env value, a label value, a config text, an image part, an extra value, a probe token).
- `container_test.go`: `TestContainerIdentity` (the container block carries `runAsUser`,
  `runAsGroup`, `runAsNonRoot` for a uid other than 0; a stated `0:0` writes root and none; a zero
  `RunAs` writes none; `Placement.RunAs` writes `runAsUser` and `fsGroup` only); `TestContainerEnv` (`TZ`
  first, `$` doubled, names quoted, `TZ` also in `Env` refused by `Spec.Check`);
  `TestContainerPorts` (container port from the container side, protocol upper-cased,
  host different from container refused, an IP or a range refused); `TestContainerResources` (cpu,
  memory, requests equal limits; neither writes nothing; a bare `m` memory refused;
  `ValidKubeCPU` rows `500m`, `2`, `0.5` pass and `m`, `0` and `1x` fail); `TestContainerPullPolicy`
  (K1: set writes it, empty writes nothing).
- `volumes_test.go`: `TestSecretVolumeProjected` (one volume per `Volume`, one source per Secret
  name in first-appearance order, items `key` and `path`, `defaultMode: 0400`, one mount
  `readOnly: true` at the shared directory); `TestSecretVolumeRefusals` (targets in two directories,
  two basenames equal, a mount path used twice: each refused at `Spec.Check` and by the renderer, the
  path not shown); `TestConfigMapMounts` (`subPath` is the key, `mountPath` the target,
  `readOnly`); `TestConfigNamesRequired` (ConfigMap name and volume required with configs and refused
  without); `TestConfigMapMatchesDeployment` (no ConfigMap document, one in another namespace, and
  one with other keys each refused, by `Manifest.Render`); `TestPodVolumes` (a claim and an `emptyDir: {}`; unknown volume and duplicate name
  refused; a mount is `readOnly` unless `Writable`).
- `probe_test.go`: `TestReadinessFromHealth` (command, period, timeout, failure threshold; no initial
  delay and no start period, open 2; a `$` doubled); `TestLiveness` (tcp port, delays; bad port
  refused); `TestNoHealthNoReadiness`.
- `extras_test.go`: `TestExtrasPosition` (pod extras last in the pod, container extras last in the
  container, given order); `TestExtrasDenied` (every key of `KubernetesPodExtraKeys()` and
  `KubernetesContainerExtraKeys()` refused with its sentence and the key echoed, `nodeSelector`
  and `affinity` included; a key that differs only in case passes, since Kubernetes keys are case
  sensitive); `TestExtrasAllowed` (`terminationGracePeriodSeconds`, `dnsPolicy`, `workingDir`);
  `TestExtrasKeyGrammar` (empty key, a key the writer refuses, not shown); `TestExtrasValueGrammar`
  (a control character; an `Interp` node refused by the dialect); `TestExtrasRepeat` (a repeated key
  refused).
- `pod_test.go`: `TestPodPlacement` (node selector sorted and quoted, bad keys and values refused);
  `TestTolerations` (operator stated, empty one refused, effect omitted when empty, seconds);
  `TestAffinityTree` (a nested tree written; an empty `{}` kept; a bad node refused as a
  `*writer.Error`); `TestImagePullSecrets`; `TestInitContainers` (the full posture on each init
  container, `command` through `StrDollar`, an init problem carries `init[N].`).
- `deployment_golden_test.go`: `TestDeploymentGoldenArtifactChecks` (every checked item in
  "Goldens", including the posture block once per container).
- `template_test.go`: `TestTemplateKindSwitch` (the one R5b kind builds; an unknown `templateKind`
  is refused by the private builder's test, so R5c's cases are added with their own rows).

R5c, `containerart/kubernetes/`:

- `statefulset_test.go`: `TestStatefulSetGolden`; `TestStatefulSetServiceName` (optional: empty writes no line; set, a DNS
  label, not echoed); no claim templates writes no `volumeClaimTemplates`; `TestClaimTemplates` (`ReadWriteOnce` stated, storage quantity checked, a class
  written only when set, names unique and not shared with a volume name, a bad name not shown, the
  template mountable through `Mounts`, an unknown mount refused); `TestStatefulSetSelector` and
  `TestStatefulSetRestart` (empty and `Always` write no line, `Never` refused).
- `workloads_test.go`: `TestReplicaSetGolden`, `TestDaemonSetGolden` (no `replicas`, a replicas
  field cannot be set), `TestPodGolden`; `TestPodMetadata` (ownership labels then tool labels on the
  Pod, annotations present, no `template`); `TestPodRestart` (each of the three words written, empty
  writes nothing, `Always` stated is written); `TestSelectorKinds` (ReplicaSet and DaemonSet apply the
  selector rule of point 20, repeated keys refused).
- `jobs_test.go`: `TestJobGolden`, `TestCronJobGolden`; `TestJobRestart` (`OnFailure` and `Never`
  written as pod line 2; empty refused with the sentence of point 21; `Always` refused through
  `ValidKubeRestart`); `TestJobRefusesHealth` (`Spec.Health` set refused, not echoed; a liveness
  probe accepted); `TestJobRunPolicy` (nil writes nothing, a stated 0 is written, below 0 refused,
  for `BackoffLimit` and `TTLSecondsAfterFinished`); `TestJobTemplateLabels` (no selector written, a
  Job with no tool labels writes no `metadata` under `template`); `TestCronJobSchedule` (five fields
  and the seven `@` macros pass; empty, four fields, six fields, `CRON_TZ=` and `TZ=` prefixes, a
  control character and a quote fail; the value is not echoed); `TestCronJobConcurrency` (the three
  words pass, another refused, empty writes nothing); `TestCronJobNames` (a name over 52 characters
  refused, a Job's name a DNS label).
- `kinds_golden_test.go`: `TestKindGoldens` (the six goldens byte for byte, twice, and every checked
  item of "Goldens", the posture block read at depths 6, 10 and 2); `TestKindsRefusedByCustom`
  (`Custom` refuses each of the seven kind names, built since R5b and R5c, and the eleven not yet
  built).
- `containerart/artifacttest/artifacttest_test.go` gains `TestCheckKubernetesPostureDepths` (a
  hand-written CronJob and Pod document pass at their depths and fail with the block shifted by
  two); `internal/posture/posture_test.go` is unchanged.
- `containerart/workload/words_test.go` gains `TestValidKubeRestartEmptyPerKind` (pins that the empty
  word is accepted for all seven kinds, which the Job and CronJob check relies on).

Other packages (R5b):

- `internal/posture/posture_test.go`: `TestKubernetesLines` (the constants), `TestKubernetesPodExtra`
  and `TestKubernetesContainerExtra` (each key of the list in "The pod and container deny lists" is
  denied with its group sentence; a key outside it passes; an empty key is denied), `TestKubernetesKeys`
  (the key lists are fresh slices), `TestKubernetesCheckedAgainst`.
- `containerart/workload/spec_test.go`: `TestSpecCheckKubernetesFiles` (the Kubernetes rules of open
  3: secrets of one volume in two directories; a basename repeated; a ConfigMap key repeated; a mount
  path used twice; a container port with an IP or a range), accepted on compose and quadlet where
  they do not apply.
- `containerart/workload/limits_test.go`: `TestValidKubeCPU`.
- `containerart/workload/files_test.go`: `TestCheckContainerPath`.
- `containerart/artifacttest/artifacttest_test.go`: `TestCheckKubernetesPosture` (missing, doubled
  (counted by the first line, as `CheckComposePosture`), deeper-indented, incomplete, a container
  without it, an init container without it, a missing seccomp or automount line all fail; a clean
  Deployment passes; a `Raw` vendor document is not passed to it),
  `TestKubernetesWidening` (every spelling caught, a fresh slice each call). The posture rows are
  written for relative indent: a Deployment-depth document is read at indent 6 and a synthetic one
  at another depth passes by the same rule.

## R5 coverage

Floor 99.8%, the R5a total (2026-12-05; R4 was the same). Each new statement is reached by the tests above, including
each refusal, each position of the tables and each document kind; a branch no test reaches is not
written, and a drop is reported with the number and cause. `libver`'s one variable is covered by
the two tests above.

## R5 docs, in the same step

R5a, R5b and R5c each update their own part:

- `docs/test.md`: a `containerart/kubernetes` section (every test with its source: `new`, or the
  tool test or golden it is shaped like); the changed `workload`, `internal/posture`, `artifacttest`
  and `libver` rows; summary line and totals (the agent counts exactly); the Coverage line after the
  owner reports the total.
- `docs/developer.md`: R5a, R5b and R5c rows in the build table; `kubernetes` under the package layout
  with an "add a Kubernetes document" and an "add a pod or container key" walkthrough (the table row,
  the golden, the posture list entry); the rules for shared code gain the `libver` exception to "no
  globals" with its reason; the paragraph at lines 298-299 that says the Kubernetes spellings
  "stay in solmq-conn-util, the only tool that renders a pod itself" is corrected (the drift this
  step ends): `artifacttest` holds them.
- `docs/design/2026-11-17-container-description.md`: status line says R5 shipped; section 3.1 notes
  the shipped names (`Template` and the seven kinds in place of the flat `Deployment`, `Placement`
  for the draft's `Pod` struct, `Setting` as compose, `CPU string`, `Init`, no `Readiness`, the
  Service port rule); section 5.4 gains the secret and config mount layout and the readiness mapping; section 6
  gains the Kubernetes cross-field rules and the corrected pod deny list; section 8.1 records the
  owner's answers to open points 1 to 4, the per-kind restart and probe rules (settled points
  21 and 22) and the per-kind bodies (point 24); K6's line records that the seven workload kinds
  shipped in R5b and R5c and the eleven others wait.
- `docs/smoke.md`: an R5 section, "not yet run" like R3 and R4, below.
- Design note 2026-11-15 section 11: a pointer to this plan; `docs/todo.md` item 10's note on the
  lib annotation, if it lists one. `docs/consuming.md`: one sentence that a stamped `libver` is the
  tool's build task, not M's. README: the `kubernetes` row. The parity doc: no change.

### R5 smoke (hand checks M cannot run)

Apply the goldens to a real cluster (a scratch namespace; copy the golden and edit the values).
Kubernetes 1.30 is the release the pod deny list is checked against; run each row on the oldest
cluster each tool supports as well.

- [ ] `defaultMode: 0400` (K14): a Secret mounted by `a_deployment_full.golden` shows mode 0440 and
      group `fsGroup` in `kubectl exec ... stat` (the kubelet adds group read for `fsGroup`,
      A:deploy.go:242-245), and the run-as user reads it.
- [ ] `$$` in an exec readiness probe (K13): set `Health.Test` to `sh`, `-c`, `exit ${UNSET:-0}`,
      which M writes as `$${UNSET:-0}`. The pod turns Ready only if the kubelet reads `$$` as one
      `$` (else `sh` gets `<pid>{UNSET:-0}` and the probe fails); a failing probe means the rule is
      revisited before any tag.
- [ ] A projected volume with two Secrets as sources and one directory mount (settled point 9)
      shows each item under its path, and a key a Secret lacks fails the pod at start.
- [ ] A `data:`-only Secret applied over a `stringData` one (A's existing Secret) leaves no stale
      key (K2's reason, not checked on an engine).
- [ ] An image-pull Secret keyed by `https://index.docker.io/v1/` pulls from Docker Hub (K11).
- [ ] Labels and annotations on the PV, the Namespace and every owned object; `kubectl get -l
      services.solace.com/product=<tool>` lists them; the lib annotation reads as stamped.
- [ ] A quoted `apiVersion` and `kind` and numbers in B's custom resource apply against the
      operator's CRD (K5).
- [ ] `readOnlyRootFilesystem: true`: the container starts with the image's writable paths declared
      as volumes, and `touch /x` fails.
- [ ] `Refs` output applies as a delete (`kubectl delete -f -`) on a deployed set, in reverse order,
      leaving the namespace (K3).
- [ ] R5c: apply each of `statefulset.golden`, `replicaset.golden`, `daemonset.golden`, `job.golden`,
      `cronjob.golden` and `pod.golden` (an image the tool runs, edited values) to a scratch
      namespace. The StatefulSet creates one claim per template per replica and each pod mounts its
      own; the ReplicaSet and DaemonSet start their pods; a pod of each is read-only-rooted and
      posture-clean (`kubectl get -o yaml` shows the constants).
- [ ] A Job's template with `restartPolicy` left out is refused by the API (the reason for settled
      point 21), and `job.golden` completes with `OnFailure`; `backoffLimit: 0` fails the Job on the
      first failed pod; `ttlSecondsAfterFinished` removes the finished Job.
- [ ] `cronjob.golden` with a one-minute schedule creates Jobs; `concurrencyPolicy: Forbid` skips an
      overlapping run; the 52-character name limit is the API's (point 23).
- [ ] A bare `pod.golden` with a readiness probe becomes Ready, and a Service selecting its tool
      label routes to it.
- [ ] The `Retain` PV with `readOnly: true` NFS and the claim's `storageClassName: ""` bind
      (A:deploy.go:435-451); the apply output on a second deploy reads `configured` once for the
      labels (K7, A's warning is A's step).

## R5 not in this step

The eleven other kinds of K6 (open 1, answer B: the seven workload kinds are built; each of the
eleven gets a step), the Job and CronJob fields beyond open 4 (`completions`, `parallelism`,
`activeDeadlineSeconds`, `suspend`, history limits, `startingDeadlineSeconds`, `timeZone`), the
StatefulSet fields beyond open 3 (`podManagementPolicy`, `updateStrategy`,
`persistentVolumeClaimRetentionPolicy`, `ordinals`), a headless Service (`clusterIP: None` on
`Service`) for a StatefulSet's governing Service, a `selector` override for a Job (`manualSelector`), a command or
`args` field for the main container (a tool that needs one adds it), `hostPort`, an HTTP or startup
probe (K18), a second Service port, tool labels on a Namespace and the `pod-security.kubernetes.io/`
prefix, `Refs` of vendor text beyond the stated kind (B's bundle handling is B's adoption step), the
apply method's refusal over `ObjectLimit` and `generate`'s warning (the `kube` client, K16), the
Secret create or compare (S7, the tool), `outfile` and any write, A's PV warning (K7, A's step),
stamping the link-time variable in a script (init-devops skeleton and each tool's `dev.sh` at
adoption), a CRD, cluster roles, any tool change or golden of A or B, a tag.

## R5 effect on the tools

None in this step: no tool imports `kubernetes`, and `kube.NamespaceManifest` keeps its text. At
adoption (one commit per tool on `adopt-go-deploy-utility`, both tools in the same step) A replaces
`internal/deploy`'s writer with a `Manifest`, its Secrets with `Secret` and `RegistrySecret`, the
Deployment with a `Spec`, a `Template` and a `Deployment`, and its teardown with `Manifest.Refs`; it keeps its
payloads, `storeSources`, the libs shell text, the spread choice and the affinity conversion (K12).
B replaces `secretManifest`, `joinManifests`, `joinYAMLDocs` and the CR text with `Secret`,
`TLSSecret`, `RegistrySecret`, `Manifest` and `Custom`, uses `Raw` for the bundle and `regcred`
(unowned), and drops its CRD delete (K4). Both regenerate every golden (the table above lists every
changed line) and add `-X` to the build task through the init-devops skeleton. Neither passes
extras that M denies: A's `nodeSelector`, tolerations and affinity are `Placement` fields.

## R5 verification (the owner runs them)

For each of R5a, R5b and R5c, after its executor reports:

1. `./scripts/dev.sh all scan`
2. `./scripts/dev.sh cov`; compare with 99.8%.

Commit headlines when the gates pass:

- R5a: `add the Kubernetes documents with ownership labels, the lib annotation, name-only
  references and goldens shaped like both tools' objects`
- R5b: `add the Kubernetes pod builder and Deployment with the hardening lines, pod and container
  deny lists, and goldens shaped like A's manifest`
- R5c: `add the StatefulSet, ReplicaSet, DaemonSet, Job, CronJob and Pod kinds on the pod builder,
  with per-kind restart and probe rules and goldens built for each kind`
