package database_backup

import (
	"context"
	"net/url"

	coolify_sdk "github.com/marconneves/coolify-sdk-go"
)

// findBackup lists the scheduled backups of a database and returns the one
// with backupUUID, or nil when it is not there.
//
// The SDK ListBackups types the response as a string, so the list is read
// with the SDK HTTP client.
func findBackup(ctx context.Context, sdk *coolify_sdk.Sdk, databaseUUID, backupUUID string) (*scheduledBackup, error) {
	var list []scheduledBackup
	if err := sdk.Client.Do(ctx, "GET", "databases/"+url.PathEscape(databaseUUID)+"/backups", nil, nil, &list); err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].UUID == backupUUID {
			return &list[i], nil
		}
	}
	return nil, nil
}
