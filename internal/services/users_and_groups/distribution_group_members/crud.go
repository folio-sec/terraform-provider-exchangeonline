package distribution_group_members

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

type crud struct {
	client *users_and_groups.DistributionGroupMemberManager
}

func newCrud(client *users_and_groups.DistributionGroupMemberManager) *crud {
	return &crud{client: client}
}

func (c *crud) list(ctx context.Context, identity string) ([]users_and_groups.DistributionGroupMemberResponse, error) {
	members, err := c.client.List(ctx, users_and_groups.DistributionGroupMemberRequestReadParameters{
		Identity: identity,
	})
	if err != nil {
		return nil, fmt.Errorf("listing distribution group members: %w", err)
	}
	return members, nil
}

func (c *crud) update(ctx context.Context, params users_and_groups.DistributionGroupMemberRequestUpdateParameters) error {
	if err := c.client.Update(ctx, params); err != nil {
		return fmt.Errorf("updating distribution group members: %w", err)
	}
	return nil
}

func (r *tfResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan distributionGroupMembersResourceModel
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
		resp.Diagnostics.AddError("Error setting distribution group members", err.Error())
		return
	}

	identity := plan.DistributionGroupID.ValueString()

	tflog.Info(ctx, "set distribution group members", map[string]interface{}{
		"distribution_group_id": identity,
	})

	members, err := r.crud.list(ctx, identity)
	if err != nil {
		resp.Diagnostics.AddError("Error reading distribution group members", err.Error())
		return
	}

	output, diags := stateFromResponse(ctx, identity, members)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, output)...)
}

func (r *tfResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state distributionGroupMembersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity := state.ID.ValueString()

	members, err := r.crud.list(ctx, identity)
	if err != nil {
		resp.Diagnostics.AddError("Error reading distribution group members", err.Error())
		return
	}

	output, diags := stateFromResponse(ctx, identity, members)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, output)...)
}

func (r *tfResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan distributionGroupMembersResourceModel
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
			"Error updating distribution group members",
			fmt.Sprintf("Could not update distribution group members for %s: %s", plan.DistributionGroupID.ValueString(), err),
		)
		return
	}

	identity := plan.DistributionGroupID.ValueString()

	members, err := r.crud.list(ctx, identity)
	if err != nil {
		resp.Diagnostics.AddError("Error reading distribution group members after update", err.Error())
		return
	}

	output, d := stateFromResponse(ctx, identity, members)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, output)...)
}

func (r *tfResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state distributionGroupMembersResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	identity := state.ID.ValueString()

	if err := r.crud.update(ctx, users_and_groups.DistributionGroupMemberRequestUpdateParameters{
		Identity: identity,
		Members:  []string{},
	}); err != nil {
		resp.Diagnostics.AddError(
			"Error removing distribution group members",
			fmt.Sprintf("Could not remove all members from distribution group %s: %s", identity, err),
		)
		return
	}

	tflog.Info(ctx, "removed all distribution group members", map[string]interface{}{
		"id": identity,
	})
}
