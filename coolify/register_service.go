package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/terraform-provider-coolify/coolify/service"
	"github.com/marconneves/terraform-provider-coolify/coolify/service_env"
	"github.com/marconneves/terraform-provider-coolify/coolify/service_scheduled_task"
)

// serviceResources lists the service resources added on top of the ones in provider.go.
func serviceResources() []func() resource.Resource {
	return []func() resource.Resource{
		service.NewServiceResource,
		service_env.NewServiceEnvResource,
		service_scheduled_task.NewServiceScheduledTaskResource,
	}
}

// serviceDataSources lists the service data sources added on top of the ones in provider.go.
func serviceDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		service.NewServiceDataSource,
	}
}
