package compose_test

import (
	"time"

	"github.com/hafio/go-deploy-utility/containerart/compose"
	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// marker stands for a secret pasted into a value. No error message may echo it.
const marker = "hunter2"

// golden is one fixture with the file in testdata it renders to.
type golden struct {
	name string
	file compose.File
}

// goldens lists the six fixtures in the order of the golden table of the R3 plan, then
// the fixture of plan AG.
func goldens() []golden {
	return []golden{
		{"a_full", fixtureAFull()},
		{"a_minimal", fixtureAMinimal()},
		{"b_primary", fixtureBPrimary()},
		{"b_host", fixtureBHost()},
		{"edges", fixtureEdges()},
		{"bridge_lean", fixtureBridgeLean()},
		{"hosts_cpu", fixtureHostsCPU()},
	}
}

// runAs states a numeric user for a fixture.
func runAs(s string) workload.RunAs {
	r, _ := workload.ParseRunAs(s)
	return r
}

// brokerImage is the image of the two B-shaped fixtures that use no registry host.
func brokerImage() workload.Image {
	return workload.Image{Repository: "solace/pubsubplus-standard", Tag: "10.9.1.100"}
}

// brokerHealth is B's readiness probe, with no start period.
func brokerHealth() *workload.Health {
	return &workload.Health{
		Test:     []string{"curl", "-fsS", "http://localhost:5550/health-check/guaranteed-active"},
		Interval: 15 * time.Second,
		Timeout:  5 * time.Second,
		Retries:  5,
	}
}

// connectorHealth is A's probe: the status script in its --health mode, with A's
// timings (P3).
func connectorHealth() *workload.Health {
	return &workload.Health{
		Test:        []string{"/bin/sh", "/app/external/status.sh", "--health"},
		Interval:    10 * time.Second,
		Timeout:     5 * time.Second,
		Retries:     3,
		StartPeriod: 60 * time.Second,
	}
}

// connectorIdentity is A's identity: the same four values on every A fixture. Version
// is read on Kubernetes only, so no compose file shows it.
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
	return workload.Image{Registry: "ghcr.io", Repository: "solace/ibmmq-connector", Tag: "1.4.0"}
}

// connectorDigest is A's redeploy label.
func connectorDigest() workload.DigestLabel {
	return workload.DigestLabel{Key: "solace-connector/deploy-sha256", EnvVar: "DEPLOY_DIGEST"}
}

// fixtureAFull is shaped like A's file with created stores, syslog, libs and two
// existing stores: the extras entrypoint, command and tmpfs (P4), four configs, two
// secrets, three read-only mounts, a stated run-as and the two variable labels.
func fixtureAFull() compose.File {
	return compose.File{
		Project: "ibmmq-primary",
		Service: workload.Spec{
			Identity: connectorIdentity(),
			Name:     "solace-ibmmq-connector",
			Image:    connectorImage(),
			RunAs:    runAs("1000:0"),
			Restart:  "unless-stopped",
			Root:     workload.RootReadOnly,
			Timezone: "Europe/London",
			Env: []workload.EnvVar{
				{Name: "JAVA_TOOL_OPTIONS", Value: "-XX:MaxRAMPercentage=75.0"},
				{Name: "JDK_JAVA_OPTIONS", Value: "--add-opens=java.base/java.lang=ALL-UNNAMED"},
				{Name: "LOGGING_SYSLOG_APPNAME", Value: "solace-ibmmq-connector"},
				{Name: "LOGGING_SYSLOG_HOST", Value: "syslog.example.net"},
				{Name: "LOGGING_SYSLOG_PORT", Value: "514"},
			},
			Ports: []workload.Port{
				{Host: "8080", Container: "8080"},
				{IP: "127.0.0.1", Host: "9000", Container: "9000", Protocol: "tcp"},
			},
			Secrets: []workload.Secret{
				{Name: "mq-password", Target: "/app/external/secrets/mq-password", EnvVar: "MQ_PASSWORD"},
				{Name: "keystore-b64", Target: "/app/external/encoded-stores/keystore", EnvVar: "KEYSTORE_B64"},
			},
			Configs: []workload.Config{
				{
					Name:    "solace-ibmmq-connector-app",
					Target:  "/app/external/spring/config/application.yml",
					EnvVar:  "_GEN_APPLICATION_YML",
					Content: "mq:\n  password: ${MQ_PASSWORD}\n",
				},
				{
					Name:   "solace-ibmmq-connector-status",
					Target: "/app/external/status.sh",
					EnvVar: "_GEN_STATUS_SCRIPT",
					Content: "#!/bin/sh\nset -eu\n\nif [ \"$(id -u)\" = \"1000\" ]; then\n  exit 0\nfi\n" +
						"exit 1\n",
				},
				{
					Name:    "solace-ibmmq-connector-logback",
					Target:  "/app/external/logback.xml",
					EnvVar:  "_GEN_LOGBACK",
					Content: "<configuration>\n  <appender name=\"SYSLOG\"/>\n</configuration>\n",
				},
				{
					Name:   "solace-ibmmq-connector-stores-init",
					Target: "/app/external/stores-init.sh",
					EnvVar: "_GEN_STORES_INIT",
					Content: "#!/bin/sh\nfor f in /app/external/encoded-stores/*; do\n  echo \"$f\"\ndone\n" +
						"exec \"$@\"\n",
				},
			},
			Mounts: []workload.Mount{
				{Source: "/srv/ibmmq/trust.jks", Target: "/app/external/stores/trust.jks"},
				{Source: "/srv/ibmmq/client.p12", Target: "/app/external/stores/client.p12"},
				{Source: "/srv/ibmmq/libs", Target: "/app/external/libs"},
			},
			Health: connectorHealth(),
			Labels: []workload.Label{
				{Key: "solace-connector/le-mode", Value: "standalone"},
				{Key: "solace-connector/role", Value: "active"},
				{Key: "solace-connector/stores-digest", Var: "STORES_DIGEST"},
			},
			Digest: connectorDigest(),
		},
		Extra: []compose.Setting{
			{Key: "entrypoint", Value: writer.Seq(writer.Str("/bin/sh"), writer.Str("/app/external/stores-init.sh"))},
			{Key: "command", Value: writer.Seq(writer.Str("java"), writer.Str("-jar"), writer.Str("/app/app.jar"))},
			{Key: "tmpfs", Value: writer.Seq(writer.Str("/app/external/stores:mode=0700,uid=1000,gid=0,size=1m"))},
		},
	}
}

// fixtureAMinimal is A with no credentials, no stores, no ports and run-as default
// (the zero RunAs): the zero values write nothing, and the deploy digest is the one
// tool label.
func fixtureAMinimal() compose.File {
	return compose.File{
		Project: "ibmmq-primary",
		Service: workload.Spec{
			Identity: connectorIdentity(),
			Name:     "solace-ibmmq-connector",
			Image:    connectorImage(),
			Root:     workload.RootReadOnly,
			Configs: []workload.Config{
				{
					Name:    "solace-ibmmq-connector-app",
					Target:  "/app/external/spring/config/application.yml",
					EnvVar:  "_GEN_APPLICATION_YML",
					Content: "server:\n  port: 8080\n",
				},
				{
					Name:    "solace-ibmmq-connector-status",
					Target:  "/app/external/status.sh",
					EnvVar:  "_GEN_STATUS_SCRIPT",
					Content: "#!/bin/sh\nexit 0\n",
				},
			},
			Health: connectorHealth(),
			Digest: connectorDigest(),
		},
	}
}

// fixtureBPrimary is shaped like B's primary broker file: host name, a CPU list,
// memory and shared memory, three ulimits (a map and two integers), a long
// environment, three secrets, three private bind mounts and a probe with no start
// period.
func fixtureBPrimary() compose.File {
	return compose.File{
		Project: "solace-pubsub-primary",
		Service: workload.Spec{
			Identity: workload.Identity{
				Tool:        "solace-util",
				Instance:    "primary",
				Solution:    "event-broker",
				DevelopedBy: "professional-services",
			},
			Name:     "solace-primary",
			Image:    brokerImage(),
			HostName: "primary.solace.example",
			RunAs:    runAs("1000001:0"),
			Restart:  "always",
			Root:     workload.RootWritable,
			Env: []workload.EnvVar{
				{Name: "nodetype", Value: "message_routing"},
				{Name: "routername", Value: "primary"},
				{Name: "system_scaling_maxconnectioncount", Value: "1000"},
				{Name: "logging_debug_output", Value: "all"},
				{Name: "logging_system_output", Value: "all"},
				{Name: "redundancy_enable", Value: "yes"},
				{Name: "redundancy_group_node_primary_nodetype", Value: "message_routing"},
				{Name: "redundancy_matelink_connectvia", Value: "solace-backup"},
			},
			Ports: []workload.Port{
				{Host: "8080", Container: "8080"},
				{Host: "55555", Container: "55555"},
				{Host: "1883", Container: "1883"},
				{Host: "8008", Container: "8008"},
				{Host: "5672", Container: "5672"},
			},
			Memory:  "4g",
			CPUSet:  "0-3",
			ShmSize: "1g",
			Ulimits: []workload.Ulimit{
				{Name: "core", Soft: -1, Hard: -1},
				{Name: "memlock", Soft: -1, Hard: -1},
				{Name: "nofile", Soft: 2448, Hard: 38048},
			},
			Secrets: []workload.Secret{
				{Name: "username_admin_password", Target: "/run/secrets/username_admin_password", EnvVar: "SOLACE_ADMIN_PASSWORD"},
				{Name: "redundancy_group_password", Target: "/run/secrets/redundancy_group_password", EnvVar: "SOLACE_REDUNDANCY_PASSWORD"},
				{Name: "ssl_server_certificate", Target: "/run/secrets/ssl_server_certificate", EnvVar: "SOLACE_TLS_CERT"},
			},
			Mounts: []workload.Mount{
				{Source: "/opt/solace/jail", Target: "/usr/sw/jail", Writable: true, Relabel: workload.RelabelPrivate},
				{Source: "/opt/solace/var", Target: "/usr/sw/var", Writable: true, Relabel: workload.RelabelPrivate},
				{Source: "/opt/solace/spool", Target: "/usr/sw/internalSpool", Writable: true, Relabel: workload.RelabelPrivate},
			},
			Health: brokerHealth(),
			Labels: []workload.Label{{Key: "solace-util.role", Value: "primary"}},
			Digest: workload.DigestLabel{Key: "solace-util.deploy-sha256", EnvVar: "SOLACE_UTIL_DEPLOY_SHA256"},
		},
	}
}

// fixtureBHost is B with host networking: the spec carries ports, which a host
// network drops, and the file has no networks block.
func fixtureBHost() compose.File {
	return compose.File{
		Project: "solace-pubsub-host",
		Service: workload.Spec{
			Identity: workload.Identity{
				Tool:        "solace-util",
				Instance:    "host",
				Solution:    "event-broker",
				DevelopedBy: "professional-services",
			},
			Name:    "solace-host",
			Image:   brokerImage(),
			Restart: "unless-stopped",
			Root:    workload.RootWritable,
			Env:     []workload.EnvVar{{Name: "nodetype", Value: "message_routing"}},
			Ports: []workload.Port{
				{Host: "8080", Container: "8080"},
				{Host: "55555", Container: "55555"},
			},
			Network: "host",
			Memory:  "2g",
			Secrets: []workload.Secret{
				{Name: "username_admin_password", Target: "/run/secrets/username_admin_password", EnvVar: "SOLACE_ADMIN_PASSWORD"},
			},
			Mounts: []workload.Mount{
				{Source: "/opt/solace/jail", Target: "/usr/sw/jail", Writable: true, Relabel: workload.RelabelPrivate},
			},
			Health: &workload.Health{
				Test:        []string{"curl", "-fsS", "http://localhost:5550/health-check/guaranteed-active"},
				Interval:    15 * time.Second,
				Timeout:     5 * time.Second,
				Retries:     5,
				StartPeriod: 30 * time.Second,
			},
			Digest: workload.DigestLabel{Key: "solace-util.deploy-sha256", EnvVar: "SOLACE_UTIL_DEPLOY_SHA256"},
		},
	}
}

// fixtureEdges is built for the writer rules: every block marker, blank lines, '$' in
// values, environment names and a service name that YAML 1.1 reads as words, a numeric
// label key, an empty value and the restart word "no". No name can hold '$'.
func fixtureEdges() compose.File {
	return compose.File{
		Project: "edge-case",
		Service: workload.Spec{
			Identity: workload.Identity{Tool: "edge-tool", Instance: "edge", Solution: "demo"},
			Name:     "yes",
			Image:    workload.Image{Repository: "library/app", Tag: "1.0"},
			Restart:  "no",
			Root:     workload.RootWritable,
			Env: []workload.EnvVar{
				{Name: "true", Value: "$HOME and ${PATH}"},
				{Name: "NO", Value: "50$"},
				{Name: "null", Value: `say "hi" \ done`},
				{Name: "y", Value: "plain"},
				{Name: "KEY", Value: ""},
			},
			Secrets: []workload.Secret{{Name: "edge-secret", Target: "/etc/edge/secret", EnvVar: "EDGE_SECRET"}},
			Configs: []workload.Config{
				{Name: "edge-strip", Target: "/etc/edge/strip.txt", EnvVar: "EDGE_STRIP", Content: "line one\nline two"},
				{Name: "edge-clip", Target: "/etc/edge/clip.txt", EnvVar: "EDGE_CLIP", Content: "alpha\n\nbeta $HOME\n"},
				{Name: "edge-keep", Target: "/etc/edge/keep.txt", EnvVar: "EDGE_KEEP", Content: "gamma\n\n\n"},
				{Name: "edge-indent", Target: "/etc/edge/indent.txt", EnvVar: "EDGE_INDENT", Content: "  indented first\nsecond\n"},
			},
			Labels: []workload.Label{
				{Key: "123", Value: "num$ber"},
				{Key: "solace-connector/le-mode", Value: "a$b"},
			},
		},
	}
}

// fixtureBridgeLean is the S4 and C2 case: no solution or developer, so three
// ownership labels, the bridge network written as network_mode, a pull policy, a
// writable mount with the shared relabel, and no digest and no tool label.
func fixtureBridgeLean() compose.File {
	return compose.File{
		Project: "bridge-lean",
		Service: workload.Spec{
			Identity:   workload.Identity{Tool: "solace-util", Instance: "lean"},
			Name:       "solace-lean",
			Image:      workload.Image{Registry: "ghcr.io", Repository: "solace/pubsubplus-standard", Tag: "10.9.1"},
			PullPolicy: "if_not_present",
			Root:       workload.RootWritable,
			Ports:      []workload.Port{{Host: "8080", Container: "8080"}},
			Network:    "bridge",
			Mounts: []workload.Mount{
				{Source: "/opt/solace/data", Target: "/usr/sw/data", Writable: true, Relabel: workload.RelabelShared},
			},
		},
	}
}

// fixtureHostsCPU is the plan AG case: a CPU count beside a CPU list and a memory cap,
// extra hosts with two names to one IPv4 address, an IPv6 address and host-gateway, and
// two environment names with '-' and '.'.
func fixtureHostsCPU() compose.File {
	return compose.File{
		Project: "hosts-cpu",
		Service: workload.Spec{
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
				{IP: workload.HostGateway, Hostnames: []string{"host.docker.internal"}},
			},
		},
	}
}
