package service_scheduled_task

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	"github.com/marconneves/coolify-sdk-go/models"
	sdkservice "github.com/marconneves/coolify-sdk-go/service"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ServiceScheduledTaskResource{}
var _ resource.ResourceWithImportState = &ServiceScheduledTaskResource{}

func NewServiceScheduledTaskResource() resource.Resource {
	return &ServiceScheduledTaskResource{}
}

type ServiceScheduledTaskResource struct {
	client *coolify_sdk.Sdk
}

// ServiceScheduledTaskModel describes a scheduled task of a Coolify service.
type ServiceScheduledTaskModel struct {
	Id          types.String `tfsdk:"id"`
	ServiceUUID types.String `tfsdk:"service_uuid"`
	Name        types.String `tfsdk:"name"`
	Command     types.String `tfsdk:"command"`
	Frequency   types.String `tfsdk:"frequency"`
	Container   types.String `tfsdk:"container"`
	Timeout     types.Int64  `tfsdk:"timeout"`
	UseShell    types.Bool   `tfsdk:"use_shell"`
	Enabled     types.Bool   `tfsdk:"enabled"`
}

func (r *ServiceScheduledTaskResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_service_scheduled_task"
}

func (r *ServiceScheduledTaskResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a scheduled task (cron job) that runs a command in a container of a Coolify service.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Scheduled task UUID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"service_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the service the task belongs to.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Task name.",
				Required:            true,
			},
			"command": schema.StringAttribute{
				MarkdownDescription: "Command to run.",
				Required:            true,
			},
			"frequency": schema.StringAttribute{
				MarkdownDescription: "Cron expression (e.g. `0 3 * * *`) or a shortcut such as `daily` or `hourly`.",
				Required:            true,
			},
			"container": schema.StringAttribute{
				MarkdownDescription: "Name of the compose service (container) that runs the command.",
				Optional:            true,
			},
			"timeout": schema.Int64Attribute{
				MarkdownDescription: "Timeout in seconds. Coolify defaults it to 300 (max 36000).",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"use_shell": schema.BoolAttribute{
				MarkdownDescription: "Run the command with `sh -c`. Set it to `false` for containers without a shell: the command is then split into arguments and run directly. Coolify defaults it to `true`.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the task runs. Coolify defaults it to `true`; an enabled task needs a token with the deploy ability.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *ServiceScheduledTaskResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func boolPointer(b types.Bool) *bool {
	if b.IsNull() || b.IsUnknown() {
		return nil
	}
	return b.ValueBoolPointer()
}

func mapTaskToModel(data *ServiceScheduledTaskModel, task *models.ScheduledTask) {
	data.Id = configure.ValueStringValue(task.UUID, data.Id)
	data.Name = configure.ValueStringValue(task.Name, data.Name)
	data.Command = configure.ValueStringValue(task.Command, data.Command)
	data.Frequency = configure.ValueStringValue(task.Frequency, data.Frequency)
	if task.Container != nil && *task.Container != "" {
		data.Container = types.StringValue(*task.Container)
	} else {
		data.Container = types.StringNull()
	}
	data.Timeout = configure.ValueInt64Value(task.Timeout, data.Timeout)
	data.UseShell = configure.ValueBoolValue(task.UseShell, data.UseShell)
	data.Enabled = configure.ValueBoolValue(task.Enabled, data.Enabled)
}

func (r *ServiceScheduledTaskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ServiceScheduledTaskModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := sdkservice.CreateScheduledTaskRequest{
		Name:      data.Name.ValueString(),
		Command:   data.Command.ValueString(),
		Frequency: data.Frequency.ValueString(),
		Container: configure.ValueStringPointer(data.Container),
		Timeout:   configure.Int64ToUintPtr(data.Timeout),
		UseShell:  boolPointer(data.UseShell),
		Enabled:   boolPointer(data.Enabled),
	}
	task, err := r.client.Service.CreateScheduledTask(ctx, data.ServiceUUID.ValueString(), &body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create service scheduled task, got error: %s", err))
		return
	}
	if task.UUID == nil || *task.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify created the scheduled task but returned no UUID.")
		return
	}
	data.Id = types.StringValue(*task.UUID)

	resp.Diagnostics.Append(r.refresh(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceScheduledTaskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ServiceScheduledTaskModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task, err := r.find(ctx, data.ServiceUUID.ValueString(), data.Id.ValueString())
	if sdkclient.IsNotFound(err) || (err == nil && task == nil) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to list scheduled tasks of service %s: %s", data.ServiceUUID.ValueString(), err))
		return
	}
	mapTaskToModel(&data, task)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ServiceScheduledTaskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ServiceScheduledTaskModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	plan.Id = state.Id

	body := sdkservice.UpdateScheduledTaskRequest{
		Name:      configure.DiffString(plan.Name, state.Name),
		Command:   configure.DiffString(plan.Command, state.Command),
		Frequency: configure.DiffString(plan.Frequency, state.Frequency),
		Container: configure.DiffString(plan.Container, state.Container),
		Timeout:   configure.DiffInt64(plan.Timeout, state.Timeout),
		UseShell:  configure.DiffBool(plan.UseShell, state.UseShell),
		Enabled:   configure.DiffBool(plan.Enabled, state.Enabled),
	}
	if plan.Container.IsNull() && !state.Container.IsNull() {
		// Back to the default container.
		cleared := ""
		body.Container = &cleared
	}

	// Coolify answers 400 "Empty JSON." to an empty PATCH.
	empty, err := sdkclient.IsEmptyJSONObject(&body)
	if err != nil {
		resp.Diagnostics.AddError("Internal Error", fmt.Sprintf("Unable to encode the scheduled task update: %s", err))
		return
	}
	if !empty {
		if _, err := r.client.Service.UpdateScheduledTask(ctx, plan.ServiceUUID.ValueString(), plan.Id.ValueString(), &body); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update service scheduled task, got error: %s", err))
			return
		}
	}

	resp.Diagnostics.Append(r.refresh(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ServiceScheduledTaskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ServiceScheduledTaskModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.Service.DeleteScheduledTask(ctx, data.ServiceUUID.ValueString(), data.Id.ValueString())
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete service scheduled task, got error: %s", err))
	}
}

// ImportState accepts "<service_uuid>/<task_uuid>".
func (r *ServiceScheduledTaskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected \"<service_uuid>/<task_uuid>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("service_uuid"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// find returns the task with the given UUID, or nil when the service has none.
func (r *ServiceScheduledTaskResource) find(ctx context.Context, serviceUUID, taskUUID string) (*models.ScheduledTask, error) {
	tasks, err := r.client.Service.ListScheduledTasks(ctx, serviceUUID)
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		if tasks[i].UUID != nil && *tasks[i].UUID == taskUUID {
			return &tasks[i], nil
		}
	}
	return nil, nil
}

// refresh reads the task back after a write. There is no GET for a single
// task, so it goes through the list.
func (r *ServiceScheduledTaskResource) refresh(ctx context.Context, data *ServiceScheduledTaskModel) diag.Diagnostics {
	var diags diag.Diagnostics
	task, err := r.find(ctx, data.ServiceUUID.ValueString(), data.Id.ValueString())
	if err != nil {
		diags.AddError("Client Error", fmt.Sprintf("Unable to read scheduled task %s, got error: %s", data.Id.ValueString(), err))
		return diags
	}
	if task == nil {
		diags.AddError("Client Error", fmt.Sprintf("Scheduled task %s not found on service %s after the API call.", data.Id.ValueString(), data.ServiceUUID.ValueString()))
		return diags
	}
	mapTaskToModel(data, task)
	return diags
}
