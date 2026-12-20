package application_scheduled_task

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

var _ resource.Resource = &ApplicationScheduledTaskResource{}
var _ resource.ResourceWithImportState = &ApplicationScheduledTaskResource{}

func NewApplicationScheduledTaskResource() resource.Resource {
	return &ApplicationScheduledTaskResource{}
}

type ApplicationScheduledTaskResource struct {
	client *coolify_sdk.Sdk
}

func (r *ApplicationScheduledTaskResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_scheduled_task"
}

func (r *ApplicationScheduledTaskResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a scheduled task (cron job) that Coolify runs inside a container of an application.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Scheduled task UUID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"application_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the application. Changing it forces a new task.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Task name.",
				Required:            true,
			},
			"command": schema.StringAttribute{
				MarkdownDescription: "Command to run in the container (e.g. `php artisan schedule:run`).",
				Required:            true,
			},
			"frequency": schema.StringAttribute{
				MarkdownDescription: "Cron expression (`*/5 * * * *`) or one of Coolify's shortcuts (`every_minute`, `hourly`, `daily`, `weekly`, `monthly`, `yearly`).",
				Required:            true,
			},
			"container": schema.StringAttribute{
				MarkdownDescription: "Container to run the command in. Only needed for Docker Compose applications with more than one service; defaults to the application container. Removing the attribute does not clear a container already set: set it to `\"\"` instead.",
				Optional:            true,
			},
			"timeout": schema.Int64Attribute{
				MarkdownDescription: "Timeout of a run in seconds. Coolify defaults to `300`.",
				Optional:            true,
				Computed:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the task runs. Coolify defaults to `true`; an enabled task needs a token with the deploy permission.",
				Optional:            true,
				Computed:            true,
			},
		},
	}
}

func (r *ApplicationScheduledTaskResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func (r *ApplicationScheduledTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateTask(ctx, req, resp)
}

func (r *ApplicationScheduledTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadTask(ctx, req, resp)
}

func (r *ApplicationScheduledTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateTask(ctx, req, resp)
}

func (r *ApplicationScheduledTaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteTask(ctx, req, resp)
}

// ImportState accepts "<application_uuid>/<task_uuid>".
func (r *ApplicationScheduledTaskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("Expected \"<application_uuid>/<task_uuid>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("application_uuid"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
