package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_datasource"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_dockerfile"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_git"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_scheduled_task"
	"github.com/marconneves/terraform-provider-coolify/coolify/application_storage"
)

// applicationResources lists the application resources added on top of the ones in provider.go.
func applicationResources() []func() resource.Resource {
	return []func() resource.Resource{
		application_git.NewApplicationGitResource,
		application_dockerfile.NewApplicationDockerfileResource,
		application_storage.NewApplicationStorageResource,
		application_scheduled_task.NewApplicationScheduledTaskResource,
	}
}

// applicationDataSources lists the application data sources added on top of the ones in provider.go.
func applicationDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		application_datasource.NewApplicationDataSource,
	}
}
