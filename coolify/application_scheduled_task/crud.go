package application_scheduled_task

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/application"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	"github.com/marconneves/coolify-sdk-go/models"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

func boolPointer(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueBoolPointer()
}

// find returns the task with the given uuid (nil when the application or the
// task no longer exists).
func (r *ApplicationScheduledTaskResource) find(ctx context.Context, applicationUUID, taskUUID string) (*models.ScheduledTask, error) {
	tasks, err := r.client.Application.ListScheduledTasks(ctx, applicationUUID)
	if sdkclient.IsNotFound(err) {
		return nil, nil
	}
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

func (r *ApplicationScheduledTaskResource) CreateTask(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ApplicationScheduledTaskModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task, err := r.client.Application.CreateScheduledTask(ctx, data.ApplicationUUID.ValueString(), &application.CreateScheduledTaskRequest{
		Name:      data.Name.ValueString(),
		Command:   data.Command.ValueString(),
		Frequency: data.Frequency.ValueString(),
		Container: configure.ValueStringPointer(data.Container),
		Timeout:   configure.Int64ToUintPtr(data.Timeout),
		Enabled:   boolPointer(data.Enabled),
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create scheduled task, got error: %s", err))
		return
	}
	if task.UUID == nil || *task.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify did not return the uuid of the new scheduled task.")
		return
	}

	mapTaskToModel(&data, task)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationScheduledTaskResource) ReadTask(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ApplicationScheduledTaskModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	task, err := r.find(ctx, data.ApplicationUUID.ValueString(), data.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read scheduled task, got error: %s", err))
		return
	}
	if task == nil {
		// Deleted outside Terraform (or with its application).
		resp.State.RemoveResource(ctx)
		return
	}
	mapTaskToModel(&data, task)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationScheduledTaskResource) UpdateTask(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ApplicationScheduledTaskModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	applicationUUID, taskUUID := state.ApplicationUUID.ValueString(), state.Id.ValueString()

	request := &application.UpdateScheduledTaskRequest{
		Name:      configure.DiffString(plan.Name, state.Name),
		Command:   configure.DiffString(plan.Command, state.Command),
		Frequency: configure.DiffString(plan.Frequency, state.Frequency),
		Container: configure.DiffString(plan.Container, state.Container),
		Timeout:   configure.DiffInt64(plan.Timeout, state.Timeout),
		Enabled:   configure.DiffBool(plan.Enabled, state.Enabled),
	}

	var task *models.ScheduledTask
	var err error
	if *request == (application.UpdateScheduledTaskRequest{}) {
		// Nothing to send: Coolify rejects an empty body.
		task, err = r.find(ctx, applicationUUID, taskUUID)
	} else {
		task, err = r.client.Application.UpdateScheduledTask(ctx, applicationUUID, taskUUID, request)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update scheduled task, got error: %s", err))
		return
	}
	if task == nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Scheduled task %s was not found.", taskUUID))
		return
	}
	mapTaskToModel(&plan, task)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ApplicationScheduledTaskResource) DeleteTask(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ApplicationScheduledTaskModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Application.DeleteScheduledTask(ctx, data.ApplicationUUID.ValueString(), data.Id.ValueString())
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete scheduled task, got error: %s", err))
	}
}
