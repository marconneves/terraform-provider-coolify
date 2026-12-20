package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/terraform-provider-coolify/coolify/destination"
	"github.com/marconneves/terraform-provider-coolify/coolify/private_key"
	"github.com/marconneves/terraform-provider-coolify/coolify/project_environment"
	"github.com/marconneves/terraform-provider-coolify/coolify/s3_storage"
	"github.com/marconneves/terraform-provider-coolify/coolify/server"
	"github.com/marconneves/terraform-provider-coolify/coolify/version"
)

// infraResources lists the infra resources added on top of the ones in provider.go.
func infraResources() []func() resource.Resource {
	return []func() resource.Resource{
		private_key.NewPrivateKeyResource,
		project_environment.NewEnvironmentResource,
		s3_storage.NewS3StorageResource,
		destination.NewDestinationResource,
	}
}

// infraDataSources lists the infra data sources added on top of the ones in provider.go.
func infraDataSources() []func() datasource.DataSource {
	return []func() datasource.DataSource{
		server.NewServersDataSource,
		version.NewVersionDataSource,
	}
}
