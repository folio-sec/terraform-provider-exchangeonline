package policyandcompliancedlp

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

type DlpEdmSchemaRequestCreateParameters struct {
	EdmSchemaXml []byte `json:"FileData"`
}

type DlpEdmSchemaRequestReadParameters struct {
	Identity string `json:"Identity"`
}

type DlpEdmSchemaRequestUpdateParameters struct {
	EdmSchemaXml []byte `json:"FileData"`
}

type DlpEdmSchemaRequestDeleteParameters struct {
	Identity string `json:"Identity"`
}

type DlpEdmSchemaResponse struct {
	DataStoreName     string                 `json:"DataStoreName"`
	Description       string                 `json:"Description"`
	Version           uint32                 `json:"Version"`
	CreatedDate       types.MultiFormatTime  `json:"CreatedDate"`
	ModifiedDate      types.MultiFormatTime  `json:"ModifiedDate"`
	EdmSchemaXml      string                 `json:"EdmSchemaXml"`
	Identity          string                 `json:"Identity"`
	DistinguishedName string                 `json:"DistinguishedName"`
	Guid              string                 `json:"Guid"`
	ImmutableId       string                 `json:"ImmutableId"`
	OrganizationId    string                 `json:"OrganizationId"`
	Name              string                 `json:"Name"`
	IsValid           bool                   `json:"IsValid"`
	WhenChanged       *types.MultiFormatTime `json:"WhenChanged"`
}

type DlpEdmSchemaManager manager

func NewDlpEdmSchemaManager(commandClient *command.Client) *DlpEdmSchemaManager {
	return &DlpEdmSchemaManager{
		commandClient: commandClient,
	}
}

func (m *DlpEdmSchemaManager) List(ctx context.Context) ([]DlpEdmSchemaResponse, error) {
	data := struct {
		Value []DlpEdmSchemaResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[struct{}]{
		CmdletInput: command.RequestPayloadCmdletInput[struct{}]{
			CmdletName: "Get-DlpEdmSchema",
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list DLP EDM schemas: %w", err)
	}

	return data.Value, nil
}

func (m *DlpEdmSchemaManager) Read(ctx context.Context, params DlpEdmSchemaRequestReadParameters) (*DlpEdmSchemaResponse, error) {
	data := struct {
		Value []DlpEdmSchemaResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpEdmSchemaRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpEdmSchemaRequestReadParameters]{
			CmdletName: "Get-DlpEdmSchema",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to read DLP EDM schema: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("DLP EDM schema not found")
	}

	return &data.Value[0], nil
}

func (m *DlpEdmSchemaManager) Create(ctx context.Context, params DlpEdmSchemaRequestCreateParameters) (*DlpEdmSchemaResponse, error) {
	data := struct {
		Value []DlpEdmSchemaResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpEdmSchemaRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpEdmSchemaRequestCreateParameters]{
			CmdletName: "New-DlpEdmSchema",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create DLP EDM schema: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no DLP EDM schema returned from create operation")
	}

	return &data.Value[0], nil
}

func (m *DlpEdmSchemaManager) Update(ctx context.Context, params DlpEdmSchemaRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpEdmSchemaRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpEdmSchemaRequestUpdateParameters]{
			CmdletName: "Set-DlpEdmSchema",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update DLP EDM schema: %w", err)
	}

	return nil
}

func (m *DlpEdmSchemaManager) Delete(ctx context.Context, params DlpEdmSchemaRequestDeleteParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpEdmSchemaRequestDeleteParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpEdmSchemaRequestDeleteParameters]{
			CmdletName: "Remove-DlpEdmSchema",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete DLP EDM schema: %w", err)
	}

	return nil
}
