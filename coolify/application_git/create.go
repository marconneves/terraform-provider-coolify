package application_git

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/application"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// createRequest builds the payload shared by the three git create endpoints.
func createRequest(data *ApplicationGitModel) (*application.CreatePublicRequest, error) {
	request := &application.CreatePublicRequest{
		ProjectUUID:   data.ProjectUUID.ValueString(),
		ServerUUID:    data.ServerUUID.ValueString(),
		GitRepository: data.GitRepository.ValueString(),
		GitBranch:     data.GitBranch.ValueString(),
		BuildPack:     data.BuildPack.ValueString(),

		GitCommitSHA:          configure.ValueStringPointer(data.GitCommitSHA),
		BaseDirectory:         configure.ValueStringPointer(data.BaseDirectory),
		PublishDirectory:      configure.ValueStringPointer(data.PublishDirectory),
		InstallCommand:        configure.ValueStringPointer(data.InstallCommand),
		BuildCommand:          configure.ValueStringPointer(data.BuildCommand),
		StartCommand:          configure.ValueStringPointer(data.StartCommand),
		DockerfileLocation:    configure.ValueStringPointer(data.DockerfileLocation),
		DockerComposeLocation: configure.ValueStringPointer(data.DockerComposeLocation),
	}
	if !data.IsAutoDeployEnabled.IsNull() && !data.IsAutoDeployEnabled.IsUnknown() {
		request.IsAutoDeployEnabled = data.IsAutoDeployEnabled.ValueBoolPointer()
	}
	if err := data.ApplyCreateFields(request); err != nil {
		return nil, err
	}
	return request, nil
}

// createApplication calls the create endpoint that matches the source.
func (r *ApplicationGitResource) createApplication(ctx context.Context, data *ApplicationGitModel) (string, error) {
	request, err := createRequest(data)
	if err != nil {
		return "", err
	}

	var uuid *string
	switch data.Source.ValueString() {
	case SourceGithubApp:
		githubRequest := &application.CreatePrivateGithubAppRequest{}
		if err := common.MergeJSON(githubRequest, request); err != nil {
			return "", err
		}
		githubRequest.GithubAppUUID = data.GithubAppUUID.ValueString()
		res, err := r.client.Application.CreatePrivateGithubApp(ctx, githubRequest)
		if err != nil {
			return "", err
		}
		uuid = res.UUID
	case SourceDeployKey:
		deployKeyRequest := &application.CreatePrivateDeployKeyRequest{}
		if err := common.MergeJSON(deployKeyRequest, request); err != nil {
			return "", err
		}
		deployKeyRequest.PrivateKeyUUID = data.PrivateKeyUUID.ValueString()
		res, err := r.client.Application.CreatePrivateDeployKey(ctx, deployKeyRequest)
		if err != nil {
			return "", err
		}
		uuid = res.UUID
	default:
		res, err := r.client.Application.CreatePublic(ctx, request)
		if err != nil {
			return "", err
		}
		uuid = res.UUID
	}
	if uuid == nil || *uuid == "" {
		return "", fmt.Errorf("coolify did not return the uuid of the new application")
	}
	return *uuid, nil
}

func (r *ApplicationGitResource) CreateApplication(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ApplicationGitModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	uuid, err := r.createApplication(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create git application, got error: %s", err))
		return
	}

	deploymentUUID, diags := common.AfterCreate(ctx, r.client, uuid, &data.AppFields)
	resp.Diagnostics.Append(diags...)

	if !r.refresh(ctx, uuid, &data, &resp.Diagnostics) {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if resp.Diagnostics.HasError() || deploymentUUID == "" {
		return
	}

	if err := common.Await(ctx, r.client, deploymentUUID, data.Deployment()); err != nil {
		resp.Diagnostics.AddError("Deployment Failed", fmt.Sprintf("Application %s was created, but its deployment did not succeed: %s", uuid, err))
	}
}

// refresh reads the application back into data. It reports false when the
// application could not be read and the state must not be written.
func (r *ApplicationGitResource) refresh(ctx context.Context, uuid string, data *ApplicationGitModel, diags *diag.Diagnostics) bool {
	app, found, d := common.Refresh(ctx, r.client, uuid, &data.AppFields)
	diags.Append(d...)
	if d.HasError() {
		return false
	}
	if !found {
		diags.AddError("Client Error", fmt.Sprintf("Application %s was not found right after being written.", uuid))
		return false
	}
	mapApplicationToModel(data, app)
	return true
}
