package distribution_group

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type distributionGroupResourceModel struct {
	ID                                 types.String `tfsdk:"id"`
	Name                               types.String `tfsdk:"name"`
	Alias                              types.String `tfsdk:"alias"`
	DisplayName                        types.String `tfsdk:"display_name"`
	Type                               types.String `tfsdk:"type"`
	PrimarySmtpAddress                 types.String `tfsdk:"primary_smtp_address"`
	ManagedBy                          types.List   `tfsdk:"managed_by"`
	MemberDepartRestriction            types.String `tfsdk:"member_depart_restriction"`
	MemberJoinRestriction              types.String `tfsdk:"member_join_restriction"`
	ModerationEnabled                  types.Bool   `tfsdk:"moderation_enabled"`
	ModeratedBy                        types.List   `tfsdk:"moderated_by"`
	BypassNestedModerationEnabled      types.Bool   `tfsdk:"bypass_nested_moderation_enabled"`
	BccBlocked                         types.Bool   `tfsdk:"bcc_blocked"`
	RequireSenderAuthenticationEnabled types.Bool   `tfsdk:"require_sender_authentication_enabled"`
	SendModerationNotifications        types.String `tfsdk:"send_moderation_notifications"`
	Notes                              types.String `tfsdk:"notes"`
	HiddenGroupMembershipEnabled       types.Bool   `tfsdk:"hidden_group_membership_enabled"`
	HiddenFromAddressListsEnabled      types.Bool   `tfsdk:"hidden_from_address_lists_enabled"`
	ExternalDirectoryObjectId          types.String `tfsdk:"external_directory_object_id"`
	GroupType                          types.String `tfsdk:"group_type"`
	RecipientType                      types.String `tfsdk:"recipient_type"`
	RecipientTypeDetails               types.String `tfsdk:"recipient_type_details"`
	SamAccountName                     types.String `tfsdk:"sam_account_name"`
	IsDirSynced                        types.Bool   `tfsdk:"is_dir_synced"`
	EmailAddresses                     types.List   `tfsdk:"email_addresses"`
	WindowsEmailAddress                types.String `tfsdk:"windows_email_address"`
	DistinguishedName                  types.String `tfsdk:"distinguished_name"`
	LegacyExchangeDN                   types.String `tfsdk:"legacy_exchange_dn"`
	OrganizationalUnit                 types.String `tfsdk:"organizational_unit"`
	EmailAddressPolicyEnabled          types.Bool   `tfsdk:"email_address_policy_enabled"`
	MaxSendSize                        types.String `tfsdk:"max_send_size"`
	MaxReceiveSize                     types.String `tfsdk:"max_receive_size"`
	AddressListMembership              types.List   `tfsdk:"address_list_membership"`
}
