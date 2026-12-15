package compose

import (
	"errors"
	"fmt"

	"github.com/hafio/go-deploy-utility/containerart/workload"
	"github.com/hafio/go-deploy-utility/containerart/writer"
)

// teardownImage is the image Teardown's one service names. Compose takes no service
// without an image, and `down` never pulls, runs or reads it.
const teardownImage = "scratch"

// Teardown writes the smallest compose file `docker compose down` needs to remove one
// service of a project by name: `name:` first, then the one service with the image
// "scratch" and its container_name. `down` finds the container by project and service and
// removes it with the project's network. The file declares no config, secret or network,
// so `down` reads no credential and needs nothing of the deployed file.
//
// Both names are checked: the project with ValidProject and the service with
// workload.CheckName, the rules Render holds the same two to. Every problem is returned
// at once, joined with errors.Join, as `compose: project: ...` or `compose: service: ...`
// wrapping the *workload.FieldError; no value is echoed. Nothing is returned with an
// error, and a project is never left out or folded (C9). Both tools hand the bytes to
// containercli's ComposeDown.
func Teardown(project, service string) ([]byte, error) {
	var errs []error
	if !ValidProject(project) {
		errs = append(errs, fmt.Errorf("compose: %w", &workload.FieldError{
			Field: "project",
			Rule: "not a compose project name (lower-case letters, digits, '_' and '-', starting with a letter or " +
				"digit); the value is not shown",
		}))
	}
	if f := workload.CheckName(service); f != nil {
		errs = append(errs, fmt.Errorf("compose: service: %w", f))
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	svc := writer.Map(
		writer.KV("image", writer.Str(teardownImage)),
		writer.KV("container_name", writer.Str(service)),
	)
	out, err := writer.Marshal(writer.Map(
		writer.KV("name", writer.Str(project)),
		writer.KV("services", writer.Map(writer.DataKV(service, svc))),
	), writer.Compose)
	if err != nil {
		return nil, fmt.Errorf("compose: teardown: %w", err)
	}
	return out, nil
}
