package database_backup

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

// ReadBackup reads a scheduled backup by listing the backups of its database.
func (r *BackupResource) ReadBackup(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseBackupModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	backup, err := findBackup(ctx, r.client, data.DatabaseUUID.ValueString(), data.Id.ValueString())
	if sdkclient.IsNotFound(err) || (err == nil && backup == nil) {
		// The backup or its database was deleted outside Terraform.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read backup, got error: %s", err))
		return
	}

	mapBackupModel(&data, backup)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
