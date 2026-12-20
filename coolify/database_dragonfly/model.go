package database_dragonfly

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/database"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// DatabaseDragonflyModel is the Terraform state of a DragonFly database.
type DatabaseDragonflyModel struct {
	Id                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Description       types.String `tfsdk:"description"`
	ServerUUID        types.String `tfsdk:"server_uuid"`
	ProjectUUID       types.String `tfsdk:"project_uuid"`
	EnvironmentName   types.String `tfsdk:"environment_name"`
	DestinationUUID   types.String `tfsdk:"destination_uuid"`
	Image             types.String `tfsdk:"image"`
	IsPublic          types.Bool   `tfsdk:"is_public"`
	PublicPort        types.Int64  `tfsdk:"public_port"`
	PublicPortTimeout types.Int64  `tfsdk:"public_port_timeout"`
	InstantDeploy     types.Bool   `tfsdk:"instant_deploy"`

	DragonflyPassword types.String `tfsdk:"dragonfly_password"`

	LimitsMemory            types.String `tfsdk:"limits_memory"`
	LimitsMemorySwap        types.String `tfsdk:"limits_memory_swap"`
	LimitsMemorySwappiness  types.Int64  `tfsdk:"limits_memory_swappiness"`
	LimitsMemoryReservation types.String `tfsdk:"limits_memory_reservation"`
	LimitsCPUs              types.String `tfsdk:"limits_cpus"`
	LimitsCPUSet            types.String `tfsdk:"limits_cpuset"`
	LimitsCPUShares         types.Int64  `tfsdk:"limits_cpu_shares"`

	Status types.String `tfsdk:"status"`
}

// mapDragonflyResourceModel copies the API view of the database into data. Values the
// API does not return (for example passwords without the read:sensitive
// ability) keep their current value.
func mapDragonflyResourceModel(data *DatabaseDragonflyModel, db *database.Database) {
	data.Id = types.StringValue(db.UUID)
	data.Name = types.StringValue(db.Name)
	data.Description = configure.ValueStringValue(db.Description, data.Description)
	data.Image = types.StringValue(db.Image)
	data.IsPublic = types.BoolValue(db.IsPublic)
	data.PublicPort = types.Int64Value(int64(db.PublicPort))
	data.PublicPortTimeout = configure.ValueInt64Value(db.PublicPortTimeout, data.PublicPortTimeout)

	data.DragonflyPassword = configure.ValueStringValue(db.DragonflyPassword, data.DragonflyPassword)

	data.LimitsMemory = types.StringValue(db.LimitsMemory)
	data.LimitsMemorySwap = types.StringValue(db.LimitsMemorySwap)
	data.LimitsMemorySwappiness = types.Int64Value(int64(db.LimitsMemorySwappiness))
	data.LimitsMemoryReservation = types.StringValue(db.LimitsMemoryReservation)
	data.LimitsCPUs = types.StringValue(db.LimitsCpus)
	data.LimitsCPUSet = configure.ValueStringValue(db.LimitsCpuset, data.LimitsCPUSet)
	data.LimitsCPUShares = types.Int64Value(int64(db.LimitsCPUShares))

	data.Status = types.StringValue(db.Status)
}
