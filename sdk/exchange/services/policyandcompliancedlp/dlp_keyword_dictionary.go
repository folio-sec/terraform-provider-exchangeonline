package policyandcompliancedlp

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
)

// DlpKeywordDictionaryRequestReadParameters represents parameters for Get-DlpKeywordDictionary
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-dlpkeyworddictionary
type DlpKeywordDictionaryRequestReadParameters struct {
	Name string `json:"Name"`
}

// DlpKeywordDictionaryRequestCreateParameters represents parameters for New-DlpKeywordDictionary
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/new-dlpkeyworddictionary
type DlpKeywordDictionaryRequestCreateParameters struct {
	Name                 string  `json:"Name"`
	FileData             []byte  `json:"FileData,omitempty"`
	Description          *string `json:"Description,omitempty"`
	MatchStyle           *string `json:"MatchStyle,omitempty"`
	DoNotPersistKeywords *bool   `json:"DoNotPersistKeywords,omitempty"`
	Organization         *string `json:"Organization,omitempty"`
}

// DlpKeywordDictionaryRequestUpdateParameters represents parameters for Set-DlpKeywordDictionary
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/set-dlpkeyworddictionary
type DlpKeywordDictionaryRequestUpdateParameters struct {
	Identity             string  `json:"Identity"`
	Name                 *string `json:"Name,omitempty"`
	FileData             []byte  `json:"FileData,omitempty"`
	Description          *string `json:"Description,omitempty"`
	MatchStyle           *string `json:"MatchStyle,omitempty"`
	DoNotPersistKeywords *bool   `json:"DoNotPersistKeywords,omitempty"`
}

// DlpKeywordDictionaryRequestDeleteParameters represents parameters for Remove-DlpKeywordDictionary
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/remove-dlpkeyworddictionary
type DlpKeywordDictionaryRequestDeleteParameters struct {
	// Name is used instead of Identity because the API does not accept Identity for deletion,
	// but accepts Name when passed as the Identity parameter.
	Name string `json:"Identity"`
}

// DlpKeywordDictionaryResponse represents the response from DlpKeywordDictionary cmdlets.
type DlpKeywordDictionaryResponse struct {
	Identity          string `json:"Identity"`
	Name              string `json:"Name"`
	Description       string `json:"Description"`
	KeywordDictionary string `json:"KeywordDictionary"`
	MatchStyle        string `json:"MatchStyle"`
}

type DlpKeywordDictionaryManager manager

func NewDlpKeywordDictionaryManager(commandClient *command.Client) *DlpKeywordDictionaryManager {
	return &DlpKeywordDictionaryManager{
		commandClient: commandClient,
	}
}

func (m *DlpKeywordDictionaryManager) List(ctx context.Context) ([]DlpKeywordDictionaryResponse, error) {
	data := struct {
		Value []DlpKeywordDictionaryResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[struct{}]{
		CmdletInput: command.RequestPayloadCmdletInput[struct{}]{
			CmdletName: "Get-DlpKeywordDictionary",
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list DLP keyword dictionaries: %w", err)
	}

	return data.Value, nil
}

func (m *DlpKeywordDictionaryManager) Read(ctx context.Context, params DlpKeywordDictionaryRequestReadParameters) (*DlpKeywordDictionaryResponse, error) {
	data := struct {
		Value []DlpKeywordDictionaryResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpKeywordDictionaryRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpKeywordDictionaryRequestReadParameters]{
			CmdletName: "Get-DlpKeywordDictionary",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to read DLP keyword dictionary: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("DLP keyword dictionary not found")
	}

	return &data.Value[0], nil
}

func (m *DlpKeywordDictionaryManager) Create(ctx context.Context, params DlpKeywordDictionaryRequestCreateParameters) (*DlpKeywordDictionaryResponse, error) {
	data := struct {
		Value []DlpKeywordDictionaryResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpKeywordDictionaryRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpKeywordDictionaryRequestCreateParameters]{
			CmdletName: "New-DlpKeywordDictionary",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create DLP keyword dictionary: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no DLP keyword dictionary returned from create operation")
	}

	return &data.Value[0], nil
}

func (m *DlpKeywordDictionaryManager) Update(ctx context.Context, params DlpKeywordDictionaryRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpKeywordDictionaryRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpKeywordDictionaryRequestUpdateParameters]{
			CmdletName: "Set-DlpKeywordDictionary",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update DLP keyword dictionary: %w", err)
	}

	return nil
}

func (m *DlpKeywordDictionaryManager) Delete(ctx context.Context, params DlpKeywordDictionaryRequestDeleteParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpKeywordDictionaryRequestDeleteParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpKeywordDictionaryRequestDeleteParameters]{
			CmdletName: "Remove-DlpKeywordDictionary",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete DLP keyword dictionary: %w", err)
	}

	return nil
}
