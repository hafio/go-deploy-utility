module github.com/hafio/go-deploy-utility/examples/minitool

go 1.27

toolchain go1.27.5

tool golang.org/x/vuln/cmd/govulncheck

require (
	github.com/hafio/go-deploy-utility v1.0.0
	gopkg.in/yaml.v3 v3.0.1
)

require (
	golang.org/x/mod v0.38.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/telemetry v0.0.0-20260708182218-49f421fb7959 // indirect
	golang.org/x/tools v0.48.0 // indirect
	golang.org/x/vuln v1.6.0 // indirect
)

// While the example lives in the module's repository it builds against the checkout. A tool
// that copies the example deletes this line and keeps the tag in require.
replace github.com/hafio/go-deploy-utility => ../..
