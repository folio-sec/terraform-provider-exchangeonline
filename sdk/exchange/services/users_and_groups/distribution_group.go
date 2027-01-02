package users_and_groups

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

// DistributionGroupRequestReadParameters represents parameters for Get-DistributionGroup
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-distributiongroup
type DistributionGroupRequestReadParameters struct {
	Identity string `json:"Identity"`
}

// DistributionGroupRequestCreateParameters represents parameters for New-DistributionGroup
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/new-distributiongroup
type DistributionGroupRequestCreateParameters struct {
	Name                               string   `json:"Name"`
	Alias                              *string  `json:"Alias,omitempty"`
	BccBlocked                         *bool    `json:"BccBlocked,omitempty"`
	BypassNestedModerationEnabled      *bool    `json:"BypassNestedModerationEnabled,omitempty"`
	CopyOwnerToMember                  *bool    `json:"CopyOwnerToMember,omitempty"`
	Description                        *string  `json:"Description,omitempty"`
	DisplayName                        *string  `json:"DisplayName,omitempty"`
	HiddenGroupMembershipEnabled       *bool    `json:"HiddenGroupMembershipEnabled,omitempty"`
	ManagedBy                          []string `json:"ManagedBy,omitempty"`
	MemberDepartRestriction            *string  `json:"MemberDepartRestriction,omitempty"`
	MemberJoinRestriction              *string  `json:"MemberJoinRestriction,omitempty"`
	ModeratedBy                        []string `json:"ModeratedBy,omitempty"`
	ModerationEnabled                  *bool    `json:"ModerationEnabled,omitempty"`
	Notes                              *string  `json:"Notes,omitempty"`
	OrganizationalUnit                 *string  `json:"OrganizationalUnit,omitempty"`
	PrimarySmtpAddress                 *string  `json:"PrimarySmtpAddress,omitempty"`
	RequireSenderAuthenticationEnabled *bool    `json:"RequireSenderAuthenticationEnabled,omitempty"`
	RoomList                           *bool    `json:"RoomList,omitempty"`
	SendModerationNotifications        *string  `json:"SendModerationNotifications,omitempty"`
	Type                               *string  `json:"Type,omitempty"`
}

// DistributionGroupRequestUpdateParameters represents parameters for Set-DistributionGroup
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/set-distributiongroup
type DistributionGroupRequestUpdateParameters struct {
	Identity                               string   `json:"Identity"`
	Alias                                  *string  `json:"Alias,omitempty"`
	BccBlocked                             *bool    `json:"BccBlocked,omitempty"`
	BypassNestedModerationEnabled          *bool    `json:"BypassNestedModerationEnabled,omitempty"`
	DisplayName                            *string  `json:"DisplayName,omitempty"`
	ManagedBy                              []string `json:"ManagedBy,omitempty"`
	MemberDepartRestriction                *string  `json:"MemberDepartRestriction,omitempty"`
	MemberJoinRestriction                  *string  `json:"MemberJoinRestriction,omitempty"`
	ModeratedBy                            []string `json:"ModeratedBy,omitempty"`
	ModerationEnabled                      *bool    `json:"ModerationEnabled,omitempty"`
	Name                                   *string  `json:"Name,omitempty"`
	Notes                                  *string  `json:"Notes,omitempty"`
	PrimarySmtpAddress                     *string  `json:"PrimarySmtpAddress,omitempty"`
	RequireSenderAuthenticationEnabled     *bool    `json:"RequireSenderAuthenticationEnabled,omitempty"`
	SendModerationNotifications            *string  `json:"SendModerationNotifications,omitempty"`
	AcceptMessagesOnlyFrom                 []string `json:"AcceptMessagesOnlyFrom,omitempty"`
	AcceptMessagesOnlyFromDLMembers        []string `json:"AcceptMessagesOnlyFromDLMembers,omitempty"`
	AcceptMessagesOnlyFromSendersOrMembers []string `json:"AcceptMessagesOnlyFromSendersOrMembers,omitempty"`
	CustomAttribute1                       *string  `json:"CustomAttribute1,omitempty"`
	CustomAttribute2                       *string  `json:"CustomAttribute2,omitempty"`
	CustomAttribute3                       *string  `json:"CustomAttribute3,omitempty"`
	CustomAttribute4                       *string  `json:"CustomAttribute4,omitempty"`
	CustomAttribute5                       *string  `json:"CustomAttribute5,omitempty"`
	CustomAttribute6                       *string  `json:"CustomAttribute6,omitempty"`
	CustomAttribute7                       *string  `json:"CustomAttribute7,omitempty"`
	CustomAttribute8                       *string  `json:"CustomAttribute8,omitempty"`
	CustomAttribute9                       *string  `json:"CustomAttribute9,omitempty"`
	CustomAttribute10                      *string  `json:"CustomAttribute10,omitempty"`
	CustomAttribute11                      *string  `json:"CustomAttribute11,omitempty"`
	CustomAttribute12                      *string  `json:"CustomAttribute12,omitempty"`
	CustomAttribute13                      *string  `json:"CustomAttribute13,omitempty"`
	CustomAttribute14                      *string  `json:"CustomAttribute14,omitempty"`
	CustomAttribute15                      *string  `json:"CustomAttribute15,omitempty"`
	EmailAddresses                         []string `json:"EmailAddresses,omitempty"`
	GrantSendOnBehalfTo                    []string `json:"GrantSendOnBehalfTo,omitempty"`
	HiddenFromAddressListsEnabled          *bool    `json:"HiddenFromAddressListsEnabled,omitempty"`
	SendOofMessageToOriginatorEnabled      *bool    `json:"SendOofMessageToOriginatorEnabled,omitempty"`
}

// DistributionGroupRequestDeleteParameters represents parameters for Remove-DistributionGroup
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/remove-distributiongroup
type DistributionGroupRequestDeleteParameters struct {
	Identity string `json:"Identity"`
}

// DistributionGroupResponse represents the response from Get-DistributionGroup / New-DistributionGroup.
type DistributionGroupResponse struct {
	GroupType                                              string                 `json:"GroupType"`
	SamAccountName                                         string                 `json:"SamAccountName"`
	BypassNestedModerationEnabled                          bool                   `json:"BypassNestedModerationEnabled"`
	IsDirSynced                                            bool                   `json:"IsDirSynced"`
	ManagedBy                                              []string               `json:"ManagedBy"`
	MemberJoinRestriction                                  string                 `json:"MemberJoinRestriction"`
	MemberDepartRestriction                                string                 `json:"MemberDepartRestriction"`
	MigrationToUnifiedGroupInProgress                      bool                   `json:"MigrationToUnifiedGroupInProgress"`
	HiddenGroupMembershipEnabled                           bool                   `json:"HiddenGroupMembershipEnabled"`
	ExpansionServer                                        string                 `json:"ExpansionServer"`
	AcceptMessagesOnlyFromWithDisplayNames                 []string               `json:"AcceptMessagesOnlyFromWithDisplayNames"`
	AcceptMessagesOnlyFromSendersOrMembersWithDisplayNames []string               `json:"AcceptMessagesOnlyFromSendersOrMembersWithDisplayNames"`
	ManagedByWithDisplayName                               []string               `json:"ManagedByWithDisplayName"`
	AcceptMessagesOnlyFromDLMembersWithDisplayNames        []string               `json:"AcceptMessagesOnlyFromDLMembersWithDisplayNames"`
	BypassModerationFromSendersOrMembersWithDisplayNames   []string               `json:"BypassModerationFromSendersOrMembersWithDisplayNames"`
	GrantSendOnBehalfToWithDisplayNames                    []string               `json:"GrantSendOnBehalfToWithDisplayNames"`
	ModeratedByWithDisplayNames                            []string               `json:"ModeratedByWithDisplayNames"`
	RejectMessagesFromSendersOrMembersWithDisplayNames     []string               `json:"RejectMessagesFromSendersOrMembersWithDisplayNames"`
	ReportToManagerEnabled                                 bool                   `json:"ReportToManagerEnabled"`
	ReportToOriginatorEnabled                              bool                   `json:"ReportToOriginatorEnabled"`
	SendOofMessageToOriginatorEnabled                      bool                   `json:"SendOofMessageToOriginatorEnabled"`
	Description                                            []string               `json:"Description"`
	BccBlocked                                             bool                   `json:"BccBlocked"`
	AcceptMessagesOnlyFrom                                 []string               `json:"AcceptMessagesOnlyFrom"`
	AcceptMessagesOnlyFromDLMembers                        []string               `json:"AcceptMessagesOnlyFromDLMembers"`
	AcceptMessagesOnlyFromSendersOrMembers                 []string               `json:"AcceptMessagesOnlyFromSendersOrMembers"`
	AddressListMembership                                  []string               `json:"AddressListMembership"`
	AdministrativeUnits                                    []string               `json:"AdministrativeUnits"`
	Alias                                                  string                 `json:"Alias"`
	ArbitrationMailbox                                     string                 `json:"ArbitrationMailbox"`
	BypassModerationFromSendersOrMembers                   []string               `json:"BypassModerationFromSendersOrMembers"`
	OrganizationalUnit                                     string                 `json:"OrganizationalUnit"`
	CustomAttribute1                                       string                 `json:"CustomAttribute1"`
	CustomAttribute2                                       string                 `json:"CustomAttribute2"`
	CustomAttribute3                                       string                 `json:"CustomAttribute3"`
	CustomAttribute4                                       string                 `json:"CustomAttribute4"`
	CustomAttribute5                                       string                 `json:"CustomAttribute5"`
	CustomAttribute6                                       string                 `json:"CustomAttribute6"`
	CustomAttribute7                                       string                 `json:"CustomAttribute7"`
	CustomAttribute8                                       string                 `json:"CustomAttribute8"`
	CustomAttribute9                                       string                 `json:"CustomAttribute9"`
	CustomAttribute10                                      string                 `json:"CustomAttribute10"`
	CustomAttribute11                                      string                 `json:"CustomAttribute11"`
	CustomAttribute12                                      string                 `json:"CustomAttribute12"`
	CustomAttribute13                                      string                 `json:"CustomAttribute13"`
	CustomAttribute14                                      string                 `json:"CustomAttribute14"`
	CustomAttribute15                                      string                 `json:"CustomAttribute15"`
	ExtensionCustomAttribute1                              []string               `json:"ExtensionCustomAttribute1"`
	ExtensionCustomAttribute2                              []string               `json:"ExtensionCustomAttribute2"`
	ExtensionCustomAttribute3                              []string               `json:"ExtensionCustomAttribute3"`
	ExtensionCustomAttribute4                              []string               `json:"ExtensionCustomAttribute4"`
	ExtensionCustomAttribute5                              []string               `json:"ExtensionCustomAttribute5"`
	DisplayName                                            string                 `json:"DisplayName"`
	EmailAddresses                                         []string               `json:"EmailAddresses"`
	GrantSendOnBehalfTo                                    []string               `json:"GrantSendOnBehalfTo"`
	ExternalDirectoryObjectId                              string                 `json:"ExternalDirectoryObjectId"`
	HiddenFromAddressListsEnabled                          bool                   `json:"HiddenFromAddressListsEnabled"`
	LastExchangeChangedTime                                *types.MultiFormatTime `json:"LastExchangeChangedTime"`
	LegacyExchangeDN                                       string                 `json:"LegacyExchangeDN"`
	MaxSendSize                                            string                 `json:"MaxSendSize"`
	MaxReceiveSize                                         string                 `json:"MaxReceiveSize"`
	ModeratedBy                                            []string               `json:"ModeratedBy"`
	ModerationEnabled                                      bool                   `json:"ModerationEnabled"`
	PoliciesIncluded                                       []string               `json:"PoliciesIncluded"`
	PoliciesExcluded                                       []string               `json:"PoliciesExcluded"`
	EmailAddressPolicyEnabled                              bool                   `json:"EmailAddressPolicyEnabled"`
	PrimarySmtpAddress                                     string                 `json:"PrimarySmtpAddress"`
	RecipientType                                          string                 `json:"RecipientType"`
	RecipientTypeDetails                                   string                 `json:"RecipientTypeDetails"`
	RejectMessagesFrom                                     []string               `json:"RejectMessagesFrom"`
	RejectMessagesFromDLMembers                            []string               `json:"RejectMessagesFromDLMembers"`
	RejectMessagesFromSendersOrMembers                     []string               `json:"RejectMessagesFromSendersOrMembers"`
	RequireSenderAuthenticationEnabled                     bool                   `json:"RequireSenderAuthenticationEnabled"`
	SimpleDisplayName                                      string                 `json:"SimpleDisplayName"`
	SendModerationNotifications                            string                 `json:"SendModerationNotifications"`
	UMDtmfMap                                              []string               `json:"UMDtmfMap"`
	WindowsEmailAddress                                    string                 `json:"WindowsEmailAddress"`
	MailTip                                                *string                `json:"MailTip"`
	MailTipTranslations                                    []string               `json:"MailTipTranslations"`
	Identity                                               string                 `json:"Identity"`
	Id                                                     string                 `json:"Id"`
	IsValid                                                bool                   `json:"IsValid"`
	ExchangeVersion                                        string                 `json:"ExchangeVersion"`
	Name                                                   string                 `json:"Name"`
	DistinguishedName                                      string                 `json:"DistinguishedName"`
	ObjectCategory                                         *string                `json:"ObjectCategory"`
	ObjectClass                                            []string               `json:"ObjectClass"`
	WhenChanged                                            *types.MultiFormatTime `json:"WhenChanged"`
	WhenCreated                                            *types.MultiFormatTime `json:"WhenCreated"`
	WhenChangedUTC                                         *types.MultiFormatTime `json:"WhenChangedUTC"`
	WhenCreatedUTC                                         *types.MultiFormatTime `json:"WhenCreatedUTC"`
	ExchangeObjectId                                       string                 `json:"ExchangeObjectId"`
	OrganizationalUnitRoot                                 string                 `json:"OrganizationalUnitRoot"`
	OrganizationId                                         string                 `json:"OrganizationId"`
	Guid                                                   string                 `json:"Guid"`
	OriginatingServer                                      string                 `json:"OriginatingServer"`
}

type DistributionGroupManager manager

func NewDistributionGroupManager(commandClient *command.Client) *DistributionGroupManager {
	return &DistributionGroupManager{
		commandClient: commandClient,
	}
}

func (m *DistributionGroupManager) List(ctx context.Context) ([]DistributionGroupResponse, error) {
	data := struct {
		Value []DistributionGroupResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[struct{}]{
		CmdletInput: command.RequestPayloadCmdletInput[struct{}]{
			CmdletName: "Get-DistributionGroup",
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list distribution groups: %w", err)
	}

	return data.Value, nil
}

func (m *DistributionGroupManager) Read(ctx context.Context, params DistributionGroupRequestReadParameters) (*DistributionGroupResponse, error) {
	data := struct {
		Value []DistributionGroupResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupRequestReadParameters]{
			CmdletName: "Get-DistributionGroup",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to read distribution group: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("distribution group not found")
	}

	return &data.Value[0], nil
}

func (m *DistributionGroupManager) Create(ctx context.Context, params DistributionGroupRequestCreateParameters) (*DistributionGroupResponse, error) {
	data := struct {
		Value []DistributionGroupResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupRequestCreateParameters]{
			CmdletName: "New-DistributionGroup",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create distribution group: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no distribution group returned from create operation")
	}

	return &data.Value[0], nil
}

func (m *DistributionGroupManager) Update(ctx context.Context, params DistributionGroupRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupRequestUpdateParameters]{
			CmdletName: "Set-DistributionGroup",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update distribution group: %w", err)
	}

	return nil
}

func (m *DistributionGroupManager) Delete(ctx context.Context, params DistributionGroupRequestDeleteParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupRequestDeleteParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupRequestDeleteParameters]{
			CmdletName: "Remove-DistributionGroup",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete distribution group: %w", err)
	}

	return nil
}
