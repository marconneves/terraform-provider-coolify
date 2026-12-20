package application_git

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ApplicationGitResource{}
var _ resource.ResourceWithImportState = &ApplicationGitResource{}
var _ resource.ResourceWithValidateConfig = &ApplicationGitResource{}

func NewApplicationGitResource() resource.Resource {
	return &ApplicationGitResource{}
}

type ApplicationGitResource struct {
	client *coolify_sdk.Sdk
}

func (r *ApplicationGitResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_git"
}

func optionalComputed(description string) schema.StringAttribute {
	return schema.StringAttribute{MarkdownDescription: description, Optional: true, Computed: true}
}

func (r *ApplicationGitResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := common.AppAttributes()

	attrs["source"] = schema.StringAttribute{
		MarkdownDescription: "Where Coolify clones the repository from: `public` (public repository, `POST /applications/public`), `github_app` (private repository through a GitHub App, `POST /applications/private-github-app`, needs `github_app_uuid`) or `deploy_key` (private repository through an SSH deploy key, `POST /applications/private-deploy-key`, needs `private_key_uuid`). Changing it forces a new application.",
		Required:            true,
		Validators:          []validator.String{common.OneOf(SourcePublic, SourceGithubApp, SourceDeployKey)},
		PlanModifiers:       []planmodifier.String{common.RequiresReplaceUnlessImported()},
	}
	attrs["github_app_uuid"] = schema.StringAttribute{
		MarkdownDescription: "UUID of the Coolify GitHub App with access to the repository. Required when `source` is `github_app`. Changing it forces a new application.",
		Optional:            true,
		PlanModifiers:       []planmodifier.String{common.RequiresReplaceUnlessImported()},
	}
	attrs["private_key_uuid"] = schema.StringAttribute{
		MarkdownDescription: "UUID of the Coolify private key registered as deploy key of the repository. Required when `source` is `deploy_key`. Changing it forces a new application.",
		Optional:            true,
		PlanModifiers:       []planmodifier.String{common.RequiresReplaceUnlessImported()},
	}
	attrs["git_repository"] = schema.StringAttribute{
		MarkdownDescription: "Repository to build. Use the HTTPS URL for `public` and `github_app` (e.g. `https://github.com/coollabsio/coolify-examples`) and the SSH form for `deploy_key` (e.g. `git@github.com:acme/api.git`). Coolify may store GitHub repositories as `owner/repo`; both forms are treated as equal.",
		Required:            true,
	}
	attrs["git_branch"] = schema.StringAttribute{
		MarkdownDescription: "Branch to build.",
		Required:            true,
	}
	attrs["git_commit_sha"] = optionalComputed("Commit to build. Coolify uses `HEAD` (the latest commit of `git_branch`) when omitted.")
	attrs["build_pack"] = schema.StringAttribute{
		MarkdownDescription: "How Coolify builds the application: `nixpacks`, `static`, `dockerfile` or `dockercompose`.",
		Required:            true,
		Validators:          []validator.String{common.OneOf("nixpacks", "static", "dockerfile", "dockercompose")},
	}
	attrs["base_directory"] = optionalComputed("Directory of the repository used as build context and for every command. Defaults to `/`.")
	attrs["publish_directory"] = optionalComputed("Directory with the build output served by the `static` build pack or by a static Nixpacks site (e.g. `/dist`).")
	attrs["install_command"] = optionalComputed("Custom install command (Nixpacks).")
	attrs["build_command"] = optionalComputed("Custom build command (Nixpacks).")
	attrs["start_command"] = optionalComputed("Custom start command (Nixpacks).")
	attrs["dockerfile_location"] = optionalComputed("Path of the Dockerfile inside `base_directory`, for the `dockerfile` build pack. Defaults to `/Dockerfile`.")
	attrs["docker_compose_location"] = optionalComputed("Path of the compose file inside `base_directory`, for the `dockercompose` build pack. Defaults to `/docker-compose.yaml`.")
	attrs["is_auto_deploy_enabled"] = schema.BoolAttribute{
		MarkdownDescription: "Deploy automatically on every push to `git_branch` (needs the GitHub App or a webhook). Coolify enables it by default.",
		Optional:            true,
		Computed:            true,
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Deploy a Coolify application built from a git repository (Nixpacks, static, Dockerfile or Docker Compose build pack). The `environment_variables` map is stored before the first deployment, and `wait_for_deployment` makes `terraform apply` wait for the build to finish.",
		Attributes:          attrs,
	}
}

func (r *ApplicationGitResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data ApplicationGitModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.Source.IsUnknown() || data.Source.IsNull() {
		return
	}

	requireOnly := func(attribute string, value bool, wanted bool) {
		if value == wanted {
			return
		}
		if wanted {
			resp.Diagnostics.AddAttributeError(path.Root(attribute), "Missing Attribute",
				fmt.Sprintf("`%s` is required when `source` is %q.", attribute, data.Source.ValueString()))
			return
		}
		resp.Diagnostics.AddAttributeError(path.Root(attribute), "Invalid Attribute",
			fmt.Sprintf("`%s` cannot be set when `source` is %q.", attribute, data.Source.ValueString()))
	}
	hasGithubApp := !data.GithubAppUUID.IsNull()
	hasPrivateKey := !data.PrivateKeyUUID.IsNull()
	source := data.Source.ValueString()
	requireOnly("github_app_uuid", hasGithubApp, source == SourceGithubApp)
	requireOnly("private_key_uuid", hasPrivateKey, source == SourceDeployKey)
}

func (r *ApplicationGitResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func (r *ApplicationGitResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateApplication(ctx, req, resp)
}

func (r *ApplicationGitResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadApplication(ctx, req, resp)
}

func (r *ApplicationGitResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateApplication(ctx, req, resp)
}

func (r *ApplicationGitResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteApplication(ctx, req, resp)
}

func (r *ApplicationGitResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
