package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// serviceResources lists the service resources added on top of the ones in provider.go.
func serviceResources() []func() resource.Resource {
	return []func() resource.Resource{}
}

// serviceDataSources lists the service data sources added on top of the ones in provider.go.
func serviceDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
