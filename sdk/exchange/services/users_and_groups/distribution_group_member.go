package users_and_groups

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
)

// DistributionGroupMemberRequestReadParameters represents parameters for Get-DistributionGroupMember
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-distributiongroupmember
type DistributionGroupMemberRequestReadParameters struct {
	Identity string `json:"Identity"`
}

// DistributionGroupMemberRequestUpdateParameters represents parameters for Update-DistributionGroupMember
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/update-distributiongroupmember
type DistributionGroupMemberRequestUpdateParameters struct {
	Identity                        string   `json:"Identity"`
	Members                         []string `json:"Members"`
	BypassSecurityGroupManagerCheck *bool    `json:"BypassSecurityGroupManagerCheck,omitempty"`
}

// DistributionGroupMemberRequestAddParameters represents parameters for Add-DistributionGroupMember
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/add-distributiongroupmember
type DistributionGroupMemberRequestAddParameters struct {
	Identity                        string `json:"Identity"`
	Member                          string `json:"Member"`
	BypassSecurityGroupManagerCheck *bool  `json:"BypassSecurityGroupManagerCheck,omitempty"`
}

// DistributionGroupMemberRequestRemoveParameters represents parameters for Remove-DistributionGroupMember
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/remove-distributiongroupmember
type DistributionGroupMemberRequestRemoveParameters struct {
	Identity                        string `json:"Identity"`
	Member                          string `json:"Member"`
	BypassSecurityGroupManagerCheck *bool  `json:"BypassSecurityGroupManagerCheck,omitempty"`
}

// DistributionGroupMemberResponse represents the response from Get-DistributionGroupMember.
type DistributionGroupMemberResponse struct {
	Name               string `json:"Name"`
	Alias              string `json:"Alias"`
	DisplayName        string `json:"DisplayName"`
	PrimarySmtpAddress string `json:"PrimarySmtpAddress"`
	RecipientType      string `json:"RecipientType"`
	Identity           string `json:"Identity"`
	Guid               string `json:"Guid"`
}

type DistributionGroupMemberManager manager

func NewDistributionGroupMemberManager(commandClient *command.Client) *DistributionGroupMemberManager {
	return &DistributionGroupMemberManager{
		commandClient: commandClient,
	}
}

func (m *DistributionGroupMemberManager) List(ctx context.Context, params DistributionGroupMemberRequestReadParameters) ([]DistributionGroupMemberResponse, error) {
	data := struct {
		Value []DistributionGroupMemberResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupMemberRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupMemberRequestReadParameters]{
			CmdletName: "Get-DistributionGroupMember",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list distribution group members: %w", err)
	}

	return data.Value, nil
}

func (m *DistributionGroupMemberManager) Update(ctx context.Context, params DistributionGroupMemberRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupMemberRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupMemberRequestUpdateParameters]{
			CmdletName: "Update-DistributionGroupMember",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update distribution group members: %w", err)
	}

	return nil
}

func (m *DistributionGroupMemberManager) Add(ctx context.Context, params DistributionGroupMemberRequestAddParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupMemberRequestAddParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupMemberRequestAddParameters]{
			CmdletName: "Add-DistributionGroupMember",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to add distribution group member: %w", err)
	}

	return nil
}

func (m *DistributionGroupMemberManager) Remove(ctx context.Context, params DistributionGroupMemberRequestRemoveParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DistributionGroupMemberRequestRemoveParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DistributionGroupMemberRequestRemoveParameters]{
			CmdletName: "Remove-DistributionGroupMember",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to remove distribution group member: %w", err)
	}

	return nil
}
