package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSourceWithConfigure        = (*unifiedGroupDataSource)(nil)
	_ datasource.DataSourceWithConfigValidators = (*unifiedGroupDataSource)(nil)
)

type unifiedGroupDataSource struct {
	groups unifiedGroupClient
}

type unifiedGroupDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	GroupID        types.String `tfsdk:"group_id"`
	DisplayName    types.String `tfsdk:"display_name"`
	Notes          types.String `tfsdk:"notes"`
	AccessType     types.String `tfsdk:"access_type"`
	EmailAddresses types.Set    `tfsdk:"email_addresses"`
	UnifiedGroupSettings
}

func newUnifiedGroupDataSource() datasource.DataSource {
	return &unifiedGroupDataSource{}
}

func (d *unifiedGroupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_unified_group"
}

func (d *unifiedGroupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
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

	// The lookup keys replace the computed attributes of the same name.
	attributes["group_id"] = schema.StringAttribute{
		MarkdownDescription: "The Entra object ID of the group.",
		Optional:            true,
		Computed:            true,
		Validators:          []validator.String{uuidValidator()},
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

func (d *unifiedGroupDataSource) ConfigValidators(context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(path.MatchRoot("group_id"), path.MatchRoot("alias"), path.MatchRoot("primary_smtp_address")),
	}
}

func (d *unifiedGroupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if client := clientFromProviderData(req.ProviderData, &resp.Diagnostics); client != nil {
		d.groups = client.UnifiedGroup
	}
}

func (d *unifiedGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data unifiedGroupDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, defaultReadTimeout)
	defer cancel()

	identity := data.GroupID.ValueString()
	if !data.Alias.IsNull() {
		identity = data.Alias.ValueString()
	} else if !data.PrimarySmtpAddress.IsNull() {
		identity = data.PrimarySmtpAddress.ValueString()
	}

	group, err := d.groups.Get(ctx, identity)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group", err.Error())
		return
	}

	// Exchange accepts any kind of identity, so check that the intended property matched.
	if (!data.GroupID.IsNull() && !strings.EqualFold(group.ExternalDirectoryObjectId, identity)) ||
		(!data.Alias.IsNull() && !strings.EqualFold(group.Alias, identity)) ||
		(!data.PrimarySmtpAddress.IsNull() && !strings.EqualFold(group.PrimarySmtpAddress, identity)) {
		resp.Diagnostics.AddError("Unable to read the Microsoft 365 group",
			"No group has the requested value. Exchange Online matched "+identity+" with another property of the group "+group.ExternalDirectoryObjectId+".")
		return
	}

	alias := data.Alias
	data.refresh(group)
	if !alias.IsNull() {
		data.Alias = alias // keep the configured case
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
