package kubernetes

import (
	"encoding/base64"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// DockerHubKey is the registry key of Docker Hub in a .dockerconfigjson: a tool passes
// it as RegistrySecret.Registry when its image names no registry (K11). M refuses an
// empty registry rather than guess it.
const DockerHubKey = "https://index.docker.io/v1/"

// Secret is an Opaque Secret. M writes `data:` only, from raw bytes it encodes with
// standard base64, and never `stringData` (K2), so an applied Secret leaves no stale key
// behind and a rendered one holds no clear value. The keys are written sorted by byte
// value, each quoted so that 123, true and NO stay text (S5). A key M or a tool writes
// is checked by workload.ValidDataKey. No key and no value is echoed in an error.
type Secret struct {
	Meta Meta

	// Data is the Secret's content, not empty. The values are raw bytes, not base64.
	Data map[string][]byte
}

// TLSSecret is a kubernetes.io/tls Secret: the key tls.crt, then tls.key. Both parts
// are required, raw bytes and not base64, and never echoed.
type TLSSecret struct {
	Meta Meta

	// Cert is the certificate, with any chain, as PEM text.
	Cert []byte

	// Key is the private key as PEM text.
	Key []byte
}

// RegistrySecret is a kubernetes.io/dockerconfigjson image-pull Secret. M builds the
// payload, {"auths":{"<registry>":{"username":...,"password":...,"auth":...}}} with auth
// the standard base64 of "username:password" (K11), and writes it under the key
// .dockerconfigjson. Registry, Username and Password are required and never echoed.
type RegistrySecret struct {
	Meta Meta

	// Registry is the key of the auths map, such as registry.example.com, or
	// DockerHubKey for Docker Hub.
	Registry string

	// Username must hold no ':', since auth is "username:password" and a reader splits
	// it at the first one.
	Username string
	Password string

	// Unowned writes the Secret with no label and no annotation, as K10 asks for the
	// operator's regcred, which is handled by name. Meta.Annotations must then be empty.
	Unowned bool
}

// secretType is the closed list of the Secret types M writes.
func secretType(t string) writer.Node {
	return writer.Word([]string{"Opaque", "kubernetes.io/tls", "kubernetes.io/dockerconfigjson"}, t)
}

// dataEntries writes data as sorted DataKV entries with base64 text values.
func dataEntries(data map[string][]byte) []writer.Entry {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	es := make([]writer.Entry, len(keys))
	for i, k := range keys {
		es[i] = writer.DataKV(k, writer.Str(base64.StdEncoding.EncodeToString(data[k])))
	}
	return es
}

// secretBody is the lines of a Secret after metadata: its type and its data.
func secretBody(typ string, data []writer.Entry) []writer.Entry {
	return []writer.Entry{writer.KV("type", secretType(typ)), writer.KV("data", writer.Map(data...))}
}

func (s Secret) doc() docInfo {
	d := typed("Secret", nameSubdomain, scopeNamespaced, s.Meta)
	d.check = func() []error {
		var out []error
		if len(s.Data) == 0 {
			out = append(out, fail("data", "is empty: a Secret of nothing is a mistake; add at least one key"))
		}
		bad := 0
		for k := range s.Data {
			if !workload.ValidDataKey(k) {
				bad++
			}
		}
		if bad > 0 {
			out = append(out, fail("data", "holds "+strconv.Itoa(bad)+" key(s) that are not Secret keys: 1 to 253 "+
				"letters, digits, '-', '_' or '.', and not '.' or '..' (the keys are not shown)"))
		}
		return out
	}
	d.body = func() ([]writer.Entry, error) { return secretBody("Opaque", dataEntries(s.Data)), nil }
	return d
}

func (s TLSSecret) doc() docInfo {
	d := typed("Secret", nameSubdomain, scopeNamespaced, s.Meta)
	d.check = func() []error {
		var out []error
		if len(s.Cert) == 0 {
			out = append(out, fail("cert", "is empty: a TLS Secret needs the certificate (tls.crt)"))
		}
		if len(s.Key) == 0 {
			out = append(out, fail("key", "is empty: a TLS Secret needs the private key (tls.key)"))
		}
		return out
	}
	d.body = func() ([]writer.Entry, error) {
		return secretBody("kubernetes.io/tls", []writer.Entry{
			writer.DataKV("tls.crt", writer.Str(base64.StdEncoding.EncodeToString(s.Cert))),
			writer.DataKV("tls.key", writer.Str(base64.StdEncoding.EncodeToString(s.Key))),
		}), nil
	}
	return d
}

// dockerAuth is one registry login of a .dockerconfigjson. The struct order fixes the
// order of the fields in the JSON.
type dockerAuth struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Auth     string `json:"auth"`
}

func (s RegistrySecret) doc() docInfo {
	d := typed("Secret", nameSubdomain, scopeNamespaced, s.Meta)
	d.unowned = s.Unowned
	d.check = func() []error {
		var out []error
		for _, v := range [...]struct{ field, value string }{
			{"registry", s.Registry}, {"username", s.Username}, {"password", s.Password},
		} {
			if v.value == "" {
				out = append(out, fail(v.field, "is empty: an image-pull Secret needs a registry, a username and a "+
					"password; M guesses none of them (use DockerHubKey for Docker Hub)"))
			} else if f := workload.CheckText(v.value); f != nil {
				out = append(out, f.At(v.field))
			}
		}
		if strings.Contains(s.Username, ":") {
			out = append(out, fail("username", "holds a ':', which the auth field \"username:password\" cannot carry "+
				"(the value is not shown)"))
		}
		return out
	}
	d.body = func() ([]writer.Entry, error) {
		auth := base64.StdEncoding.EncodeToString([]byte(s.Username + ":" + s.Password))
		payload, err := json.Marshal(struct {
			Auths map[string]dockerAuth `json:"auths"`
		}{map[string]dockerAuth{s.Registry: {Username: s.Username, Password: s.Password, Auth: auth}}})
		return secretBody("kubernetes.io/dockerconfigjson", []writer.Entry{
			writer.DataKV(".dockerconfigjson", writer.Str(base64.StdEncoding.EncodeToString(payload))),
		}), err
	}
	return d
}
