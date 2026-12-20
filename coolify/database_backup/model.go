package database_backup

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DatabaseBackupModel is the Terraform state of a scheduled database backup.
type DatabaseBackupModel struct {
	Id                                       types.String  `tfsdk:"id"`
	DatabaseUUID                             types.String  `tfsdk:"database_uuid"`
	Frequency                                types.String  `tfsdk:"frequency"`
	Enabled                                  types.Bool    `tfsdk:"enabled"`
	SaveS3                                   types.Bool    `tfsdk:"save_s3"`
	DisableLocalBackup                       types.Bool    `tfsdk:"disable_local_backup"`
	S3StorageUUID                            types.String  `tfsdk:"s3_storage_uuid"`
	DatabasesToBackup                        types.String  `tfsdk:"databases_to_backup"`
	DumpAll                                  types.Bool    `tfsdk:"dump_all"`
	DatabaseBackupRetentionAmountLocally     types.Int64   `tfsdk:"database_backup_retention_amount_locally"`
	DatabaseBackupRetentionDaysLocally       types.Int64   `tfsdk:"database_backup_retention_days_locally"`
	DatabaseBackupRetentionMaxStorageLocally types.Float64 `tfsdk:"database_backup_retention_max_storage_locally"`
	DatabaseBackupRetentionAmountS3          types.Int64   `tfsdk:"database_backup_retention_amount_s3"`
	DatabaseBackupRetentionDaysS3            types.Int64   `tfsdk:"database_backup_retention_days_s3"`
	DatabaseBackupRetentionMaxStorageS3      types.Float64 `tfsdk:"database_backup_retention_max_storage_s3"`
	Timeout                                  types.Int64   `tfsdk:"timeout"`
	MissingBackupNotificationDays            types.Int64   `tfsdk:"missing_backup_notification_days"`
}

// flexValue decodes a JSON scalar that Coolify may send as a number, a
// string ("0.0000000" for decimal columns) or a boolean (1/0 or true/false).
type flexValue struct {
	raw json.RawMessage
}

func (f *flexValue) UnmarshalJSON(b []byte) error {
	f.raw = append(json.RawMessage(nil), b...)
	return nil
}

func (f *flexValue) text() (string, bool) {
	if f == nil || len(f.raw) == 0 || string(f.raw) == "null" {
		return "", false
	}
	var s string
	if err := json.Unmarshal(f.raw, &s); err == nil {
		return s, true
	}
	return strings.TrimSpace(string(f.raw)), true
}

func (f *flexValue) float() (float64, bool) {
	s, ok := f.text()
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	return v, err == nil
}

func (f *flexValue) boolean() (bool, bool) {
	s, ok := f.text()
	if !ok {
		return false, false
	}
	switch strings.ToLower(s) {
	case "true", "1":
		return true, true
	case "false", "0":
		return false, true
	}
	return false, false
}

// scheduledBackup is one item of GET /api/v1/databases/{uuid}/backups. The
// SDK types that response as a string, so it is decoded here.
type scheduledBackup struct {
	UUID                                     string     `json:"uuid"`
	Frequency                                *string    `json:"frequency"`
	Enabled                                  *flexValue `json:"enabled"`
	SaveS3                                   *flexValue `json:"save_s3"`
	DisableLocalBackup                       *flexValue `json:"disable_local_backup"`
	S3StorageUUID                            *string    `json:"s3_storage_uuid"`
	DatabasesToBackup                        *string    `json:"databases_to_backup"`
	DumpAll                                  *flexValue `json:"dump_all"`
	DatabaseBackupRetentionAmountLocally     *flexValue `json:"database_backup_retention_amount_locally"`
	DatabaseBackupRetentionDaysLocally       *flexValue `json:"database_backup_retention_days_locally"`
	DatabaseBackupRetentionMaxStorageLocally *flexValue `json:"database_backup_retention_max_storage_locally"`
	DatabaseBackupRetentionAmountS3          *flexValue `json:"database_backup_retention_amount_s3"`
	DatabaseBackupRetentionDaysS3            *flexValue `json:"database_backup_retention_days_s3"`
	DatabaseBackupRetentionMaxStorageS3      *flexValue `json:"database_backup_retention_max_storage_s3"`
	Timeout                                  *flexValue `json:"timeout"`
	MissingBackupNotificationDays            *flexValue `json:"missing_backup_notification_days"`
}

func stringValue(v *string, current types.String) types.String {
	if v == nil {
		if current.IsUnknown() {
			return types.StringNull()
		}
		return current
	}
	return types.StringValue(*v)
}

func boolValue(v *flexValue, current types.Bool) types.Bool {
	if b, ok := v.boolean(); ok {
		return types.BoolValue(b)
	}
	if current.IsUnknown() {
		return types.BoolNull()
	}
	return current
}

func int64Value(v *flexValue, current types.Int64) types.Int64 {
	if f, ok := v.float(); ok {
		return types.Int64Value(int64(f))
	}
	if current.IsUnknown() {
		return types.Int64Null()
	}
	return current
}

func float64Value(v *flexValue, current types.Float64) types.Float64 {
	if f, ok := v.float(); ok {
		return types.Float64Value(f)
	}
	if current.IsUnknown() {
		return types.Float64Null()
	}
	return current
}

// mapBackupModel copies the API view of a scheduled backup into data.
func mapBackupModel(data *DatabaseBackupModel, b *scheduledBackup) {
	data.Id = types.StringValue(b.UUID)
	data.Frequency = stringValue(b.Frequency, data.Frequency)
	data.Enabled = boolValue(b.Enabled, data.Enabled)
	data.SaveS3 = boolValue(b.SaveS3, data.SaveS3)
	data.DisableLocalBackup = boolValue(b.DisableLocalBackup, data.DisableLocalBackup)
	data.S3StorageUUID = stringValue(b.S3StorageUUID, data.S3StorageUUID)
	data.DatabasesToBackup = stringValue(b.DatabasesToBackup, data.DatabasesToBackup)
	data.DumpAll = boolValue(b.DumpAll, data.DumpAll)
	data.DatabaseBackupRetentionAmountLocally = int64Value(b.DatabaseBackupRetentionAmountLocally, data.DatabaseBackupRetentionAmountLocally)
	data.DatabaseBackupRetentionDaysLocally = int64Value(b.DatabaseBackupRetentionDaysLocally, data.DatabaseBackupRetentionDaysLocally)
	data.DatabaseBackupRetentionMaxStorageLocally = float64Value(b.DatabaseBackupRetentionMaxStorageLocally, data.DatabaseBackupRetentionMaxStorageLocally)
	data.DatabaseBackupRetentionAmountS3 = int64Value(b.DatabaseBackupRetentionAmountS3, data.DatabaseBackupRetentionAmountS3)
	data.DatabaseBackupRetentionDaysS3 = int64Value(b.DatabaseBackupRetentionDaysS3, data.DatabaseBackupRetentionDaysS3)
	data.DatabaseBackupRetentionMaxStorageS3 = float64Value(b.DatabaseBackupRetentionMaxStorageS3, data.DatabaseBackupRetentionMaxStorageS3)
	data.Timeout = int64Value(b.Timeout, data.Timeout)
	data.MissingBackupNotificationDays = int64Value(b.MissingBackupNotificationDays, data.MissingBackupNotificationDays)
}

func float64Pointer(v types.Float64) *float64 {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	f := v.ValueFloat64()
	return &f
}

func diffFloat64(plan, state types.Float64) *float64 {
	if plan.Equal(state) {
		return nil
	}
	return float64Pointer(plan)
}
