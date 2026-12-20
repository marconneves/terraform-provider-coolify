package application_git

import (
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// Git sources accepted by the source attribute.
const (
	SourcePublic    = "public"
	SourceGithubApp = "github_app"
	SourceDeployKey = "deploy_key"
)

// ApplicationGitModel describes the Terraform state of an application built
// by Coolify from a git repository.
type ApplicationGitModel struct {
	common.AppFields

	Source         types.String `tfsdk:"source"`
	GithubAppUUID  types.String `tfsdk:"github_app_uuid"`
	PrivateKeyUUID types.String `tfsdk:"private_key_uuid"`

	GitRepository types.String `tfsdk:"git_repository"`
	GitBranch     types.String `tfsdk:"git_branch"`
	GitCommitSHA  types.String `tfsdk:"git_commit_sha"`
	BuildPack     types.String `tfsdk:"build_pack"`

	BaseDirectory         types.String `tfsdk:"base_directory"`
	PublishDirectory      types.String `tfsdk:"publish_directory"`
	InstallCommand        types.String `tfsdk:"install_command"`
	BuildCommand          types.String `tfsdk:"build_command"`
	StartCommand          types.String `tfsdk:"start_command"`
	DockerfileLocation    types.String `tfsdk:"dockerfile_location"`
	DockerComposeLocation types.String `tfsdk:"docker_compose_location"`
	IsAutoDeployEnabled   types.Bool   `tfsdk:"is_auto_deploy_enabled"`
}

// mapApplicationToModel copies the git specific fields returned by the API.
// The shared fields are mapped by common.Refresh.
func mapApplicationToModel(data *ApplicationGitModel, app *application.Application) {
	if data.GitRepository.IsNull() || data.GitRepository.IsUnknown() || !sameRepository(data.GitRepository.ValueString(), app.GitRepository) {
		data.GitRepository = types.StringValue(app.GitRepository)
	}
	data.GitBranch = types.StringValue(app.GitBranch)
	data.GitCommitSHA = types.StringValue(app.GitCommitSHA)
	data.BuildPack = types.StringValue(app.BuildPack)
	data.BaseDirectory = types.StringValue(app.BaseDirectory)
	data.PublishDirectory = types.StringValue(app.PublishDirectory)
	data.InstallCommand = types.StringValue(app.InstallCommand)
	data.BuildCommand = types.StringValue(app.BuildCommand)
	data.StartCommand = types.StringValue(app.StartCommand)
	data.DockerfileLocation = types.StringValue(app.DockerfileLocation)
	data.DockerComposeLocation = types.StringValue(app.DockerComposeLocation)

	var autoDeploy *bool
	if app.Settings != nil {
		autoDeploy = app.Settings.IsAutoDeployEnabled
	}
	data.IsAutoDeployEnabled = configure.ValueBoolValue(autoDeploy, data.IsAutoDeployEnabled)
}

// sameRepository reports whether two repository references point at the same
// repository. Coolify stores GitHub repositories as "owner/repo", while the
// configuration may hold the full URL ("https://github.com/owner/repo.git")
// or the SSH form ("git@github.com:owner/repo.git").
func sameRepository(a, b string) bool {
	return normalizeRepository(a) == normalizeRepository(b)
}

func normalizeRepository(repository string) string {
	r := strings.ToLower(strings.TrimSpace(repository))
	for _, prefix := range []string{"https://", "http://", "ssh://", "git://"} {
		r = strings.TrimPrefix(r, prefix)
	}
	if at := strings.Index(r, "@"); at >= 0 {
		r = r[at+1:]
	}
	r = strings.Replace(r, ":", "/", 1)
	r = strings.TrimSuffix(strings.TrimSuffix(r, "/"), ".git")
	parts := strings.Split(r, "/")
	if len(parts) > 2 && strings.Contains(parts[0], ".") {
		parts = parts[1:]
	}
	return strings.Join(parts, "/")
}
