package unified_group

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/graph"
)

const hiddenMembership = "HiddenMembership"

type groupResourceModel struct {
	ID           types.String   `tfsdk:"id"`
	GroupID      types.String   `tfsdk:"group_id"`
	DisplayName  types.String   `tfsdk:"display_name"`
	MailNickname types.String   `tfsdk:"mail_nickname"`
	Description  types.String   `tfsdk:"description"`
	Visibility   types.String   `tfsdk:"visibility"`
	Owners       types.Set      `tfsdk:"owners"`
	Members      types.Set      `tfsdk:"members"`
	Mail         types.String   `tfsdk:"mail"`
	Timeouts     timeouts.Value `tfsdk:"timeouts"`
}

func (m *groupResourceModel) references(ctx context.Context, diags *diag.Diagnostics) references {
	elements := func(set types.Set) []string {
		if set.IsNull() || set.IsUnknown() {
			return nil
		}
		ids := []string{} // an empty set is managed, nil is not
		diags.Append(set.ElementsAs(ctx, &ids, false)...)
		return ids
	}
	return references{elements(m.Owners), elements(m.Members)}
}

// refresh overwrites everything with the remote values. Owners and members stay
// null if they are not managed.
func (m *groupResourceModel) refresh(ctx context.Context, s snapshot, diags *diag.Diagnostics) {
	m.DisplayName = types.StringValue(s.group.DisplayName)
	m.MailNickname = types.StringValue(s.group.MailNickname)
	m.Description = types.StringValue(s.group.Description)
	m.Visibility = types.StringValue(s.group.Visibility)
	m.fill(s.group)
	set := func(target *types.Set, ids []string) {
		if target.IsNull() {
			return
		}
		value, d := types.SetValueFrom(ctx, types.StringType, ids)
		diags.Append(d...)
		*target = value
	}
	set(&m.Owners, s.owners)
	set(&m.Members, s.members)
}

// fill sets the values that are not known from the plan. Terraform rejects a
// result that differs from a planned value.
func (m *groupResourceModel) fill(g *graph.Group) {
	m.ID = types.StringValue(g.ID)
	m.GroupID = m.ID
	if m.Description.IsUnknown() {
		m.Description = types.StringValue(g.Description)
	}
	if m.Visibility.IsUnknown() {
		m.Visibility = types.StringValue(g.Visibility)
	}
	m.Mail = types.StringValue(g.Mail)
}

// groupParameters returns the properties of plan that differ from state. On
// creation, state is the zero value, so that every configured value is included.
func groupParameters(plan, state groupResourceModel) graph.GroupUpdateParameters {
	str := func(plan, state types.String) *string {
		if plan.IsNull() || plan.IsUnknown() || plan.Equal(state) {
			return nil
		}
		return plan.ValueStringPointer()
	}
	return graph.GroupUpdateParameters{
		DisplayName:  str(plan.DisplayName, state.DisplayName),
		MailNickname: str(plan.MailNickname, state.MailNickname),
		Description:  str(plan.Description, state.Description),
		Visibility:   str(plan.Visibility, state.Visibility),
	}
}
