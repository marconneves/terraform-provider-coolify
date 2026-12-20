package application_storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/marconneves/coolify-sdk-go/application"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	configure "github.com/marconneves/terraform-provider-coolify/shared"
)

// find returns the storage with the given uuid. found is false when the
// application or the storage no longer exists.
func (r *ApplicationStorageResource) find(ctx context.Context, applicationUUID string, match func(storage) bool) (storage, bool, error) {
	res, err := r.client.Application.ListStorages(ctx, applicationUUID)
	if sdkclient.IsNotFound(err) {
		return storage{}, false, nil
	}
	if err != nil {
		return storage{}, false, err
	}
	all, err := storages(res)
	if err != nil {
		return storage{}, false, fmt.Errorf("unable to decode storages: %w", err)
	}
	for _, s := range all {
		if match(s) {
			return s, true, nil
		}
	}
	return storage{}, false, nil
}

func (r *ApplicationStorageResource) CreateStorage(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ApplicationStorageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	applicationUUID := data.ApplicationUUID.ValueString()

	request := &application.CreateStorageRequest{
		Type:      data.Type.ValueString(),
		MountPath: data.MountPath.ValueString(),
		Name:      configure.ValueStringPointer(data.Name),
		Content:   configure.ValueStringPointer(data.Content),
		FsPath:    configure.ValueStringPointer(data.FsPath),
	}
	if !data.IsDirectory.IsNull() && !data.IsDirectory.IsUnknown() {
		request.IsDirectory = data.IsDirectory.ValueBoolPointer()
	}

	raw, err := r.client.Application.CreateStorage(ctx, applicationUUID, request)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to create storage on application %s, got error: %s", applicationUUID, err))
		return
	}

	// Coolify answers with the new storage; fall back to the mount path when
	// the answer carries no uuid.
	var created struct {
		UUID string `json:"uuid"`
	}
	_ = json.Unmarshal(raw, &created)
	match := func(s storage) bool { return s.UUID == created.UUID }
	if created.UUID == "" {
		match = func(s storage) bool { return s.kind == request.Type && s.MountPath == request.MountPath }
	}

	s, found, err := r.find(ctx, applicationUUID, match)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read storage after creation, got error: %s", err))
		return
	}
	if !found {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("The storage mounted at %s was created but cannot be found on application %s.", request.MountPath, applicationUUID))
		return
	}
	mapStorageToModel(&data, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationStorageResource) ReadStorage(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ApplicationStorageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	s, found, err := r.find(ctx, data.ApplicationUUID.ValueString(), func(s storage) bool { return s.UUID == data.Id.ValueString() })
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read storage, got error: %s", err))
		return
	}
	if !found {
		// Deleted outside Terraform (or with its application).
		resp.State.RemoveResource(ctx)
		return
	}
	mapStorageToModel(&data, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationStorageResource) UpdateStorage(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ApplicationStorageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	applicationUUID := state.ApplicationUUID.ValueString()
	uuid := state.Id.ValueString()

	request := &application.UpdateStorageRequest{
		UUID:      &uuid,
		Type:      state.Type.ValueString(),
		MountPath: configure.DiffString(plan.MountPath, state.MountPath),
	}
	if state.Type.ValueString() == TypePersistent {
		request.Name = configure.DiffString(plan.Name, state.Name)
	} else {
		request.Content = configure.DiffString(plan.Content, state.Content)
	}

	if request.Name != nil || request.MountPath != nil || request.Content != nil {
		if _, err := r.client.Application.UpdateStorage(ctx, applicationUUID, request); err != nil {
			resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to update storage %s, got error: %s", uuid, err))
			return
		}
	}

	s, found, err := r.find(ctx, applicationUUID, func(s storage) bool { return s.UUID == uuid })
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read storage after update, got error: %s", err))
		return
	}
	if !found {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Storage %s was not found after the update.", uuid))
		return
	}
	mapStorageToModel(&plan, s)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ApplicationStorageResource) DeleteStorage(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ApplicationStorageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.Application.DeleteStorage(ctx, data.ApplicationUUID.ValueString(), data.Id.ValueString())
	if err != nil && !sdkclient.IsNotFound(err) {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete storage, got error: %s", err))
	}
}
