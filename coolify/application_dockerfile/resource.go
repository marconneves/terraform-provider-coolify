package application_dockerfile

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ApplicationDockerfileResource{}
var _ resource.ResourceWithImportState = &ApplicationDockerfileResource{}

func NewApplicationDockerfileResource() resource.Resource {
	return &ApplicationDockerfileResource{}
}

type ApplicationDockerfileResource struct {
	client *coolify_sdk.Sdk
}

func (r *ApplicationDockerfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_dockerfile"
}

func (r *ApplicationDockerfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := common.AppAttributes()
	attrs["dockerfile"] = schema.StringAttribute{
		MarkdownDescription: "Dockerfile content, in plain text (the provider base64-encodes it for the API). Coolify builds the image from it without a git repository. When `ports_exposes` is omitted Coolify takes the port from the `EXPOSE` instruction.",
		Required:            true,
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Deploy a Coolify application built from a Dockerfile given inline, without a git repository (`POST /applications/dockerfile`). The `environment_variables` map is stored before the first deployment, and `wait_for_deployment` makes `terraform apply` wait for the build to finish.",
		Attributes:          attrs,
	}
}

func (r *ApplicationDockerfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func (r *ApplicationDockerfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateApplication(ctx, req, resp)
}

func (r *ApplicationDockerfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadApplication(ctx, req, resp)
}

func (r *ApplicationDockerfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateApplication(ctx, req, resp)
}

func (r *ApplicationDockerfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteApplication(ctx, req, resp)
}

func (r *ApplicationDockerfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
