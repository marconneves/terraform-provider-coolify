package private_key

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &PrivateKeyResource{}
var _ resource.ResourceWithImportState = &PrivateKeyResource{}

func NewPrivateKeyResource() resource.Resource {
	return &PrivateKeyResource{}
}

type PrivateKeyResource struct {
	client *coolify_sdk.Sdk
}

// PrivateKeyResourceModel is the state of the coolify_private_key resource.
type PrivateKeyResourceModel struct {
	Id          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	PrivateKey  types.String `tfsdk:"private_key"`
	PublicKey   types.String `tfsdk:"public_key"`
	Fingerprint types.String `tfsdk:"fingerprint"`
}

func (r *PrivateKeyResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_private_key"
}

func (r *PrivateKeyResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage Coolify private keys (SSH keys used to reach servers and Git repositories).",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Private key UUID",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Private key name",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Private key description",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"private_key": schema.StringAttribute{
				MarkdownDescription: "The private key in PEM/OpenSSH format. The provider keeps the configured value in the state and does not detect changes made outside Terraform.",
				Required:            true,
				Sensitive:           true,
			},
			"public_key": schema.StringAttribute{
				MarkdownDescription: "The public key derived from the private key (null when the API does not return it).",
				Computed:            true,
			},
			"fingerprint": schema.StringAttribute{
				MarkdownDescription: "The fingerprint of the key (null when the API does not return it).",
				Computed:            true,
			},
		},
	}
}

func (r *PrivateKeyResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func mapPrivateKeyResourceModel(data *PrivateKeyResourceModel, key *coolify_sdk.PrivateKey) {
	data.Id = types.StringValue(key.UUID)
	data.Name = types.StringValue(key.Name)
	data.Description = types.StringValue(key.Description)
	// private_key is write-only: keep the configured value, fill it only on import.
	if data.PrivateKey.IsNull() || data.PrivateKey.IsUnknown() {
		if key.PrivateKey != "" {
			data.PrivateKey = types.StringValue(key.PrivateKey)
		} else {
			data.PrivateKey = types.StringNull()
		}
	}
	data.PublicKey = types.StringPointerValue(key.PublicKey)
	data.Fingerprint = types.StringPointerValue(key.Fingerprint)
}

func (r *PrivateKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan PrivateKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto := coolify_sdk.CreatePrivateKeyDTO{
		Name:        plan.Name.ValueString(),
		Description: configure.ValueStringPointer(plan.Description),
		PrivateKey:  plan.PrivateKey.ValueString(),
	}
	uuid, err := r.client.PrivateKey.CreateWithContext(ctx, &dto)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create private key, got error: %s", err))
		return
	}
	tflog.Trace(ctx, "Created a private key", map[string]interface{}{"uuid": *uuid})

	key, err := r.client.PrivateKey.GetWithContext(ctx, *uuid)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read private key after creation, got error: %s", err))
		return
	}
	mapPrivateKeyResourceModel(&plan, key)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *PrivateKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state PrivateKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	key, err := r.client.PrivateKey.GetWithContext(ctx, state.Id.ValueString())
	if err != nil {
		if sdkclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read private key, got error: %s", err))
		return
	}
	mapPrivateKeyResourceModel(&state, key)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *PrivateKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state PrivateKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dto := coolify_sdk.UpdatePrivateKeyDTO{
		Name:        configure.DiffString(plan.Name, state.Name),
		Description: configure.DiffString(plan.Description, state.Description),
		PrivateKey:  configure.DiffString(plan.PrivateKey, state.PrivateKey),
	}
	if err := r.client.PrivateKey.UpdateWithContext(ctx, state.Id.ValueString(), &dto); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update private key, got error: %s", err))
		return
	}

	key, err := r.client.PrivateKey.GetWithContext(ctx, state.Id.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read private key after update, got error: %s", err))
		return
	}
	mapPrivateKeyResourceModel(&plan, key)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *PrivateKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state PrivateKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.PrivateKey.DeleteWithContext(ctx, state.Id.ValueString()); err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete private key, got error: %s", err))
	}
}

func (r *PrivateKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
