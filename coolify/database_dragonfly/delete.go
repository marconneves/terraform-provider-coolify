package database_dragonfly

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

// DeleteDragonfly deletes a DragonFly database resource.
func (r *DragonflyResource) DeleteDragonfly(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DatabaseDragonflyModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.Database.Delete(ctx, data.Id.ValueString())
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete DragonFly database, got error: %s", err))
		return
	}
}
