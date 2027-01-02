package unified_group

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/providerdata"
	"github.com/folio-sec/terraform-provider-exchangeonline/internal/validate"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/users_and_groups"
)

var (
	_ datasource.DataSourceWithConfigure        = (*groupDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*groupDataSource)(nil)
)

type groupDataSource struct {
	updater updater
}

type dataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	GroupID        types.String `tfsdk:"group_id"`
	DisplayName    types.String `tfsdk:"display_name"`
	Notes          types.String `tfsdk:"notes"`
	AccessType     types.String `tfsdk:"access_type"`
	EmailAddresses types.Set    `tfsdk:"email_addresses"`
	Settings
}

func NewDataSource() datasource.DataSource {
	return &groupDataSource{updater: updater{timing: defaultTiming}}
}

func (d *groupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unified_group"
}

func (d *groupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.StringAttribute{
			MarkdownDescription: "The same value as `group_id`.",
			Computed:            true,
		},
		"display_name": schema.StringAttribute{
			MarkdownDescription: "The display name.",
			Computed:            true,
		},
		"notes": schema.StringAttribute{
			MarkdownDescription: "The description of the group.",
			Computed:            true,
		},
		"access_type": schema.StringAttribute{
			MarkdownDescription: "The privacy type, `Public` or `Private`.",
			Computed:            true,
		},
		"email_addresses": schema.SetAttribute{
			MarkdownDescription: "All proxy addresses with their prefix. The prefix of the primary address is `SMTP:`.",
			ElementType:         types.StringType,
			Computed:            true,
		},
	}
	addSettingsDataSourceAttributes(attributes)

	attributes["group_id"] = schema.StringAttribute{
		MarkdownDescription: "The Entra object ID of the group.",
		Optional:            true,
		Computed:            true,
		Validators:          []validator.String{validate.UUID()},
	}
	attributes["alias"] = schema.StringAttribute{
		MarkdownDescription: "The Exchange alias of the group.",
		Optional:            true,
		Computed:            true,
	}
	attributes["primary_smtp_address"] = schema.StringAttribute{
		MarkdownDescription: "The primary email address of the group.",
		Optional:            true,
		Computed:            true,
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Gets a Microsoft 365 group from Exchange Online. Exactly one of `group_id`, `alias` and `primary_smtp_address` must be set.",
		Attributes:          attributes,
	}
}

func (d *groupDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("group_id"), path.MatchRoot("alias"), path.MatchRoot("primary_smtp_address")),
	}
}

func (d *groupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if data := providerdata.From(req.ProviderData, &resp.Diagnostics); data != nil {
		d.updater.groups = data.Exchange.UnifiedGroup
	}
}

func (d *groupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data dataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, defaultReadTimeout)
	defer cancel()

	identity, actual := data.lookup()
	var group *users_and_groups.UnifiedGroupResponse
	var err error
	if data.GroupID.IsNull() {
		group, err = d.updater.groups.Get(ctx, identity)
	} else {
		// The ID can belong to a group that was created in Entra a moment ago.
		group, err = d.updater.waitForGroup(ctx, identity, d.updater.timing.dataSourceWait)
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group", err.Error())
		return
	}

	// Exchange also matches other properties, for example an alias with a display name.
	if !strings.EqualFold(actual(group), identity) {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group",
			"No group has the requested value. Exchange Online matched "+identity+" with another property of the group "+group.ExternalDirectoryObjectId+".")
		return
	}

	alias := data.Alias
	data.refresh(group)
	if !alias.IsNull() {
		data.Alias = alias // Terraform rejects a result that differs from the configuration, even in case
	}

	data.GroupID = types.StringValue(group.ExternalDirectoryObjectId)
	data.ID = data.GroupID
	data.DisplayName = types.StringValue(group.DisplayName)
	data.Notes = types.StringValue(group.Notes)
	data.AccessType = types.StringValue(group.AccessType)
	addresses, diags := types.SetValueFrom(ctx, types.StringType, group.EmailAddresses)
	resp.Diagnostics.Append(diags...)
	data.EmailAddresses = addresses

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// lookup returns the configured identity, and a function that returns the property it has to match.
func (m dataSourceModel) lookup() (string, func(*users_and_groups.UnifiedGroupResponse) string) {
	switch {
	case !m.Alias.IsNull():
		return m.Alias.ValueString(), func(g *users_and_groups.UnifiedGroupResponse) string { return g.Alias }
	case !m.PrimarySmtpAddress.IsNull():
		return m.PrimarySmtpAddress.ValueString(), func(g *users_and_groups.UnifiedGroupResponse) string { return g.PrimarySmtpAddress }
	default:
		return m.GroupID.ValueString(), func(g *users_and_groups.UnifiedGroupResponse) string { return g.ExternalDirectoryObjectId }
	}
}
