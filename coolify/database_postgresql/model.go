package database_postgresql

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/database"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

type DatabasePostgresModel struct {
	Id                      types.String `tfsdk:"id"`
	Name                    types.String `tfsdk:"name"`
	Description             types.String `tfsdk:"description"`
	ServerUUID              types.String `tfsdk:"server_uuid"`
	ProjectUUID             types.String `tfsdk:"project_uuid"`
	EnvironmentName         types.String `tfsdk:"environment_name"`
	DestinationUUID         types.String `tfsdk:"destination_uuid"`
	Image                   types.String `tfsdk:"image"`
	IsPublic                types.Bool   `tfsdk:"is_public"`
	PublicPort              types.Int64  `tfsdk:"public_port"`
	PublicPortTimeout       types.Int64  `tfsdk:"public_port_timeout"`
	InstantDeploy           types.Bool   `tfsdk:"instant_deploy"`
	
	PostgresUser           types.String `tfsdk:"postgres_user"`
	PostgresPassword       types.String `tfsdk:"postgres_password"`
	PostgresDB             types.String `tfsdk:"postgres_db"`
	PostgresInitdbArgs     types.String `tfsdk:"postgres_initdb_args"`
	PostgresHostAuthMethod types.String `tfsdk:"postgres_host_auth_method"`
	PostgresConf           types.String `tfsdk:"postgres_conf"`

	LimitsMemory            types.String `tfsdk:"limits_memory"`
	LimitsMemorySwap        types.String `tfsdk:"limits_memory_swap"`
	LimitsMemorySwappiness  types.Int64  `tfsdk:"limits_memory_swappiness"`
	LimitsMemoryReservation types.String `tfsdk:"limits_memory_reservation"`
	LimitsCPUs              types.String `tfsdk:"limits_cpus"`
	LimitsCPUSet            types.String `tfsdk:"limits_cpuset"`
	LimitsCPUShares         types.Int64  `tfsdk:"limits_cpu_shares"`

	Status                  types.String `tfsdk:"status"`
}

func mapPostgresResourceModel(data *DatabasePostgresModel, db *database.Database) {
	data.Id = types.StringValue(db.UUID)
	data.Name = types.StringValue(db.Name)
	data.Description = configure.ValueStringValue(db.Description, data.Description)
	data.Image = types.StringValue(db.Image)
	data.IsPublic = configure.ValueBoolValue(&db.IsPublic, data.IsPublic)
	data.PublicPort = types.Int64Value(int64(db.PublicPort))
	data.PublicPortTimeout = configure.ValueInt64Value(db.PublicPortTimeout, data.PublicPortTimeout)
	
	data.PostgresUser = types.StringValue(db.PostgresUser)
	data.PostgresPassword = types.StringValue(db.PostgresPassword)
	data.PostgresDB = types.StringValue(db.PostgresDB)
	data.PostgresInitdbArgs = configure.ValueStringValue(db.PostgresInitdbArgs, data.PostgresInitdbArgs)
	data.PostgresHostAuthMethod = configure.ValueStringValue(db.PostgresHostAuthMethod, data.PostgresHostAuthMethod)
	data.PostgresConf = configure.ValueStringValue(db.PostgresConf, data.PostgresConf)

	data.LimitsMemory = types.StringValue(db.LimitsMemory)
	data.LimitsMemorySwap = types.StringValue(db.LimitsMemorySwap)
	data.LimitsMemorySwappiness = types.Int64Value(int64(db.LimitsMemorySwappiness))
	data.LimitsMemoryReservation = types.StringValue(db.LimitsMemoryReservation)
	data.LimitsCPUs = types.StringValue(db.LimitsCpus)
	data.LimitsCPUSet = configure.ValueStringValue(db.LimitsCpuset, data.LimitsCPUSet)
	data.LimitsCPUShares = types.Int64Value(int64(db.LimitsCPUShares))

	data.Status = types.StringValue(db.Status)
}
