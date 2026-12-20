package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_backup"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_clickhouse"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_dragonfly"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_influxdb"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_keydb"
	"github.com/marconneves/terraform-provider-coolify/coolify/database_mongodb"
)

// databaseResources lists the database resources added on top of the ones in provider.go.
func databaseResources() []func() resource.Resource {
	return []func() resource.Resource{
		database_mongodb.NewMongoDBResource,
		database_keydb.NewKeyDBResource,
		database_dragonfly.NewDragonflyResource,
		database_clickhouse.NewClickhouseResource,
		database_influxdb.NewInfluxDBResource,
		database_backup.NewBackupResource,
	}
}

// databaseDataSources lists the database data sources added on top of the ones in provider.go.
func databaseDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		database_mongodb.NewMongoDBDataSource,
		database_keydb.NewKeyDBDataSource,
		database_dragonfly.NewDragonflyDataSource,
		database_clickhouse.NewClickhouseDataSource,
		database_influxdb.NewInfluxDBDataSource,
	}
}
