package database_backup

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	"github.com/marconneves/coolify-sdk-go/database"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// UpdateBackup sends the changed fields of a scheduled backup.
func (r *BackupResource) UpdateBackup(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DatabaseBackupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state DatabaseBackupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateDTO := database.UpdateBackupRequest{
		Frequency:                                configure.DiffString(plan.Frequency, state.Frequency),
		Enabled:                                  configure.DiffBool(plan.Enabled, state.Enabled),
		SaveS3:                                   configure.DiffBool(plan.SaveS3, state.SaveS3),
		DisableLocalBackup:                       configure.DiffBool(plan.DisableLocalBackup, state.DisableLocalBackup),
		S3StorageUUID:                            configure.DiffString(plan.S3StorageUUID, state.S3StorageUUID),
		DatabasesToBackup:                        configure.DiffString(plan.DatabasesToBackup, state.DatabasesToBackup),
		DumpAll:                                  configure.DiffBool(plan.DumpAll, state.DumpAll),
		DatabaseBackupRetentionAmountLocally:     configure.DiffInt64(plan.DatabaseBackupRetentionAmountLocally, state.DatabaseBackupRetentionAmountLocally),
		DatabaseBackupRetentionDaysLocally:       configure.DiffInt64(plan.DatabaseBackupRetentionDaysLocally, state.DatabaseBackupRetentionDaysLocally),
		DatabaseBackupRetentionMaxStorageLocally: diffFloat64(plan.DatabaseBackupRetentionMaxStorageLocally, state.DatabaseBackupRetentionMaxStorageLocally),
		DatabaseBackupRetentionAmountS3:          configure.DiffInt64(plan.DatabaseBackupRetentionAmountS3, state.DatabaseBackupRetentionAmountS3),
		DatabaseBackupRetentionDaysS3:            configure.DiffInt64(plan.DatabaseBackupRetentionDaysS3, state.DatabaseBackupRetentionDaysS3),
		DatabaseBackupRetentionMaxStorageS3:      diffFloat64(plan.DatabaseBackupRetentionMaxStorageS3, state.DatabaseBackupRetentionMaxStorageS3),
		Timeout:                                  configure.DiffInt64(plan.Timeout, state.Timeout),
		MissingBackupNotificationDays:            configure.DiffInt64(plan.MissingBackupNotificationDays, state.MissingBackupNotificationDays),
	}

	databaseUUID := state.DatabaseUUID.ValueString()
	backupUUID := state.Id.ValueString()

	// Coolify answers 400 to an empty JSON object: skip the request when
	// nothing changed.
	empty, err := sdkclient.IsEmptyJSONObject(&updateDTO)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to encode backup update, got error: %s", err))
		return
	}
	if !empty {
		if err := r.client.Database.UpdateBackup(ctx, databaseUUID, backupUUID, &updateDTO); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update backup, got error: %s", err))
			return
		}
	}

	backup, err := findBackup(ctx, r.client, databaseUUID, backupUUID)
	if err == nil && backup == nil {
		err = fmt.Errorf("backup %s not found after update", backupUUID)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read backup after update, got error: %s", err))
		return
	}

	mapBackupModel(&plan, backup)

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
