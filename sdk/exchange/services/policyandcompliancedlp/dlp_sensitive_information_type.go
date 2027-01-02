package policyandcompliancedlp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

// DlpSensitiveInformationTypeRequestReadParameters represents parameters for Get-DlpSensitiveInformationType
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/get-dlpsensitiveinformationtype
type DlpSensitiveInformationTypeRequestReadParameters struct {
	Identity string `json:"Identity"`
}

// DlpSensitiveInformationTypeThresholdConfig represents the threshold configuration for document fingerprinting
// See: https://learn.microsoft.com/en-us/purview/sit-document-fingerprinting
type DlpSensitiveInformationTypeThresholdConfig struct {
	Low    int `json:"low"`
	Medium int `json:"medium"`
	High   int `json:"high"`
}

func (c DlpSensitiveInformationTypeThresholdConfig) MarshalJSON() ([]byte, error) {
	type inner DlpSensitiveInformationTypeThresholdConfig
	return json.Marshal(struct {
		inner
		ODataType string `json:"@odata.type"`
	}{
		inner:     inner(c),
		ODataType: "#Exchange.GenericHashTable",
	})
}

// DlpSensitiveInformationTypeRequestCreateParameters represents parameters for New-DlpSensitiveInformationType
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/new-dlpsensitiveinformationtype
type DlpSensitiveInformationTypeRequestCreateParameters struct {
	ThresholdConfig *DlpSensitiveInformationTypeThresholdConfig `json:"ThresholdConfig,omitempty"`
	FileData        *types.ExchangeByteArray                    `json:"FileData,omitempty"`
	Fingerprints    *[]DlpFingerprintResponse                   `json:"Fingerprints,omitempty"`
	Description     *string                                     `json:"Description,omitempty"`
	Name            string                                      `json:"Name"`
	IsExact         *bool                                       `json:"IsExact,omitempty"`
	Locale          *string                                     `json:"Locale,omitempty"`
}

// DlpSensitiveInformationTypeRequestUpdateParameters represents parameters for Set-DlpSensitiveInformationType
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/set-dlpsensitiveinformationtype
type DlpSensitiveInformationTypeRequestUpdateParameters struct {
	Identity        string                                      `json:"Identity"`
	Name            *string                                     `json:"Name,omitempty"`
	FileData        *types.ExchangeByteArray                    `json:"FileData,omitempty"`
	Fingerprints    *[]DlpFingerprintResponse                   `json:"Fingerprints,omitempty"`
	Description     *string                                     `json:"Description,omitempty"`
	IsExact         *bool                                       `json:"IsExact,omitempty"`
	Locale          *string                                     `json:"Locale,omitempty"`
	ThresholdConfig *DlpSensitiveInformationTypeThresholdConfig `json:"ThresholdConfig,omitempty"`
}

// DlpSensitiveInformationTypeRequestDeleteParameters represents parameters for Remove-DlpSensitiveInformationType
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/remove-dlpsensitiveinformationtype
type DlpSensitiveInformationTypeRequestDeleteParameters struct {
	Identity string `json:"Identity"`
}

// RulePackageBlobResponse represents the RulePackageBlob field in the New-DlpSensitiveInformationType response.
type RulePackageBlobResponse struct {
	ChangedProperties []string                `json:"ChangedProperties"`
	Data              types.ExchangeByteArray `json:"Data"`
}

// DlpSensitiveInformationTypeCreateResponse represents the response from New-DlpSensitiveInformationType.
// This cmdlet returns a rule package object, not an individual SIT.
type DlpSensitiveInformationTypeCreateResponse struct {
	KeywordDictionaryBlob        *json.RawMessage      `json:"KeywordDictionaryBlob"`
	CreatedBy                    string                `json:"CreatedBy"`
	LastModifiedBy               string                `json:"LastModifiedBy"`
	LogicalWorkload              string                `json:"LogicalWorkload"`
	SyncWorkload                 string                `json:"SyncWorkload"`
	Workload                     string                `json:"Workload"`
	BindingWorkload              string                `json:"BindingWorkload"`
	PolicyVersion                string                `json:"PolicyVersion"`
	CreationTimeUtc              types.MultiFormatTime `json:"CreationTimeUtc"`
	ModificationTimeUtc          types.MultiFormatTime `json:"ModificationTimeUtc"`
	MasterIdentity               string                `json:"MasterIdentity"`
	Namespace                    string                `json:"Namespace"`
	DualWriteUnifiedPolicyObject bool                  `json:"DualWriteUnifiedPolicyObject"`
	DualWriteForPolicyScenario   int                   `json:"DualWriteForPolicyScenario"`
	AssociatedScopes             []string              `json:"AssociatedScopes"`
	AdminDisplayName             string                `json:"AdminDisplayName"`
	ExchangeVersion              string                `json:"ExchangeVersion"`
	// This Name is UUID, not the rule package name.
	Name                   string                  `json:"Name"`
	DistinguishedName      string                  `json:"DistinguishedName"`
	Identity               string                  `json:"Identity"`
	ObjectCategory         *string                 `json:"ObjectCategory"`
	ObjectClass            []string                `json:"ObjectClass"`
	WhenChanged            types.MultiFormatTime   `json:"WhenChanged"`
	WhenCreated            types.MultiFormatTime   `json:"WhenCreated"`
	WhenChangedUTC         types.MultiFormatTime   `json:"WhenChangedUTC"`
	WhenCreatedUTC         types.MultiFormatTime   `json:"WhenCreatedUTC"`
	ExchangeObjectId       string                  `json:"ExchangeObjectId"`
	OrganizationalUnitRoot string                  `json:"OrganizationalUnitRoot"`
	OrganizationId         string                  `json:"OrganizationId"`
	Id                     string                  `json:"Id"`
	Guid                   string                  `json:"Guid"`
	OriginatingServer      string                  `json:"OriginatingServer"`
	IsValid                bool                    `json:"IsValid"`
	RulePackageBlob        RulePackageBlobResponse `json:"RulePackageBlob"`
}

// LocalizedEntry represents a localized key-value pair in AllLocalizedNames/AllLocalizedDescriptions.
type LocalizedEntry struct {
	Key   string `json:"_key"`
	Value string `json:"_value"`
}

// DlpSensitiveInformationTypeResponse represents the response from Get-DlpSensitiveInformationType.
type DlpSensitiveInformationTypeResponse struct {
	Identity                                  string                `json:"Identity"`
	Id                                        string                `json:"Id"`
	Name                                      string                `json:"Name"`
	Description                               string                `json:"Description"`
	Clonable                                  string                `json:"Clonable"`
	RecommendedConfidence                     *json.RawMessage      `json:"RecommendedConfidence"`
	RecommendedConfidenceLevel                string                `json:"RecommendedConfidenceLevel"`
	HighConfidenceLevelEntityDetails          *json.RawMessage      `json:"HighConfidenceLevelEntityDetails"`
	MediumConfidenceLevelEntityDetails        *json.RawMessage      `json:"MediumConfidenceLevelEntityDetails"`
	LowConfidenceLevelEntityDetails           *json.RawMessage      `json:"LowConfidenceLevelEntityDetails"`
	PrimitiveElementDetails                   *json.RawMessage      `json:"PrimitiveElementDetails"`
	Publisher                                 string                `json:"Publisher"`
	Type                                      string                `json:"Type"`
	Classifier                                string                `json:"Classifier"`
	PrimitiveType                             string                `json:"PrimitiveType"`
	Fingerprints                              []string              `json:"Fingerprints"`
	DlpSensitiveInformationTypeRuleCollection string                `json:"DlpSensitiveInformationTypeRuleCollection"`
	RulePackId                                string                `json:"RulePackId"`
	WhenChanged                               *json.RawMessage      `json:"WhenChanged"`
	MinEngineVersion                          string                `json:"MinEngineVersion"`
	FormalName                                string                `json:"FormalName"`
	State                                     string                `json:"State"`
	Capability                                string                `json:"Capability"`
	LastModifiedTime                          types.MultiFormatTime `json:"LastModifiedTime"`
	PerfEvaluationState                       string                `json:"PerfEvaluationState"`
	LocalizedName                             string                `json:"LocalizedName"`
	DefaultCulture                            string                `json:"DefaultCulture"`
	// When New-DlpSensitiveInformationType is called with ThresholdConfig, this is empty.
	ThresholdConfig          *json.RawMessage `json:"ThresholdConfig"`
	IsExact                  bool             `json:"IsExact"`
	IsValid                  *bool            `json:"IsValid"`
	ObjectState              string           `json:"ObjectState"`
	PhysicalInstanceID       *string          `json:"PhysicalInstanceID"`
	ResultState              *string          `json:"ResultState"`
	Content                  *json.RawMessage `json:"Content"`
	AllLocalizedNames        []LocalizedEntry `json:"AllLocalizedNames"`
	AllLocalizedDescriptions []LocalizedEntry `json:"AllLocalizedDescriptions"`
}

type DlpSensitiveInformationTypeManager manager

func NewDlpSensitiveInformationTypeManager(commandClient *command.Client) *DlpSensitiveInformationTypeManager {
	return &DlpSensitiveInformationTypeManager{
		commandClient: commandClient,
	}
}

func (m *DlpSensitiveInformationTypeManager) List(ctx context.Context) ([]DlpSensitiveInformationTypeResponse, error) {
	data := struct {
		Value []DlpSensitiveInformationTypeResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[struct{}]{
		CmdletInput: command.RequestPayloadCmdletInput[struct{}]{
			CmdletName: "Get-DlpSensitiveInformationType",
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list DLP sensitive information types: %w", err)
	}

	return data.Value, nil
}

func (m *DlpSensitiveInformationTypeManager) Read(ctx context.Context, params DlpSensitiveInformationTypeRequestReadParameters) (*DlpSensitiveInformationTypeResponse, error) {
	data := struct {
		Value []DlpSensitiveInformationTypeResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpSensitiveInformationTypeRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpSensitiveInformationTypeRequestReadParameters]{
			CmdletName: "Get-DlpSensitiveInformationType",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to read DLP sensitive information type: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("DLP sensitive information type not found")
	}

	return &data.Value[0], nil
}

func (m *DlpSensitiveInformationTypeManager) Create(ctx context.Context, params DlpSensitiveInformationTypeRequestCreateParameters) (*DlpSensitiveInformationTypeCreateResponse, error) {
	data := struct {
		Value []DlpSensitiveInformationTypeCreateResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpSensitiveInformationTypeRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpSensitiveInformationTypeRequestCreateParameters]{
			CmdletName: "New-DlpSensitiveInformationType",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create DLP sensitive information type: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no DLP sensitive information type returned from create operation")
	}

	return &data.Value[0], nil
}

func (m *DlpSensitiveInformationTypeManager) Update(ctx context.Context, params DlpSensitiveInformationTypeRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpSensitiveInformationTypeRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpSensitiveInformationTypeRequestUpdateParameters]{
			CmdletName: "Set-DlpSensitiveInformationType",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update DLP sensitive information type: %w", err)
	}

	return nil
}

func (m *DlpSensitiveInformationTypeManager) Delete(ctx context.Context, params DlpSensitiveInformationTypeRequestDeleteParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpSensitiveInformationTypeRequestDeleteParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpSensitiveInformationTypeRequestDeleteParameters]{
			CmdletName: "Remove-DlpSensitiveInformationType",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete DLP sensitive information type: %w", err)
	}

	return nil
}
