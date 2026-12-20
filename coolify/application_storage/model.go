package application_storage

import (
	"encoding/json"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/marconneves/coolify-sdk-go/application"
)

// Storage types accepted by the type attribute.
const (
	TypePersistent = "persistent"
	TypeFile       = "file"
)

// ApplicationStorageModel describes the Terraform state of a persistent volume
// or file mount of an application.
type ApplicationStorageModel struct {
	Id              types.String `tfsdk:"id"`
	ApplicationUUID types.String `tfsdk:"application_uuid"`
	Type            types.String `tfsdk:"type"`
	Name            types.String `tfsdk:"name"`
	MountPath       types.String `tfsdk:"mount_path"`
	HostPath        types.String `tfsdk:"host_path"`
	Content         types.String `tfsdk:"content"`
	IsDirectory     types.Bool   `tfsdk:"is_directory"`
	FsPath          types.String `tfsdk:"fs_path"`
}

// storage is a persistent storage (LocalPersistentVolume) or a file storage
// (LocalFileVolume) as listed by GET /applications/{uuid}/storages.
type storage struct {
	UUID        string  `json:"uuid"`
	Name        *string `json:"name"`
	MountPath   string  `json:"mount_path"`
	HostPath    *string `json:"host_path"`
	FsPath      *string `json:"fs_path"`
	Content     *string `json:"content"`
	IsDirectory *bool   `json:"is_directory"`

	kind string
}

// storages flattens the list response, tagging each entry with its type.
func storages(res *application.ListStoragesResponse) ([]storage, error) {
	out := []storage{}
	for kind, list := range map[string][]json.RawMessage{TypePersistent: res.PersistentStorages, TypeFile: res.FileStorages} {
		for _, raw := range list {
			var s storage
			if err := json.Unmarshal(raw, &s); err != nil {
				return nil, err
			}
			s.kind = kind
			out = append(out, s)
		}
	}
	return out, nil
}

// mapStorageToModel copies the storage returned by the API, keeping the
// configured form of values Coolify rewrites (volume name prefix, absolute
// host path, surrounding whitespace of the content).
func mapStorageToModel(data *ApplicationStorageModel, s storage) {
	data.Id = types.StringValue(s.UUID)
	data.Type = types.StringValue(s.kind)
	data.MountPath = types.StringValue(s.MountPath)

	if s.kind == TypePersistent {
		name := ""
		if s.Name != nil {
			name = *s.Name
		}
		configured := data.Name.ValueString()
		if data.Name.IsNull() || data.Name.IsUnknown() || (name != configured && name != data.ApplicationUUID.ValueString()+"-"+configured) {
			data.Name = types.StringValue(name)
		}
		data.HostPath = stringOrNull(s.HostPath)
		data.Content = types.StringNull()
		data.IsDirectory = types.BoolValue(false)
		data.FsPath = types.StringNull()
		return
	}

	data.Name = types.StringNull()
	data.HostPath = types.StringNull()
	if s.Content == nil || *s.Content == "" {
		if data.Content.IsNull() || data.Content.IsUnknown() || data.Content.ValueString() != "" {
			data.Content = stringOrNull(s.Content)
		}
	} else if data.Content.IsNull() || data.Content.IsUnknown() || strings.TrimSpace(data.Content.ValueString()) != strings.TrimSpace(*s.Content) {
		data.Content = types.StringValue(*s.Content)
	}
	data.IsDirectory = types.BoolValue(s.IsDirectory != nil && *s.IsDirectory)
	if s.FsPath != nil && (data.FsPath.IsNull() || data.FsPath.IsUnknown() || !samePath(data.FsPath.ValueString(), *s.FsPath)) {
		data.FsPath = types.StringValue(*s.FsPath)
	}
}

// samePath reports whether the configured host path designates the path
// stored by Coolify, which turns relative paths into absolute paths inside
// the resource directory.
func samePath(configured, stored string) bool {
	configured = strings.TrimSuffix(strings.TrimPrefix(configured, "./"), "/")
	stored = strings.TrimSuffix(stored, "/")
	if configured == stored {
		return true
	}
	return !strings.HasPrefix(configured, "/") && strings.HasSuffix(stored, "/"+configured)
}

func stringOrNull(s *string) types.String {
	if s == nil {
		return types.StringNull()
	}
	return types.StringValue(*s)
}
