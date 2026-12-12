package quadlet_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hafio/go-deploy-utility/containerart/quadlet"
	"github.com/hafio/go-deploy-utility/containerart/workload"
)

// marker stands for a secret pasted into a value. No error message may echo it.
const marker = "hunter2"

// golden is one fixture with the file in testdata it renders to, and the podman release
// its [Container] keys are held to (CheckQuadletKeys).
type golden struct {
	name  string
	floor string
	unit  quadlet.Unit
}

// goldens lists the six fixtures in the order of the golden table of the R4 plan, then
// the fixture of plan AG.
func goldens() []golden {
	return []golden{
		{"a_full", "4.5", fixtureAFull()},
		{"a_minimal", "4.5", fixtureAMinimal()},
		{"b_primary", "4.7", fixtureBPrimary()},
		{"b_host", "4.7", fixtureBHost()},
		{"edges", "5.6", fixtureEdges()},
		{"lean_rootful", "5.6", fixtureLeanRootful()},
		{"hosts_cpu", "4.5", fixtureHostsCPU()},
	}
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

// runAs states a numeric user for a fixture.
func runAs(s string) workload.RunAs {
	r, _ := workload.ParseRunAs(s)
	return r
}

// connectorIdentity is A's identity: the same four values on every A fixture. Version
// is read on Kubernetes only, so no unit shows it.
func connectorIdentity() workload.Identity {
	return workload.Identity{
		Tool:        "solmq-conn-util",
		Instance:    "primary",
		Solution:    "messaging",
		DevelopedBy: "professional-services",
		Version:     "1.2.3",
	}
}

// connectorImage is A's image.
func connectorImage() workload.Image {
	return workload.Image{Repository: "solace/solace-pubsub-connector-ibmmq", Tag: "2.13.0"}
}

// connectorDescription is A's description line.
const connectorDescription = "Solace PubSub+ Connector for IBM MQ (solmq-connector)"

// brokerIdentity is B's identity for the primary and the monitor fixtures.
func brokerIdentity(instance string) workload.Identity {
	return workload.Identity{
		Tool:        "solace-util",
		Instance:    instance,
		Solution:    "event-broker",
		DevelopedBy: "professional-services",
	}
}

// brokerImage is B's image.
func brokerImage() workload.Image {
	return workload.Image{Registry: "registry.example.com", Repository: "solace-pubsub-standard", Tag: "10.26.0.8755"}
}

// brokerUlimits are B's three limits: nofile as a soft:hard pair, memlock and core
// unlimited.
func brokerUlimits() []workload.Ulimit {
	return []workload.Ulimit{
		{Name: "nofile", Soft: 2448, Hard: 1048576},
		{Name: "memlock", Soft: -1, Hard: -1},
		{Name: "core", Soft: -1, Hard: -1},
	}
}

// brokerMount is B's data directory, private to the container.
func brokerMount() workload.Mount {
	return workload.Mount{Source: "/opt/solace/data", Target: "/var/lib/solace", Writable: true, Relabel: workload.RelabelPrivate}
}

// brokerSecrets are B's three podman secrets.
func brokerSecrets() []workload.Secret {
	return []workload.Secret{
		{Name: "solace-admin-password", Target: "/mnt/secrets/username_admin_password"},
		{Name: "solace-redundancy-psk", Target: "/mnt/secrets/redundancy_authentication_presharedkey_key"},
		{Name: "solace-tls-servercertificate", Target: "/mnt/certs/server/tls.pem"},
	}
}

// fixtureAFull is shaped like A's full unit: a stated run-as, read-only root, a time
// zone and a JVM option, two published ports, two credentials, three configs, one
// read-only mount, A's probe with its timings (P3), two tool labels and the digest.
func fixtureAFull() quadlet.Unit {
	return quadlet.Unit{
		Description: connectorDescription,
		Spec: workload.Spec{
			Identity: connectorIdentity(),
			Name:     "solmq-connector",
			Image:    connectorImage(),
			RunAs:    runAs("1000:0"),
			Root:     workload.RootReadOnly,
			Timezone: "Asia/Singapore",
			Env: []workload.EnvVar{
				{Name: "JAVA_TOOL_OPTIONS", Value: "-Dcom.ibm.mq.cfg.useIBMCipherMappings=false"},
			},
			Ports: []workload.Port{
				{Host: "8090", Container: "8090"},
				{Host: "8080", Container: "8091"},
			},
			Secrets: []workload.Secret{
				{Name: "solmq-connector-MQ_CONN_1_USER", Target: "/app/external/var/secrets/MQ_CONN_1_USER"},
				{Name: "solmq-connector-MQ_CONN_1_PASSWORD", Target: "/app/external/var/secrets/MQ_CONN_1_PASSWORD"},
			},
			Configs: []workload.Config{
				{
					Name:    "solmq-connector-application.yml",
					Target:  "/app/external/spring/config/application.yml",
					Content: "server:\n  port: 8090\n",
				},
				{
					Name:    "solmq-connector-status-script",
					Target:  "/app/external/.status-script",
					Content: "#!/bin/sh\nexit 0\n",
				},
				{
					Name:    "solmq-connector-logback",
					Target:  "/app/external/logback.xml",
					Content: "<configuration/>\n",
				},
			},
			Mounts: []workload.Mount{{Source: "/abs/libs", Target: "/app/external/libs"}},
			Health: &workload.Health{
				Test:        []string{"sh", "/app/external/.status-script", "--health"},
				Interval:    10 * time.Second,
				Timeout:     5 * time.Second,
				Retries:     3,
				StartPeriod: 60 * time.Second,
			},
			Labels: []workload.Label{
				{Key: "solace-connector/le-mode", Value: "active_active"},
				{Key: "solace-connector/role", Value: "active"},
			},
			Digest: workload.DigestLabel{Key: "solace-connector/deploy-sha256", EnvVar: "DEPLOY_DIGEST"},
		},
	}
}

// fixtureAMinimal is A with no credentials, no ports, no probe and the zero RunAs: the
// zero values write nothing, and the deploy digest is the one tool label after the two
// that A writes.
func fixtureAMinimal() quadlet.Unit {
	return quadlet.Unit{
		Description: connectorDescription,
		Spec: workload.Spec{
			Identity: connectorIdentity(),
			Name:     "solmq-connector",
			Image:    connectorImage(),
			Root:     workload.RootWritable,
			Configs: []workload.Config{
				{
					Name:    "solmq-connector-application.yml",
					Target:  "/app/external/spring/config/application.yml",
					Content: "server:\n  port: 8090\n",
				},
			},
			Labels: []workload.Label{
				{Key: "solace-connector/le-mode", Value: "standalone"},
				{Key: "solace-connector/role", Value: "active"},
			},
			Digest: workload.DigestLabel{Key: "solace-connector/deploy-sha256"},
		},
	}
}

// fixtureBPrimary is shaped like B's primary broker unit: host name, a CPU list and a
// memory cap on PodmanArgs, shared memory, three ulimits, seven published ports with
// an address and a range, one private data mount, a long environment, three podman
// secrets and the digest label. The probe is left out, as in B's golden.
func fixtureBPrimary() quadlet.Unit {
	return quadlet.Unit{
		Description: "Solace PubSub+ Event Broker (solace-primary, nodetype=message_routing)",
		Spec: workload.Spec{
			Identity: brokerIdentity("primary"),
			Name:     "solace",
			Image:    brokerImage(),
			HostName: "solace-primary",
			RunAs:    runAs("1000:0"),
			Root:     workload.RootWritable,
			Env: []workload.EnvVar{
				{Name: "routername", Value: "solace-primary"},
				{Name: "nodetype", Value: "message_routing"},
				{Name: "redundancy_activestandbyrole", Value: "primary"},
				{Name: "redundancy_enable", Value: "yes"},
				{Name: "configsync_enable", Value: "yes"},
				{Name: "redundancy_group_node_primary_connectvia", Value: "10.0.0.11"},
				{Name: "redundancy_group_node_primary_nodetype", Value: "message_routing"},
				{Name: "tls_servercertificate_filepath", Value: "/mnt/certs/server/tls.pem"},
				{Name: "system_scaling_maxconnectioncount", Value: "1000"},
				{Name: "username_admin_passwordfilepath", Value: "/mnt/secrets/username_admin_password"},
			},
			Ports: []workload.Port{
				{Host: "8080", Container: "8080"},
				{Host: "1943", Container: "1943"},
				{Host: "55555", Container: "55555"},
				{Host: "55443", Container: "55443"},
				{Host: "8300-8302", Container: "8300-8302"},
				{Host: "8741", Container: "8741"},
				{IP: "127.0.0.1", Host: "2222", Container: "2222", Protocol: "tcp"},
			},
			Memory:  "6898m",
			CPUSet:  "0-1",
			ShmSize: "2g",
			Ulimits: brokerUlimits(),
			Secrets: brokerSecrets(),
			Mounts:  []workload.Mount{brokerMount()},
			Labels:  []workload.Label{{Key: "solace-util.role", Value: "primary"}},
			Digest:  workload.DigestLabel{Key: "solace-util.deploy-sha256"},
		},
	}
}

// fixtureBHost is B's monitor with host networking: the spec carries ports, which a host
// network drops, and the unit holds the one Network=host line.
func fixtureBHost() quadlet.Unit {
	return quadlet.Unit{
		Description: "Solace PubSub+ Event Broker (solace-monitor, nodetype=monitoring)",
		Spec: workload.Spec{
			Identity: brokerIdentity("monitor"),
			Name:     "solace",
			Image:    brokerImage(),
			HostName: "solace-monitor",
			RunAs:    runAs("1000:0"),
			Root:     workload.RootWritable,
			Env: []workload.EnvVar{
				{Name: "routername", Value: "solace-monitor"},
				{Name: "nodetype", Value: "monitoring"},
				{Name: "redundancy_enable", Value: "yes"},
				{Name: "configsync_enable", Value: "yes"},
			},
			Ports: []workload.Port{
				{Host: "8080", Container: "8080"},
				{Host: "55555", Container: "55555"},
			},
			Network: "host",
			Memory:  "2g",
			CPUSet:  "0",
			ShmSize: "2g",
			Ulimits: brokerUlimits(),
			Secrets: brokerSecrets()[:1],
			Mounts:  []workload.Mount{brokerMount()},
		},
	}
}

// fixtureEdges is built for the escape rules: environment values with a quote, a
// backslash, a percent sign, a dollar sign and nothing at all (a tab and a line break
// are refused earlier, by workload.CheckText), a label value with '%' and '$', '%' in
// the description, the probe, a secret target and a mount source, two Tmpfs extras with
// '%' in the second, restart on-failure and four ulimits that cover each way a limit is
// spelled.
func fixtureEdges() quadlet.Unit {
	return quadlet.Unit{
		Description: "Edge 100% case (edge-case)",
		Spec: workload.Spec{
			Identity: workload.Identity{Tool: "edge-tool", Instance: "edge", Solution: "demo"},
			Name:     "edge-case",
			Image:    workload.Image{Repository: "library/app", Tag: "1.0"},
			Restart:  "on-failure",
			Root:     workload.RootReadOnly,
			Env: []workload.EnvVar{
				{Name: "QUOTED", Value: `say "hi" \ done`},
				{Name: "PERCENT", Value: "100% sure"},
				{Name: "DOLLAR", Value: "$HOME and ${PATH}"},
				{Name: "EMPTY", Value: ""},
			},
			Ulimits: []workload.Ulimit{
				{Name: "nofile", Soft: 1024, Hard: 4096},
				{Name: "nproc", Soft: 512, Hard: 512},
				{Name: "core", Soft: -1, Hard: -1},
				{Name: "stack", Soft: 1024, Hard: -1},
			},
			Secrets: []workload.Secret{{Name: "edge-secret", Target: "/run/edge/%t/secret"}},
			Configs: []workload.Config{{Name: "edge-config", Target: "/etc/edge/config.txt", Content: "alpha\n"}},
			Mounts:  []workload.Mount{{Source: "/srv/edge/100%/data", Target: "/data/edge"}},
			Health: &workload.Health{
				Test:     []string{"curl", "-fsS", "http://localhost:8080/a%20b"},
				Interval: 20 * time.Second,
				Timeout:  5 * time.Second,
				Retries:  2,
			},
			Labels: []workload.Label{{Key: "example.com/rate", Value: "100% of $HOME"}},
		},
		Extra: []quadlet.Setting{
			{Key: "Tmpfs", Value: "/tmp:rw,size=64m"},
			{Key: "Tmpfs", Value: "/run/app%x:size=1m"},
		},
	}
}

// fixtureLeanRootful is the Q11, C2 and S4 case: a rootful unit, no solution or
// developer so three ownership labels, a pull policy, the pasta network with a port, a
// writable mount with the shared relabel, a probe with no start period, restart
// on-failure, and no tool label and no digest.
func fixtureLeanRootful() quadlet.Unit {
	return quadlet.Unit{
		Description: "Solace PubSub+ lean unit (solace-lean)",
		Rootful:     true,
		Spec: workload.Spec{
			Identity:   workload.Identity{Tool: "solace-util", Instance: "lean"},
			Name:       "solace-lean",
			Image:      workload.Image{Registry: "ghcr.io", Repository: "solace/pubsubplus-standard", Tag: "10.9.1"},
			PullPolicy: "newer",
			Restart:    "on-failure",
			Root:       workload.RootWritable,
			Ports:      []workload.Port{{Host: "8080", Container: "8080"}},
			Network:    "pasta",
			Mounts: []workload.Mount{
				{Source: "/opt/solace/data", Target: "/usr/sw/data", Writable: true, Relabel: workload.RelabelShared},
			},
			Health: &workload.Health{
				Test:     []string{"curl", "-fsS", "http://localhost:8080/health"},
				Interval: 15 * time.Second,
				Timeout:  5 * time.Second,
				Retries:  3,
			},
		},
	}
}

// fixtureHostsCPU is the plan AG case: a CPU count beside a CPU list and a memory cap,
// extra hosts with two names to one IPv4 address, an IPv6 address and host-gateway, two
// environment names with '-' and '.', and an empty network, which writes
// Network=private.
func fixtureHostsCPU() quadlet.Unit {
	return quadlet.Unit{
		Description: "Solace PubSub+ Event Broker (solace-hosts)",
		Spec: workload.Spec{
			Identity: workload.Identity{Tool: "solace-util", Instance: "hosts"},
			Name:     "solace-hosts",
			Image:    brokerImage(),
			Root:     workload.RootWritable,
			Env: []workload.EnvVar{
				{Name: "redundancy_group_node_solace-primary_connectvia", Value: "solace-primary"},
				{Name: "logging.level", Value: "debug"},
			},
			Ports:  []workload.Port{{Host: "8080", Container: "8080"}},
			Memory: "2g",
			CPU:    "1.5",
			CPUSet: "0-3",
			ExtraHosts: []workload.ExtraHost{
				{IP: "10.0.0.5", Hostnames: []string{"mq1.internal", "mq1"}},
				{IP: "2001:db8::10", Hostnames: []string{"mq2.internal"}},
				{IP: workload.HostGateway, Hostnames: []string{"host.containers.internal"}},
			},
		},
	}
}
