package service

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

func (r *ServiceResource) ReadService(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ServiceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	svc, err := getService(ctx, r.client, data.Id.ValueString())
	if sdkclient.IsNotFound(err) {
		// Deleted outside Terraform: drop it from the state so it is recreated.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read service, got error: %s", err))
		return
	}

	resp.Diagnostics.Append(mapServiceToModel(ctx, &data, svc)...)
	resp.Diagnostics.Append(mapUrlsToModel(ctx, &data, svc.Applications)...)
	resp.Diagnostics.Append(refreshEnvs(ctx, r.client, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
