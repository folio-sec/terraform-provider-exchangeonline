package policyandcompliancedlp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

// DlpFingerprintThresholdConfig represents the threshold configuration for DLP fingerprint.
type DlpFingerprintThresholdConfig struct {
	Low    int `json:"low"`
	Medium int `json:"medium"`
	High   int `json:"high"`
}

func (c DlpFingerprintThresholdConfig) MarshalJSON() ([]byte, error) {
	type inner DlpFingerprintThresholdConfig
	return json.Marshal(struct {
		inner
		ODataType string `json:"@odata.type"`
	}{
		inner:     inner(c),
		ODataType: "#Exchange.GenericHashTable",
	})
}

// DlpFingerprintRequestCreateParameters represents parameters for New-DlpFingerprint
// See: https://learn.microsoft.com/en-us/powershell/module/exchangepowershell/new-dlpfingerprint
type DlpFingerprintRequestCreateParameters struct {
	FileData        types.ExchangeByteArray        `json:"FileData"`
	Description     string                         `json:"Description"`
	IsExact         *bool                          `json:"IsExact,omitempty"`
	ThresholdConfig *DlpFingerprintThresholdConfig `json:"ThresholdConfig,omitempty"`
}

// DlpFingerprintResponse represents the response from New-DlpFingerprint cmdlet.
type DlpFingerprintResponse struct {
	Value                     string `json:"Value"`
	ShingleCount              int    `json:"ShingleCount"`
	Description               string `json:"Description"`
	Threshold                 int    `json:"Threshold"`
	AdvancedFingerprintConfig string `json:"AdvancedFingerprintConfig"`
	LowThreshold              int    `json:"LowThreshold"`
	MediumThreshold           int    `json:"MediumThreshold"`
	HighThreshold             int    `json:"HighThreshold"`
	IsExact                   bool   `json:"IsExact"`
	FingerprintConfigOptions  string `json:"FingerprintConfigOptions"`
	ShingleSize               int    `json:"ShingleSize"`
	PermutationCount          int    `json:"PermutationCount"`
	ProcessingOptions         string `json:"ProcessingOptions"`
	SectionSizeInChars        int    `json:"SectionSizeInChars"`
	IsValid                   bool   `json:"IsValid"`
}

type DlpFingerprintManager manager

func NewDlpFingerprintManager(commandClient *command.Client) *DlpFingerprintManager {
	return &DlpFingerprintManager{
		commandClient: commandClient,
	}
}

func (m *DlpFingerprintManager) Create(ctx context.Context, params DlpFingerprintRequestCreateParameters) ([]DlpFingerprintResponse, error) {
	data := struct {
		Value []DlpFingerprintResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpFingerprintRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpFingerprintRequestCreateParameters]{
			CmdletName: "New-DlpFingerprint",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create DLP fingerprint: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no DLP fingerprint returned from create operation")
	}

	return data.Value, nil
}
