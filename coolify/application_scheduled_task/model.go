package application_scheduled_task

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/models"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// ApplicationScheduledTaskModel describes the Terraform state of a scheduled
// task (cron job) run inside an application container.
type ApplicationScheduledTaskModel struct {
	Id              types.String `tfsdk:"id"`
	ApplicationUUID types.String `tfsdk:"application_uuid"`
	Name            types.String `tfsdk:"name"`
	Command         types.String `tfsdk:"command"`
	Frequency       types.String `tfsdk:"frequency"`
	Container       types.String `tfsdk:"container"`
	Timeout         types.Int64  `tfsdk:"timeout"`
	Enabled         types.Bool   `tfsdk:"enabled"`
}

// mapTaskToModel copies the task returned by the API.
func mapTaskToModel(data *ApplicationScheduledTaskModel, task *models.ScheduledTask) {
	if task.UUID != nil {
		data.Id = types.StringValue(*task.UUID)
	}
	data.Name = configure.ValueStringValue(task.Name, data.Name)
	data.Command = configure.ValueStringValue(task.Command, data.Command)
	data.Frequency = configure.ValueStringValue(task.Frequency, data.Frequency)
	if task.Container == nil || *task.Container == "" {
		// Coolify answers null or "" when no container is set.
		if !data.Container.IsNull() && data.Container.ValueString() != "" {
			data.Container = types.StringNull()
		}
	} else {
		data.Container = types.StringValue(*task.Container)
	}
	data.Timeout = configure.ValueInt64Value(task.Timeout, data.Timeout)
	data.Enabled = configure.ValueBoolValue(task.Enabled, data.Enabled)
}
