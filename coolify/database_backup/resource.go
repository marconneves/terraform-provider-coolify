package database_backup

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &BackupResource{}
var _ resource.ResourceWithImportState = &BackupResource{}

// NewBackupResource creates the coolify_database_backup resource.
func NewBackupResource() resource.Resource {
	return &BackupResource{}
}

// BackupResource manages a scheduled backup of a Coolify database.
type BackupResource struct {
	client *coolify_sdk.Sdk
}

func (r *BackupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_backup"
}

func (r *BackupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a scheduled backup of a Coolify database. Import it with `<database_uuid>/<backup_uuid>`.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Backup UUID",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"database_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the database to back up. Changing it forces a new backup.",
				Required:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"frequency": schema.StringAttribute{
				MarkdownDescription: "Backup frequency: a cron expression or one of every_minute, hourly, daily, weekly, monthly, yearly",
				Required:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the backup is enabled",
				Optional:            true,
				Computed:            true,
			},
			"save_s3": schema.BoolAttribute{
				MarkdownDescription: "Whether the backups are uploaded to S3. Requires s3_storage_uuid.",
				Optional:            true,
				Computed:            true,
			},
			"disable_local_backup": schema.BoolAttribute{
				MarkdownDescription: "Delete the local backup file after the upload to S3. Only allowed when save_s3 is true.",
				Optional:            true,
				Computed:            true,
			},
			"s3_storage_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the S3 storage the backups are uploaded to",
				Optional:            true,
				Computed:            true,
			},
			"databases_to_backup": schema.StringAttribute{
				MarkdownDescription: "Comma-separated list of the databases to back up",
				Optional:            true,
				Computed:            true,
			},
			"dump_all": schema.BoolAttribute{
				MarkdownDescription: "Whether all databases are dumped",
				Optional:            true,
				Computed:            true,
			},
			"database_backup_retention_amount_locally": schema.Int64Attribute{
				MarkdownDescription: "Number of backups kept locally (0 keeps all)",
				Optional:            true,
				Computed:            true,
			},
			"database_backup_retention_days_locally": schema.Int64Attribute{
				MarkdownDescription: "Number of days the local backups are kept (0 keeps all)",
				Optional:            true,
				Computed:            true,
			},
			"database_backup_retention_max_storage_locally": schema.Float64Attribute{
				MarkdownDescription: "Maximum storage of the local backups, in GB (0 means no limit)",
				Optional:            true,
				Computed:            true,
			},
			"database_backup_retention_amount_s3": schema.Int64Attribute{
				MarkdownDescription: "Number of backups kept in S3 (0 keeps all)",
				Optional:            true,
				Computed:            true,
			},
			"database_backup_retention_days_s3": schema.Int64Attribute{
				MarkdownDescription: "Number of days the S3 backups are kept (0 keeps all)",
				Optional:            true,
				Computed:            true,
			},
			"database_backup_retention_max_storage_s3": schema.Float64Attribute{
				MarkdownDescription: "Maximum storage of the S3 backups, in GB (0 means no limit)",
				Optional:            true,
				Computed:            true,
			},
			"timeout": schema.Int64Attribute{
				MarkdownDescription: "Backup job timeout in seconds (60-36000)",
				Optional:            true,
				Computed:            true,
			},
			"missing_backup_notification_days": schema.Int64Attribute{
				MarkdownDescription: "Alert after this many days without an execution; 0 disables the alert",
				Optional:            true,
				Computed:            true,
			},
		},
	}
}

func (r *BackupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func (r *BackupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateBackup(ctx, req, resp)
}

func (r *BackupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadBackup(ctx, req, resp)
}

func (r *BackupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateBackup(ctx, req, resp)
}

func (r *BackupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteBackup(ctx, req, resp)
}

// ImportState imports a backup with the ID "<database_uuid>/<backup_uuid>".
func (r *BackupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected \"<database_uuid>/<backup_uuid>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("database_uuid"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
