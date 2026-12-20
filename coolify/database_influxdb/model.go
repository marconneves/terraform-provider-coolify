package database_influxdb

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/database"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// DatabaseInfluxDBModel is the Terraform state of a InfluxDB database.
type DatabaseInfluxDBModel struct {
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

	InfluxdbAdminUser     types.String `tfsdk:"influxdb_admin_user"`
	InfluxdbAdminPassword types.String `tfsdk:"influxdb_admin_password"`
	InfluxdbAdminToken    types.String `tfsdk:"influxdb_admin_token"`
	InfluxdbOrg           types.String `tfsdk:"influxdb_org"`
	InfluxdbBucket        types.String `tfsdk:"influxdb_bucket"`

	LimitsMemory            types.String `tfsdk:"limits_memory"`
	LimitsMemorySwap        types.String `tfsdk:"limits_memory_swap"`
	LimitsMemorySwappiness  types.Int64  `tfsdk:"limits_memory_swappiness"`
	LimitsMemoryReservation types.String `tfsdk:"limits_memory_reservation"`
	LimitsCPUs              types.String `tfsdk:"limits_cpus"`
	LimitsCPUSet            types.String `tfsdk:"limits_cpuset"`
	LimitsCPUShares         types.Int64  `tfsdk:"limits_cpu_shares"`

	Status types.String `tfsdk:"status"`
}

// mapInfluxDBResourceModel copies the API view of the database into data. Values the
// API does not return (for example passwords without the read:sensitive
// ability) keep their current value.
func mapInfluxDBResourceModel(data *DatabaseInfluxDBModel, db *database.Database) {
	data.Id = types.StringValue(db.UUID)
	data.Name = types.StringValue(db.Name)
	data.Description = configure.ValueStringValue(db.Description, data.Description)
	data.Image = types.StringValue(db.Image)
	data.IsPublic = types.BoolValue(db.IsPublic)
	data.PublicPort = types.Int64Value(int64(db.PublicPort))
	data.PublicPortTimeout = configure.ValueInt64Value(db.PublicPortTimeout, data.PublicPortTimeout)

	data.InfluxdbAdminUser = configure.ValueStringValue(db.InfluxdbAdminUser, data.InfluxdbAdminUser)
	data.InfluxdbAdminPassword = configure.ValueStringValue(db.InfluxdbAdminPassword, data.InfluxdbAdminPassword)
	data.InfluxdbAdminToken = configure.ValueStringValue(db.InfluxdbAdminToken, data.InfluxdbAdminToken)
	data.InfluxdbOrg = configure.ValueStringValue(db.InfluxdbOrg, data.InfluxdbOrg)
	data.InfluxdbBucket = configure.ValueStringValue(db.InfluxdbBucket, data.InfluxdbBucket)

	data.LimitsMemory = types.StringValue(db.LimitsMemory)
	data.LimitsMemorySwap = types.StringValue(db.LimitsMemorySwap)
	data.LimitsMemorySwappiness = types.Int64Value(int64(db.LimitsMemorySwappiness))
	data.LimitsMemoryReservation = types.StringValue(db.LimitsMemoryReservation)
	data.LimitsCPUs = types.StringValue(db.LimitsCpus)
	data.LimitsCPUSet = configure.ValueStringValue(db.LimitsCpuset, data.LimitsCPUSet)
	data.LimitsCPUShares = types.Int64Value(int64(db.LimitsCPUShares))

	data.Status = types.StringValue(db.Status)
}
