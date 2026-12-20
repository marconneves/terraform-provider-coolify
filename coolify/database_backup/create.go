package database_backup

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/database"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// CreateBackup creates a scheduled backup of a database.
func (r *BackupResource) CreateBackup(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DatabaseBackupModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	createDTO := database.CreateBackupRequest{
		Frequency:                                data.Frequency.ValueString(),
		Enabled:                                  database_common.BoolPointer(data.Enabled),
		SaveS3:                                   database_common.BoolPointer(data.SaveS3),
		DisableLocalBackup:                       database_common.BoolPointer(data.DisableLocalBackup),
		S3StorageUUID:                            configure.ValueStringPointer(data.S3StorageUUID),
		DatabasesToBackup:                        configure.ValueStringPointer(data.DatabasesToBackup),
		DumpAll:                                  database_common.BoolPointer(data.DumpAll),
		DatabaseBackupRetentionAmountLocally:     configure.Int64ToUintPtr(data.DatabaseBackupRetentionAmountLocally),
		DatabaseBackupRetentionDaysLocally:       configure.Int64ToUintPtr(data.DatabaseBackupRetentionDaysLocally),
		DatabaseBackupRetentionMaxStorageLocally: float64Pointer(data.DatabaseBackupRetentionMaxStorageLocally),
		DatabaseBackupRetentionAmountS3:          configure.Int64ToUintPtr(data.DatabaseBackupRetentionAmountS3),
		DatabaseBackupRetentionDaysS3:            configure.Int64ToUintPtr(data.DatabaseBackupRetentionDaysS3),
		DatabaseBackupRetentionMaxStorageS3:      float64Pointer(data.DatabaseBackupRetentionMaxStorageS3),
		Timeout:                                  configure.Int64ToUintPtr(data.Timeout),
		MissingBackupNotificationDays:            configure.Int64ToUintPtr(data.MissingBackupNotificationDays),
	}

	databaseUUID := data.DatabaseUUID.ValueString()
	created, err := r.client.Database.CreateBackup(ctx, databaseUUID, &createDTO)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create backup of database %s, got error: %s", databaseUUID, err))
		return
	}
	if created.UUID == nil || *created.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "The API did not return the UUID of the new backup.")
		return
	}
	backupUUID := *created.UUID

	backup, err := findBackup(ctx, r.client, databaseUUID, backupUUID)
	if err == nil && backup == nil {
		err = fmt.Errorf("backup %s not found after creation", backupUUID)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read backup after creation, got error: %s", err))
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), backupUUID)...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("database_uuid"), databaseUUID)...)
		return
	}

	mapBackupModel(&data, backup)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
