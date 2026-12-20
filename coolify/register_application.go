package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// applicationResources lists the application resources added on top of the ones in provider.go.
func applicationResources() []func() resource.Resource {
	return []func() resource.Resource{}
}

// applicationDataSources lists the application data sources added on top of the ones in provider.go.
func applicationDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
