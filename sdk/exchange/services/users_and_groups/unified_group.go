package users_and_groups

import (
	"context"
	"fmt"
	"strings"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

// UnifiedGroupRequestReadParameters represents parameters for Get-UnifiedGroup
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-unifiedgroup
type UnifiedGroupRequestReadParameters struct {
	Identity string `json:"Identity"`
	// IncludeAllProperties is required to get properties such as CalendarMemberReadOnly.
	IncludeAllProperties bool `json:"IncludeAllProperties,omitempty"`
}

// UnifiedGroupRequestUpdateParameters represents parameters for Set-UnifiedGroup
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/set-unifiedgroup
//
// Properties that must not change have to be omitted. Sending null is not the
// same: a null MaxSendSize, for example, sets the limit to 0 bytes.
type UnifiedGroupRequestUpdateParameters struct {
	Identity                               string  `json:"Identity"`
	Alias                                  *string `json:"Alias,omitempty"`
	PrimarySmtpAddress                     *string `json:"PrimarySmtpAddress,omitempty"`
	AlwaysSubscribeMembersToCalendarEvents *bool   `json:"AlwaysSubscribeMembersToCalendarEvents,omitempty"`
	AutoSubscribeNewMembers                *bool   `json:"AutoSubscribeNewMembers,omitempty"`
	CalendarMemberReadOnly                 *bool   `json:"CalendarMemberReadOnly,omitempty"`
	ConnectorsEnabled                      *bool   `json:"ConnectorsEnabled,omitempty"`
	HiddenFromAddressListsEnabled          *bool   `json:"HiddenFromAddressListsEnabled,omitempty"`
	HiddenFromExchangeClientsEnabled       *bool   `json:"HiddenFromExchangeClientsEnabled,omitempty"`
	RequireSenderAuthenticationEnabled     *bool   `json:"RequireSenderAuthenticationEnabled,omitempty"`
	SubscriptionEnabled                    *bool   `json:"SubscriptionEnabled,omitempty"`
	UnifiedGroupWelcomeMessageEnabled      *bool   `json:"UnifiedGroupWelcomeMessageEnabled,omitempty"`
	MailTip                                *string `json:"MailTip,omitempty"`
	MaxSendSize                            *string `json:"MaxSendSize,omitempty"`
	MaxReceiveSize                         *string `json:"MaxReceiveSize,omitempty"`
	CustomAttribute1                       *string `json:"CustomAttribute1,omitempty"`
	CustomAttribute2                       *string `json:"CustomAttribute2,omitempty"`
	CustomAttribute3                       *string `json:"CustomAttribute3,omitempty"`
	CustomAttribute4                       *string `json:"CustomAttribute4,omitempty"`
	CustomAttribute5                       *string `json:"CustomAttribute5,omitempty"`
	CustomAttribute6                       *string `json:"CustomAttribute6,omitempty"`
	CustomAttribute7                       *string `json:"CustomAttribute7,omitempty"`
	CustomAttribute8                       *string `json:"CustomAttribute8,omitempty"`
	CustomAttribute9                       *string `json:"CustomAttribute9,omitempty"`
	CustomAttribute10                      *string `json:"CustomAttribute10,omitempty"`
	CustomAttribute11                      *string `json:"CustomAttribute11,omitempty"`
	CustomAttribute12                      *string `json:"CustomAttribute12,omitempty"`
	CustomAttribute13                      *string `json:"CustomAttribute13,omitempty"`
	CustomAttribute14                      *string `json:"CustomAttribute14,omitempty"`
	CustomAttribute15                      *string `json:"CustomAttribute15,omitempty"`
}

// UnifiedGroupResponse represents the part of the Get-UnifiedGroup output that is used.
type UnifiedGroupResponse struct {
	ExternalDirectoryObjectId              string                 `json:"ExternalDirectoryObjectId"`
	ExchangeObjectId                       string                 `json:"ExchangeObjectId"`
	DisplayName                            string                 `json:"DisplayName"`
	Notes                                  string                 `json:"Notes"`
	AccessType                             string                 `json:"AccessType"`
	Alias                                  string                 `json:"Alias"`
	PrimarySmtpAddress                     string                 `json:"PrimarySmtpAddress"`
	EmailAddresses                         []string               `json:"EmailAddresses"`
	AlwaysSubscribeMembersToCalendarEvents bool                   `json:"AlwaysSubscribeMembersToCalendarEvents"`
	AutoSubscribeNewMembers                bool                   `json:"AutoSubscribeNewMembers"`
	CalendarMemberReadOnly                 bool                   `json:"CalendarMemberReadOnly"`
	ConnectorsEnabled                      bool                   `json:"ConnectorsEnabled"`
	HiddenFromAddressListsEnabled          bool                   `json:"HiddenFromAddressListsEnabled"`
	HiddenFromExchangeClientsEnabled       bool                   `json:"HiddenFromExchangeClientsEnabled"`
	RequireSenderAuthenticationEnabled     bool                   `json:"RequireSenderAuthenticationEnabled"`
	SubscriptionEnabled                    bool                   `json:"SubscriptionEnabled"`
	WelcomeMessageEnabled                  bool                   `json:"WelcomeMessageEnabled"`
	MailTip                                *string                `json:"MailTip"`
	MaxSendSize                            string                 `json:"MaxSendSize"`
	MaxReceiveSize                         string                 `json:"MaxReceiveSize"`
	CustomAttribute1                       string                 `json:"CustomAttribute1"`
	CustomAttribute2                       string                 `json:"CustomAttribute2"`
	CustomAttribute3                       string                 `json:"CustomAttribute3"`
	CustomAttribute4                       string                 `json:"CustomAttribute4"`
	CustomAttribute5                       string                 `json:"CustomAttribute5"`
	CustomAttribute6                       string                 `json:"CustomAttribute6"`
	CustomAttribute7                       string                 `json:"CustomAttribute7"`
	CustomAttribute8                       string                 `json:"CustomAttribute8"`
	CustomAttribute9                       string                 `json:"CustomAttribute9"`
	CustomAttribute10                      string                 `json:"CustomAttribute10"`
	CustomAttribute11                      string                 `json:"CustomAttribute11"`
	CustomAttribute12                      string                 `json:"CustomAttribute12"`
	CustomAttribute13                      string                 `json:"CustomAttribute13"`
	CustomAttribute14                      string                 `json:"CustomAttribute14"`
	CustomAttribute15                      string                 `json:"CustomAttribute15"`
	WhenCreatedUTC                         *types.MultiFormatTime `json:"WhenCreatedUTC"`
}

type UnifiedGroupManager manager

func NewUnifiedGroupManager(commandClient *command.Client) *UnifiedGroupManager {
	return &UnifiedGroupManager{
		commandClient: commandClient,
	}
}

// Get returns a single group. identity can be the Entra object ID, the alias or an email address.
func (m *UnifiedGroupManager) Get(ctx context.Context, identity string) (*UnifiedGroupResponse, error) {
	if strings.TrimSpace(identity) == "" {
		// An empty identity would return every group.
		return nil, fmt.Errorf("failed to get unified group: identity must not be empty")
	}

	result, err := command.Invoke[UnifiedGroupRequestReadParameters, UnifiedGroupResponse](ctx, m.commandClient, "Get-UnifiedGroup", UnifiedGroupRequestReadParameters{
		Identity:             identity,
		IncludeAllProperties: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get unified group: %w", err)
	}
	if len(result.Value) != 1 {
		return nil, fmt.Errorf("failed to get unified group: expected exactly one group for %q, got %d", identity, len(result.Value))
	}

	return &result.Value[0], nil
}

// Update changes the given properties and returns the warnings reported by the service.
func (m *UnifiedGroupManager) Update(ctx context.Context, parameters UnifiedGroupRequestUpdateParameters) ([]string, error) {
	result, err := command.Invoke[UnifiedGroupRequestUpdateParameters, struct{}](ctx, m.commandClient, "Set-UnifiedGroup", parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to update unified group: %w", err)
	}

	return result.Warnings, nil
}
