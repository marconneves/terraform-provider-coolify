package application_dockerfile

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
)

// ApplicationDockerfileModel describes the Terraform state of an application
// built by Coolify from a Dockerfile given inline.
type ApplicationDockerfileModel struct {
	common.AppFields

	Dockerfile types.String `tfsdk:"dockerfile"`
}

// mapApplicationToModel copies the Dockerfile returned by the API. Coolify may
// change surrounding whitespace, so the configured content is kept when only
// that differs.
func mapApplicationToModel(data *ApplicationDockerfileModel, app *application.Application) {
	if app.Dockerfile == nil {
		if data.Dockerfile.IsUnknown() {
			data.Dockerfile = types.StringNull()
		}
		return
	}
	if !data.Dockerfile.IsNull() && !data.Dockerfile.IsUnknown() &&
		strings.TrimSpace(data.Dockerfile.ValueString()) == strings.TrimSpace(*app.Dockerfile) {
		return
	}
	data.Dockerfile = types.StringValue(*app.Dockerfile)
}
