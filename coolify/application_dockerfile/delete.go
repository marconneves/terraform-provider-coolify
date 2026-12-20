package application_dockerfile

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

func (r *ApplicationDockerfileResource) DeleteApplication(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ApplicationDockerfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Application.Delete(ctx, data.Id.ValueString(), nil)
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete dockerfile application, got error: %s", err))
	}
}
