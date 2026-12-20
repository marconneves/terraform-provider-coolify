package database_backup

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

// DeleteBackup deletes a scheduled backup and its executions. Files already
// uploaded to S3 are kept.
func (r *BackupResource) DeleteBackup(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DatabaseBackupModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Database.DeleteBackup(ctx, data.DatabaseUUID.ValueString(), data.Id.ValueString(), nil)
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete backup, got error: %s", err))
		return
	}
}
