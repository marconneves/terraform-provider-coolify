package application_dockerfile

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
)

func (r *ApplicationDockerfileResource) ReadApplication(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ApplicationDockerfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	app, found, diags := common.Refresh(ctx, r.client, data.Id.ValueString(), &data.AppFields)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		// Deleted outside Terraform: drop it from the state so it is recreated.
		resp.State.RemoveResource(ctx)
		return
	}
	mapApplicationToModel(&data, app)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
