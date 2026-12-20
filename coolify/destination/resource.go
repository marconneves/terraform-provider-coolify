package destination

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
	sdkdestination "github.com/marconneves/coolify-sdk-go/destination"
	"github.com/marconneves/coolify-sdk-go/models"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &DestinationResource{}
var _ resource.ResourceWithImportState = &DestinationResource{}

func NewDestinationResource() resource.Resource {
	return &DestinationResource{}
}

type DestinationResource struct {
	client *coolify_sdk.Sdk
}

// DestinationModel is the state of the coolify_destination resource.
type DestinationModel struct {
	Id         types.String `tfsdk:"id"`
	ServerUUID types.String `tfsdk:"server_uuid"`
	Name       types.String `tfsdk:"name"`
	Network    types.String `tfsdk:"network"`
	Type       types.String `tfsdk:"type"`
}

func (r *DestinationResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_destination"
}

func (r *DestinationResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a Coolify destination: a Docker network on a server where resources are deployed. Coolify creates the network on the server, so it must not exist yet (and must not be `bridge`, `host` or `none`). Coolify only deletes unused destinations.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Destination UUID",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"server_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the server of the destination. Changing it creates a new destination.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"network": schema.StringAttribute{
				MarkdownDescription: "Name of the Docker network to create. The API cannot change it: changing it creates a new destination.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Destination name. Coolify generates one when it is not set.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Destination type: `standalone` (Docker) or `swarm`. Coolify picks it from the server when it is not set. Changing it creates a new destination.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIfConfigured(),
				},
			},
		},
	}
}

func (r *DestinationResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	resp.Diagnostics.Append(configure.ConfigureClient(ctx, req, &r.client)...)
}

func mapDestinationModel(data *DestinationModel, d *models.Destination) {
	if d.UUID != nil {
		data.Id = types.StringValue(*d.UUID)
	}
	data.ServerUUID = configure.ValueStringValue(d.ServerUUID, data.ServerUUID)
	data.Name = configure.ValueStringValue(d.Name, data.Name)
	data.Network = configure.ValueStringValue(d.Network, data.Network)
	data.Type = configure.ValueStringValue(d.Type, data.Type)
}

func (r *DestinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan DestinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.Destination.Create(ctx, plan.ServerUUID.ValueString(), &sdkdestination.CreateRequest{
		Name:    configure.ValueStringPointer(plan.Name),
		Network: plan.Network.ValueString(),
		Type:    configure.ValueStringPointer(plan.Type),
	})
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create destination, got error: %s", err))
		return
	}
	if created.UUID == nil || *created.UUID == "" {
		resp.Diagnostics.AddError("Client Error", "Coolify did not return the UUID of the new destination.")
		return
	}
	tflog.Trace(ctx, "Created a destination", map[string]interface{}{"uuid": *created.UUID})

	mapDestinationModel(&plan, created)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DestinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state DestinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	d, err := r.client.Destination.Get(ctx, state.Id.ValueString())
	if err != nil {
		if sdkclient.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read destination, got error: %s", err))
		return
	}
	mapDestinationModel(&state, d)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *DestinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DestinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	uuid := state.Id.ValueString()

	var d *models.Destination
	var err error
	if name := configure.DiffString(plan.Name, state.Name); name != nil {
		d, err = r.client.Destination.Update(ctx, uuid, &sdkdestination.UpdateRequest{Name: name})
	} else {
		d, err = r.client.Destination.Get(ctx, uuid)
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update destination, got error: %s", err))
		return
	}
	plan.Id = state.Id
	mapDestinationModel(&plan, d)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DestinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state DestinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if _, err := r.client.Destination.Delete(ctx, state.Id.ValueString()); err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete destination (it must be unused), got error: %s", err))
	}
}

func (r *DestinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
