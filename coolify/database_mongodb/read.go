package database_mongodb

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	sdkclient "github.com/marconneves/coolify-sdk-go/client"
)

// ReadMongoDB reads a MongoDB database resource.
func (r *MongoDBResource) ReadMongoDB(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DatabaseMongoDBModel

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
		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read MongoDB database, got error: %s", err))
		return
	}

	mapMongoDBResourceModel(&data, db)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
