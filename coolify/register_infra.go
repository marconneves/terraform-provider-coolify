package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// infraResources lists the infra resources added on top of the ones in provider.go.
func infraResources() []func() resource.Resource {
	return []func() resource.Resource{}
}

// infraDataSources lists the infra data sources added on top of the ones in provider.go.
func infraDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{}
}
