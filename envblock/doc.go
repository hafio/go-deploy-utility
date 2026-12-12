// Package envblock holds the env-file keys both tools share, as typed blocks a tool embeds in
// its own config structs, with one check and one mapping per platform and a pinned tree of
// the keys.
//
// A block is a struct of plain fields with a yaml tag each. A tool inlines a block
// (`yaml:",inline"`) into its own struct for a mapping node, beside the keys it adds there, and
// uses a block as the type of a field where the node holds the block's keys and nothing else:
//
//	type Docker struct {
//		envblock.Docker `yaml:",inline"`
//		Network         envblock.Network `yaml:"network"`
//		DataDir         string           `yaml:"dataDir"`
//	}
//
// The package reads no file and imports no YAML library: a yaml tag is only a string here. A
// tool decodes its file strictly into its own structs, then hands the blocks of one platform
// to a set (DockerEnv, PodmanEnv, KubernetesEnv), which checks them and maps them to the
// shared types (workload.Spec, containercli.Config, kube.Config, kubernetes.ServicePort).
//
// # What the package does not do
//
// It fills no default. A tool fills its own defaults after decoding and before Check, and runs
// its own rules (a narrower range, a refusal, a warning) after Check. The one default is the
// platform's own: a service port with no targetPort targets its port.
//
// A block must never gain an UnmarshalYAML method. yaml.v3 refuses the other keys of a struct
// that inlines a type with one, so every tool that embeds the block would stop decoding its own
// keys. A block has plain fields only, and exactly the tag `yaml:",inline"` where it holds
// another block.
//
// A tool key spelled like a key of an inlined block, such as a second `name` next to
// envblock.Kubernetes, makes yaml.v3 panic with a duplicated key when it builds the decoder.
// Package envblocktest catches that panic and reports it, so each tool runs envblocktest.Assert
// in a test.
//
// # Problems
//
// Check returns every Problem, in the order of Tree. Each carries the key path of the file
// (docker.network.ports[1]) and an error whose text starts with that key. The mappings (Spec and
// the others) return the first problem that concerns them, or nil. A problem shows a value only
// where the function it came from does.
package envblock
