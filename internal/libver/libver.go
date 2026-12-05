// Package libver holds the version of this module as a tool's build stamped it,
// and the lib annotation the Kubernetes documents carry (ruling 10).
//
// It holds the module's one package variable, which is the exception to "no
// globals": the Go linker can set nothing but a package-level string, and reading
// debug.ReadBuildInfo instead would move a tool's goldens with every pin of this
// module. The variable is unexported and never assigned in this module. A tool's
// build task stamps it with
// -ldflags "-X github.com/hafio/go-deploy-utility/internal/libver.value=v1.4.0".
// Nothing in this module's own build or tests stamps it, so a test run reads devel.
package libver

// value is the stamped version, such as v1.4.0, or devel when the build stamps none.
var value = "devel"

// Annotation returns the value of the deploy.solace.com/lib annotation: go-deploy-
// followed by the stamped version, so go-deploy-v1.4.0 for a stamped build and
// go-deploy-devel for any other.
func Annotation() string { return annotation(value) }

// annotation writes the annotation for the version v. It is separate from the
// variable so that a test can pass a stamped value without assigning it.
func annotation(v string) string { return "go-deploy-" + v }
