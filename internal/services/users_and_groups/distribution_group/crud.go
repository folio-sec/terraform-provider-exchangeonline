package distribution_group

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type crud struct {
	client *users_and_groups.DistributionGroupManager
}

func newCrud(client *users_and_groups.DistributionGroupManager) *crud {
	return &crud{client: client}
}

func (c *crud) create(ctx context.Context, params users_and_groups.DistributionGroupRequestCreateParameters) (*users_and_groups.DistributionGroupResponse, error) {
	resp, err := c.client.Create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating distribution group: %w", err)
	}
	return resp, nil
}

func (c *crud) read(ctx context.Context, identity string) (*users_and_groups.DistributionGroupResponse, error) {
	resp, err := c.client.Read(ctx, users_and_groups.DistributionGroupRequestReadParameters{
		Identity: identity,
	})
	if err != nil {
		return nil, fmt.Errorf("reading distribution group: %w", err)
	}
	return resp, nil
}

func (c *crud) update(ctx context.Context, params users_and_groups.DistributionGroupRequestUpdateParameters) error {
	if err := c.client.Update(ctx, params); err != nil {
		return fmt.Errorf("updating distribution group: %w", err)
	}
	return nil
}

func (c *crud) delete(ctx context.Context, identity string) error {
	if err := c.client.Delete(ctx, users_and_groups.DistributionGroupRequestDeleteParameters{
		Identity: identity,
	}); err != nil {
		return fmt.Errorf("deleting distribution group: %w", err)
	}
	return nil
}

func (r *tfResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan distributionGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := constructCreateParams(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.crud.create(ctx, params)
	if err != nil {
		resp.Diagnostics.AddError("Error creating distribution group", err.Error())
		return
	}

	tflog.Info(ctx, "created distribution group", map[string]interface{}{
		"guid": created.Guid,
		"name": created.Name,
	})

	output, diags := stateFromResponse(ctx, created)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, output)...)
}

func (r *tfResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state distributionGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := r.crud.read(ctx, state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading distribution group", err.Error())
		return
	}

	output, diags := stateFromResponse(ctx, result)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, output)...)
}

func (r *tfResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan distributionGroupResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	params, diags := constructUpdateParams(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.crud.update(ctx, params); err != nil {
		resp.Diagnostics.AddError(
			"Error updating distribution group",
			fmt.Sprintf("Could not update distribution group %s: %s", plan.ID.ValueString(), err),
		)
		return
	}

	result, err := r.crud.read(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading distribution group after update", err.Error())
		return
	}

	output, d := stateFromResponse(ctx, result)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, output)...)
}

func (r *tfResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state distributionGroupResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.crud.delete(ctx, state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError(
			"Error deleting distribution group",
			fmt.Sprintf("Could not delete distribution group %s: %s", state.ID.ValueString(), err),
		)
		return
	}

	tflog.Info(ctx, "deleted distribution group", map[string]interface{}{
		"id": state.ID.ValueString(),
	})
}
