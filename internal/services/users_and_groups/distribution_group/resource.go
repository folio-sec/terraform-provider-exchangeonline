package distribution_group

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/internal/provider/shared"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                   = &tfResource{}
	_ resource.ResourceWithConfigure      = &tfResource{}
	_ resource.ResourceWithImportState    = &tfResource{}
	_ resource.ResourceWithValidateConfig = &tfResource{}
)

func NewResource() resource.Resource {
	return &tfResource{}
}

type tfResource struct {
	crud *crud
}

func (r *tfResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	data, ok := req.ProviderData.(*shared.ProviderData)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected ProviderData Source Configure Type",
			fmt.Sprintf("Expected *shared.ProviderData, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}
	r.crud = newCrud(data.ExchangeOnlineClient.DistributionGroup)
}

func (r *tfResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_distribution_group"
}

func (r *tfResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: shared.WithSubcategory("Users and Groups", `Manages a distribution group in Exchange Online.

A distribution group is a mail-enabled Active Directory group object used to distribute messages to a group of recipients.

See: [New-DistributionGroup](https://learn.microsoft.com/en-us/powershell/module/exchange/new-distributiongroup)`),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique name of the distribution group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The unique name of the distribution group. Maximum length is 64 characters.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(64),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"alias": schema.StringAttribute{
				MarkdownDescription: "The Exchange alias (mail nickname) for the distribution group. Maximum length is 64 characters.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(64),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"display_name": schema.StringAttribute{
				MarkdownDescription: "The display name of the distribution group. Maximum length is 256 characters.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtMost(256),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The type of distribution group. Valid values are `Distribution` and `Security`. Defaults to `Distribution`. Changing this forces a new resource to be created.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("Distribution"),
				Validators: []validator.String{
					stringvalidator.OneOf("Distribution", "Security"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"primary_smtp_address": schema.StringAttribute{
				MarkdownDescription: "The primary SMTP email address of the distribution group.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"managed_by": schema.ListAttribute{
				MarkdownDescription: "The owners (managers) of the distribution group. Specify users by email address or distinguished name.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
			},
			"member_depart_restriction": schema.StringAttribute{
				MarkdownDescription: "Specifies the restrictions for members leaving the group. Valid values are `Open` and `Closed`. `Open` cannot be used for Security groups.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.OneOf("Open", "Closed"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"member_join_restriction": schema.StringAttribute{
				MarkdownDescription: "Specifies the restrictions for members joining the group. Valid values are `Open`, `Closed`, and `ApprovalRequired`. `Open` cannot be used for Security groups. Defaults to `Closed`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("Closed"),
				Validators: []validator.String{
					stringvalidator.OneOf("Open", "Closed", "ApprovalRequired"),
				},
			},
			"moderation_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether moderation is enabled for the distribution group. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"moderated_by": schema.ListAttribute{
				MarkdownDescription: "The moderators for the distribution group. Specify users by email address or distinguished name.",
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
			},
			"bypass_nested_moderation_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to allow messages sent from nested moderated distribution groups to bypass moderation. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"bcc_blocked": schema.BoolAttribute{
				MarkdownDescription: "Whether messages sent to the distribution group as BCC recipients are blocked. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"require_sender_authentication_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to require that all senders are authenticated (internal to the organization). Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"send_moderation_notifications": schema.StringAttribute{
				MarkdownDescription: "Specifies when moderation notification messages are sent. Valid values are `Always`, `Internal`, and `Never`. Defaults to `Always`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("Always"),
				Validators: []validator.String{
					stringvalidator.OneOf("Always", "Internal", "Never"),
				},
			},
			"notes": schema.StringAttribute{
				MarkdownDescription: "Notes for the distribution group.",
				Optional:            true,
			},
			"hidden_group_membership_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the membership of the distribution group is hidden from members of the group and users who have permission to view group membership. Defaults to `false`. Changing this forces a new resource to be created.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"hidden_from_address_lists_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the distribution group is hidden from the global address list (GAL). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"external_directory_object_id": schema.StringAttribute{
				MarkdownDescription: "The external directory object ID of the distribution group in Azure AD / Entra ID.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"group_type": schema.StringAttribute{
				MarkdownDescription: "The group type of the distribution group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"recipient_type": schema.StringAttribute{
				MarkdownDescription: "The recipient type.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"recipient_type_details": schema.StringAttribute{
				MarkdownDescription: "The detailed recipient type.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"sam_account_name": schema.StringAttribute{
				MarkdownDescription: "The SAM account name of the distribution group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"is_dir_synced": schema.BoolAttribute{
				MarkdownDescription: "Whether the distribution group is synchronized from an on-premises directory.",
				Computed:            true,
			},
			"email_addresses": schema.ListAttribute{
				MarkdownDescription: "All email addresses (proxy addresses) associated with the distribution group.",
				Computed:            true,
				ElementType:         types.StringType,
			},
			"windows_email_address": schema.StringAttribute{
				MarkdownDescription: "The Windows email address of the distribution group.",
				Computed:            true,
			},
			"distinguished_name": schema.StringAttribute{
				MarkdownDescription: "The distinguished name (DN) of the distribution group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"legacy_exchange_dn": schema.StringAttribute{
				MarkdownDescription: "The legacy Exchange distinguished name of the distribution group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organizational_unit": schema.StringAttribute{
				MarkdownDescription: "The organizational unit (OU) of the distribution group.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"email_address_policy_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the email address policy is enabled for the distribution group.",
				Computed:            true,
			},
			"max_send_size": schema.StringAttribute{
				MarkdownDescription: "The maximum size of a message that can be sent by the distribution group.",
				Computed:            true,
			},
			"max_receive_size": schema.StringAttribute{
				MarkdownDescription: "The maximum size of a message that can be received by the distribution group.",
				Computed:            true,
			},
			"address_list_membership": schema.ListAttribute{
				MarkdownDescription: "The address lists that the distribution group is a member of.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (r *tfResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *tfResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config distributionGroupResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Type.IsNull() || config.Type.IsUnknown() {
		return
	}

	if config.Type.ValueString() == "Security" {
		if !config.MemberJoinRestriction.IsNull() && !config.MemberJoinRestriction.IsUnknown() && config.MemberJoinRestriction.ValueString() == "Open" {
			resp.Diagnostics.AddAttributeError(
				path.Root("member_join_restriction"),
				"Invalid member_join_restriction for Security group",
				"The value \"Open\" is not allowed for member_join_restriction when type is \"Security\". Valid values for Security groups are \"Closed\" and \"ApprovalRequired\".",
			)
		}
		if !config.MemberDepartRestriction.IsNull() && !config.MemberDepartRestriction.IsUnknown() && config.MemberDepartRestriction.ValueString() == "Open" {
			resp.Diagnostics.AddAttributeError(
				path.Root("member_depart_restriction"),
				"Invalid member_depart_restriction for Security group",
				"The value \"Open\" is not allowed for member_depart_restriction when type is \"Security\". The only valid value for Security groups is \"Closed\".",
			)
		}
	}
}

