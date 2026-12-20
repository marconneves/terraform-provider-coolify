package database_mysql

import (
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// ReadMySQL reads a MySQL database resource.
func (r *MySQLResource) ReadMySQL(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseMySQLModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	db, err := r.client.Database.Get(ctx, data.Id.ValueString())
	if sdkclient.IsNotFound(err) {
		// Deleted outside Terraform: drop it from the state so it is recreated.
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read MySQL database, got error: %s", err))
		return
	}

	mapMySQLResourceModel(&data, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
