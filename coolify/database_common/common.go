// Package database_common holds the helpers shared by the database resources.
package database_common

import (
	"context"
	"errors"
	"fmt"
	"github.com/marconneves/coolify-sdk-go/models"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	coolify_sdk "github.com/marconneves/coolify-sdk-go"
)

// CreateDatabase runs one of the SDK create methods and returns the UUID of
// the new database.
func CreateDatabase(kind string, create func() (*models.CreatedDatabase, error)) (string, error) {
	res, err := create()
	if err != nil {
		return "", fmt.Errorf("failed to create %s database: %w", kind, err)
	}
	if res == nil || res.UUID == nil || *res.UUID == "" {
		return "", errors.New("the API did not return the UUID of the new database")
	}
	return *res.UUID, nil
}

// placement is the part of GET /api/v1/databases/{uuid} that says where the
// database lives. The SDK Environment model does not carry the project, so it
// is decoded here.
type placement struct {
	Destination struct {
		ServerUUID *string `json:"server_uuid"`
		Server     struct {
			UUID string `json:"uuid"`
		} `json:"server"`
	} `json:"destination"`
	Environment *struct {
		Name    string `json:"name"`
		Project *struct {
			UUID string `json:"uuid"`
		} `json:"project"`
	} `json:"environment"`
}

// ImportDatabaseState imports a database by its UUID, filling id,
// server_uuid, project_uuid and environment_name so that the imported state
// matches a configuration without forcing a replacement.
func ImportDatabaseState(ctx context.Context, sdk *coolify_sdk.Sdk, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	if resp.Diagnostics.HasError() || sdk == nil {
		return
	}

	var p placement
	if err := sdk.Client.Do(ctx, "GET", "databases/"+url.PathEscape(req.ID), nil, nil, &p); err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read database %s, got error: %s", req.ID, err))
		return
	}

	serverUUID := p.Destination.Server.UUID
	if serverUUID == "" && p.Destination.ServerUUID != nil {
		serverUUID = *p.Destination.ServerUUID
	}
	if serverUUID != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("server_uuid"), serverUUID)...)
	}
	if p.Environment != nil {
		if p.Environment.Name != "" {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("environment_name"), p.Environment.Name)...)
		}
		if p.Environment.Project != nil && p.Environment.Project.UUID != "" {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("project_uuid"), p.Environment.Project.UUID)...)
		}
	}
}

// BoolPointer is nil for a null or unknown value, so that only the fields set
// in the configuration are sent. types.Bool.ValueBoolPointer returns a
// pointer to false for an unknown value.
func BoolPointer(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	b := v.ValueBool()
	return &b
}
