package envblocktest

// sampleValues returns the value of every key of envblock.Tree except the lists, keyed by tree
// path. Each value passes envblock's own check where one exists, which the tests of this
// package hold. A credential pair holds one of its two keys and leaves the other empty, since
// envblock refuses both set; for the same reason the image-pull Secret is empty, since envblock
// refuses it beside the image's registry account. It is a fresh map on every call.
func sampleValues() map[string]any {
	list := []struct {
		path  string
		value any
	}{
		{"image.registry", "registry.example.com"},
		{"image.name", "team/app"},
		{"image.tag", "1.0.0"},
		{"image.user", "svc"},
		{"image.userEnv", ""},
		{"image.pass", ""},
		{"image.passEnv", "REG_PASS"},
		{"timezone", "UTC"},
		{"extraHosts[].ip", "10.0.0.5"},
		{"extraHosts[].hostnames", []string{"mq1.internal"}},

		{"docker.cli", "docker"},
		{"docker.compose", "plugin"},
		{"docker.context", "remote"},
		{"docker.projectName", "app_stack"},
		{"docker.name", "app"},
		{"docker.restart", "unless-stopped"},
		{"docker.imagePullPolicy", "missing"},
		{"docker.runAs", "1000:1000"},
		{"docker.readOnlyRoot", true},
		{"docker.network.mode", "bridge"},
		{"docker.network.ports", []string{"8080:8080"}},
		{"docker.resources.memory", "512m"},
		{"docker.resources.cpu", "1.5"},
		{"docker.resources.cpuset", "0-1"},
		{"docker.healthCheck.enabled", true},
		{"docker.healthCheck.cmd", []string{"/usr/bin/check", "--quiet"}},
		{"docker.healthCheck.interval", "30s"},
		{"docker.healthCheck.timeout", "5s"},
		{"docker.healthCheck.startPeriod", "10s"},
		{"docker.healthCheck.retries", 3},

		{"podman.cli", "podman"},
		{"podman.rootful", false},
		{"podman.name", "app"},
		{"podman.restart", "always"},
		{"podman.imagePullPolicy", "missing"},
		{"podman.runAs", "1000:1000"},
		{"podman.readOnlyRoot", true},
		{"podman.network.mode", "bridge"},
		{"podman.network.ports", []string{"8080:8080"}},
		{"podman.resources.memory", "512m"},
		{"podman.resources.cpu", "1.5"},
		{"podman.resources.cpuset", "0-1"},
		{"podman.healthCheck.enabled", true},
		{"podman.healthCheck.cmd", []string{"/usr/bin/check", "--quiet"}},
		{"podman.healthCheck.interval", "30s"},
		{"podman.healthCheck.timeout", "5s"},
		{"podman.healthCheck.startPeriod", "10s"},
		{"podman.healthCheck.retries", 3},

		{"kubernetes.cli", "kubectl"},
		{"kubernetes.contextFile", "/etc/kube/config"},
		{"kubernetes.context", "remote"},
		{"kubernetes.name", "app"},
		{"kubernetes.namespace", "apps"},
		{"kubernetes.imagePullPolicy", "IfNotPresent"},
		{"kubernetes.replicas", 2},
		{"kubernetes.resources.memory", "512Mi"},
		{"kubernetes.resources.cpu", "500m"},
		{"kubernetes.secrets.credentials.existing", "app-credentials"},
		{"kubernetes.secrets.imagePull.existing", ""},
		{"kubernetes.securityContext.runAsUser", "1000"},
		{"kubernetes.securityContext.fsGroup", "1000"},
		{"kubernetes.containerSecurity.runAsUser", "1000"},
		{"kubernetes.containerSecurity.runAsGroup", "1000"},
		{"kubernetes.containerSecurity.readOnlyRootFilesystem", true},
		{"kubernetes.placement.spread", "none"},
		{"kubernetes.service.type", "ClusterIP"},
		{"kubernetes.service.ports[].name", "http"},
		{"kubernetes.service.ports[].port", 8080},
		{"kubernetes.service.ports[].targetPort", 8080},
		{"kubernetes.service.ports[].protocol", "TCP"},
	}
	m := make(map[string]any, len(list))
	for _, e := range list {
		m[e.path] = e.value
	}
	return m
}
