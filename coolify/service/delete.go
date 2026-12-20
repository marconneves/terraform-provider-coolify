package service

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	sdkservice "github.com/marconneves/coolify-sdk-go/service"
)

func (r *ServiceResource) DeleteService(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ServiceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params := &sdkservice.DeleteParams{
		DeleteConfigurations:    boolPointer(data.DeleteConfigurations),
		DeleteVolumes:           boolPointer(data.DeleteVolumes),
		DeleteConnectedNetworks: boolPointer(data.DeleteConnectedNetworks),
		DockerCleanup:           boolPointer(data.DockerCleanup),
	}

	_, err := r.client.Service.Delete(ctx, data.Id.ValueString(), params)
	if sdkclient.IsNotFound(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete service, got error: %s", err))
	}
}
