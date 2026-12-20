package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// databaseResources lists the database resources added on top of the ones in provider.go.
func databaseResources() []func() resource.Resource {
	return []func() resource.Resource{}
}

// databaseDataSources lists the database data sources added on top of the ones in provider.go.
func databaseDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
