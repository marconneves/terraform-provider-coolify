package s3_storage

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	"github.com/marconneves/coolify-sdk-go/s3storage"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &S3StorageResource{}
var _ resource.ResourceWithImportState = &S3StorageResource{}

func NewS3StorageResource() resource.Resource {
	return &S3StorageResource{}
}

type S3StorageResource struct {
	client *coolify_sdk.Sdk
}

// S3StorageModel is the state of the coolify_s3_storage resource.
type S3StorageModel struct {
	Id                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	Endpoint             types.String `tfsdk:"endpoint"`
	Bucket               types.String `tfsdk:"bucket"`
	Region               types.String `tfsdk:"region"`
	Key                  types.String `tfsdk:"key"`
	Secret               types.String `tfsdk:"secret"`
	UsePathStyleEndpoint types.Bool   `tfsdk:"use_path_style_endpoint"`
	SkipTLSVerification  types.Bool   `tfsdk:"skip_tls_verification"`
	IsUsable             types.Bool   `tfsdk:"is_usable"`
}

func (r *S3StorageResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_s3_storage"
}

func (r *S3StorageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	useState := []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	boolUseState := []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a Coolify S3 storage (an S3-compatible bucket used for database backups).",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "S3 storage UUID",
				Computed:            true,
				PlanModifiers:       useState,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "A friendly name for the storage",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Storage description",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       useState,
			},
			"endpoint": schema.StringAttribute{
				MarkdownDescription: "The S3-compatible endpoint URL, e.g. `https://s3.amazonaws.com`",
				Required:            true,
			},
			"bucket": schema.StringAttribute{
				MarkdownDescription: "Bucket name",
				Required:            true,
			},
			"region": schema.StringAttribute{
				MarkdownDescription: "Bucket region",
				Required:            true,
			},
			"key": schema.StringAttribute{
				MarkdownDescription: "Access key. The API does not return it: the provider keeps the configured value and does not detect changes made outside Terraform.",
				Required:            true,
				Sensitive:           true,
			},
			"secret": schema.StringAttribute{
				MarkdownDescription: "Secret key. The API does not return it: the provider keeps the configured value and does not detect changes made outside Terraform.",
				Required:            true,
				Sensitive:           true,
			},
			"use_path_style_endpoint": schema.BoolAttribute{
				MarkdownDescription: "Use path-style URLs (`endpoint/bucket`). Coolify picks a default from the endpoint when it is not set.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       boolUseState,
			},
			"skip_tls_verification": schema.BoolAttribute{
				MarkdownDescription: "Do not check the TLS certificate of the endpoint (self-signed or private CA certificates).",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       boolUseState,
			},
			"is_usable": schema.BoolAttribute{
				MarkdownDescription: "Whether Coolify marks the storage as usable",
				Computed:            true,
			},
		},
	}
}

func (r *S3StorageResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func optionalBool(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}

func mapS3StorageModel(data *S3StorageModel, s *s3storage.GetResponse) {
	if s.UUID != nil {
		data.Id = types.StringValue(*s.UUID)
	}
	data.Name = configure.ValueStringValue(s.Name, data.Name)
	data.Description = types.StringValue("")
	if s.Description != nil {
		data.Description = types.StringValue(*s.Description)
	}
	data.Endpoint = configure.ValueStringValue(s.Endpoint, data.Endpoint)
	data.Bucket = configure.ValueStringValue(s.Bucket, data.Bucket)
	data.Region = configure.ValueStringValue(s.Region, data.Region)
	data.UsePathStyleEndpoint = configure.ValueBoolValue(s.UsePathStyleEndpoint, data.UsePathStyleEndpoint)
	data.SkipTLSVerification = configure.ValueBoolValue(s.SkipTLSVerification, data.SkipTLSVerification)
	data.IsUsable = configure.ValueBoolValue(s.IsUsable, data.IsUsable)
	// key and secret are not returned: they keep their current value.
}

func (r *S3StorageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan S3StorageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := s3storage.CreateRequest{
		Name:                 plan.Name.ValueString(),
		Description:          configure.ValueStringPointer(plan.Description),
		Endpoint:             plan.Endpoint.ValueString(),
		Bucket:               configure.ValueStringPointer(plan.Bucket),
		Region:               configure.ValueStringPointer(plan.Region),
		Key:                  plan.Key.ValueString(),
		Secret:               configure.ValueStringPointer(plan.Secret),
		UsePathStyleEndpoint: optionalBool(plan.UsePathStyleEndpoint),
		SkipTLSVerification:  optionalBool(plan.SkipTLSVerification),
	}
	created, err := r.client.S3Storage.Create(ctx, &body)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create S3 storage, got error: %s", err))
		return
	}
	if created.UUID == nil || *created.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify did not return the UUID of the new S3 storage.")
		return
	}
	tflog.Trace(ctx, "Created an S3 storage", map[string]interface{}{"uuid": *created.UUID})

	s, err := r.client.S3Storage.Get(ctx, *created.UUID)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read S3 storage after creation, got error: %s", err))
		return
	}
	plan.Id = types.StringValue(*created.UUID)
	mapS3StorageModel(&plan, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *S3StorageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state S3StorageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	s, err := r.client.S3Storage.Get(ctx, state.Id.ValueString())
	if err != nil {
		if sdkclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read S3 storage, got error: %s", err))
		return
	}
	mapS3StorageModel(&state, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *S3StorageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state S3StorageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uuid := state.Id.ValueString()

	body := s3storage.UpdateRequest{
		Name:                 configure.DiffString(plan.Name, state.Name),
		Description:          configure.DiffString(plan.Description, state.Description),
		Endpoint:             configure.DiffString(plan.Endpoint, state.Endpoint),
		Bucket:               configure.DiffString(plan.Bucket, state.Bucket),
		Region:               configure.DiffString(plan.Region, state.Region),
		Key:                  configure.DiffString(plan.Key, state.Key),
		Secret:               configure.DiffString(plan.Secret, state.Secret),
		UsePathStyleEndpoint: configure.DiffBool(plan.UsePathStyleEndpoint, state.UsePathStyleEndpoint),
		SkipTLSVerification:  configure.DiffBool(plan.SkipTLSVerification, state.SkipTLSVerification),
	}
	if body != (s3storage.UpdateRequest{}) {
		if _, err := r.client.S3Storage.Update(ctx, uuid, &body); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update S3 storage, got error: %s", err))
			return
		}
	}

	s, err := r.client.S3Storage.Get(ctx, uuid)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read S3 storage after update, got error: %s", err))
		return
	}
	plan.Id = state.Id
	mapS3StorageModel(&plan, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *S3StorageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state S3StorageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.S3Storage.Delete(ctx, state.Id.ValueString()); err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete S3 storage, got error: %s", err))
	}
}

func (r *S3StorageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
