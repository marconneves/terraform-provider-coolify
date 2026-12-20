package application_storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
	common "github.com/marconneves/terraform-provider-coolify/coolify/application_common"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

var _ resource.Resource = &ApplicationStorageResource{}
var _ resource.ResourceWithImportState = &ApplicationStorageResource{}
var _ resource.ResourceWithValidateConfig = &ApplicationStorageResource{}

func NewApplicationStorageResource() resource.Resource {
	return &ApplicationStorageResource{}
}

type ApplicationStorageResource struct {
	client *coolify_sdk.Sdk
}

func (r *ApplicationStorageResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_storage"
}

func (r *ApplicationStorageResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manage a persistent volume or a file mount of a Coolify application. Coolify applies storage changes on the next deployment of the application.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Storage UUID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"application_uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the application the storage belongs to. Changing it forces a new storage.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "`persistent` for a Docker volume or `file` for a file or directory mounted from the host. Changing it forces a new storage.",
				Required:            true,
				Validators:          []validator.String{common.OneOf(TypePersistent, TypeFile)},
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Volume name. Required for `persistent`, not allowed for `file`.",
				Optional:            true,
				Computed:            true,
			},
			"mount_path": schema.StringAttribute{
				MarkdownDescription: "Path inside the container (e.g. `/app/data`).",
				Required:            true,
			},
			"host_path": schema.StringAttribute{
				MarkdownDescription: "Host path of a `persistent` storage, as reported by Coolify (null for a named volume).",
				Computed:            true,
			},
			"content": schema.StringAttribute{
				MarkdownDescription: "File content of a `file` storage. Not allowed for `persistent` storages and directory mounts. Setting or changing it needs a token with the deploy permission.",
				Optional:            true,
				Computed:            true,
			},
			"is_directory": schema.BoolAttribute{
				MarkdownDescription: "For `file`: mount a host directory instead of a file (`fs_path` is then required). Changing it forces a new storage.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown(), boolplanmodifier.RequiresReplace()},
			},
			"fs_path": schema.StringAttribute{
				MarkdownDescription: "For `file`: path on the host. Required for directory mounts; for file mounts it defaults to a path inside the application directory. A relative path is placed inside the application directory; an absolute path outside it needs a token with the deploy permission. Changing it forces a new storage.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplaceIf(
						func(ctx context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
							resp.RequiresReplace = !req.StateValue.IsNull() && !samePath(req.PlanValue.ValueString(), req.StateValue.ValueString())
						},
						"Changing the host path forces a new storage.",
						"Changing the host path forces a new storage.",
					),
				},
			},
		},
	}
}

func (r *ApplicationStorageResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data ApplicationStorageModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() || data.Type.IsUnknown() || data.Type.IsNull() {
		return
	}
	invalid := func(attribute, message string) {
		resp.Diagnostics.AddAttributeError(path.Root(attribute), "Invalid Attribute Combination", message)
	}
	switch data.Type.ValueString() {
	case TypePersistent:
		if data.Name.IsNull() {
			invalid("name", "`name` is required when `type` is \"persistent\".")
		}
		for attribute, set := range map[string]bool{"content": !data.Content.IsNull(), "is_directory": !data.IsDirectory.IsNull(), "fs_path": !data.FsPath.IsNull()} {
			if set {
				invalid(attribute, fmt.Sprintf("`%s` is only allowed when `type` is \"file\".", attribute))
			}
		}
	case TypeFile:
		if !data.Name.IsNull() {
			invalid("name", "`name` is only allowed when `type` is \"persistent\".")
		}
		if data.IsDirectory.ValueBool() && data.FsPath.IsNull() {
			invalid("fs_path", "`fs_path` is required for a directory mount.")
		}
		if data.IsDirectory.ValueBool() && !data.Content.IsNull() {
			invalid("content", "`content` is not allowed for a directory mount.")
		}
	}
}

func (r *ApplicationStorageResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	configure.ConfigureClient(ctx, req, &r.client)
}

func (r *ApplicationStorageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.CreateStorage(ctx, req, resp)
}

func (r *ApplicationStorageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	r.ReadStorage(ctx, req, resp)
}

func (r *ApplicationStorageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.UpdateStorage(ctx, req, resp)
}

func (r *ApplicationStorageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	r.DeleteStorage(ctx, req, resp)
}

// ImportState accepts "<application_uuid>/<storage_uuid>".
func (r *ApplicationStorageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", fmt.Sprintf("Expected \"<application_uuid>/<storage_uuid>\", got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("application_uuid"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}
