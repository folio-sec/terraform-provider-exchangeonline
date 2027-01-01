package policyandcompliancedlp

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

type DlpCompliancePolicyRequestReadParameters struct {
	Identity string `json:"Identity"`
}

type DlpCompliancePolicyRequestCreateParameters struct {
	Name                                  string                 `json:"Name"`
	Comment                               *string                `json:"Comment,omitempty"`
	Mode                                  *string                `json:"Mode,omitempty"`
	Priority                              *int                   `json:"Priority,omitempty"`
	ExchangeLocation                      []string               `json:"ExchangeLocation,omitempty"`
	SharePointLocation                    []string               `json:"SharePointLocation,omitempty"`
	SharePointLocationException           []string               `json:"SharePointLocationException,omitempty"`
	OneDriveLocation                      []string               `json:"OneDriveLocation,omitempty"`
	OneDriveLocationException             []string               `json:"OneDriveLocationException,omitempty"`
	TeamsLocation                         []string               `json:"TeamsLocation,omitempty"`
	TeamsLocationException                []string               `json:"TeamsLocationException,omitempty"`
	EndpointDlpLocation                   []string               `json:"EndpointDlpLocation,omitempty"`
	EndpointDlpLocationException          []string               `json:"EndpointDlpLocationException,omitempty"`
	EndpointDlpExtendedLocations          *string                `json:"EndpointDlpExtendedLocations,omitempty"`
	EndpointDlpAdaptiveScopes             []string               `json:"EndpointDlpAdaptiveScopes,omitempty"`
	EndpointDlpAdaptiveScopesException    []string               `json:"EndpointDlpAdaptiveScopesException,omitempty"`
	PowerBIDlpLocation                    []string               `json:"PowerBIDlpLocation,omitempty"`
	PowerBIDlpLocationException           []string               `json:"PowerBIDlpLocationException,omitempty"`
	ThirdPartyAppDlpLocation              []string               `json:"ThirdPartyAppDlpLocation,omitempty"`
	ThirdPartyAppDlpLocationException     []string               `json:"ThirdPartyAppDlpLocationException,omitempty"`
	OnPremisesScannerDlpLocation          []string               `json:"OnPremisesScannerDlpLocation,omitempty"`
	OnPremisesScannerDlpLocationException []string               `json:"OnPremisesScannerDlpLocationException,omitempty"`
	ExchangeAdaptiveScopes                []string               `json:"ExchangeAdaptiveScopes,omitempty"`
	ExchangeAdaptiveScopesException       []string               `json:"ExchangeAdaptiveScopesException,omitempty"`
	SharePointAdaptiveScopes              []string               `json:"SharePointAdaptiveScopes,omitempty"`
	SharePointAdaptiveScopesException     []string               `json:"SharePointAdaptiveScopesException,omitempty"`
	OneDriveAdaptiveScopes                []string               `json:"OneDriveAdaptiveScopes,omitempty"`
	OneDriveAdaptiveScopesException       []string               `json:"OneDriveAdaptiveScopesException,omitempty"`
	TeamsAdaptiveScopes                   []string               `json:"TeamsAdaptiveScopes,omitempty"`
	TeamsAdaptiveScopesException          []string               `json:"TeamsAdaptiveScopesException,omitempty"`
	ExchangeSenderMemberOf                []string               `json:"ExchangeSenderMemberOf,omitempty"`
	ExchangeSenderMemberOfException       []string               `json:"ExchangeSenderMemberOfException,omitempty"`
	OneDriveSharedBy                      []string               `json:"OneDriveSharedBy,omitempty"`
	ExceptIfOneDriveSharedBy              []string               `json:"ExceptIfOneDriveSharedBy,omitempty"`
	OneDriveSharedByMemberOf              []string               `json:"OneDriveSharedByMemberOf,omitempty"`
	ExceptIfOneDriveSharedByMemberOf      []string               `json:"ExceptIfOneDriveSharedByMemberOf,omitempty"`
	PolicyRBACScopes                      []string               `json:"PolicyRBACScopes,omitempty"`
	PolicyTemplateInfo                    map[string]interface{} `json:"PolicyTemplateInfo,omitzero"`
	EnforcementPlanes                     []string               `json:"EnforcementPlanes,omitempty"`
	Locations                             *string                `json:"Locations,omitempty"`
	IsFromSmartInsights                   *bool                  `json:"IsFromSmartInsights,omitempty"`
	Force                                 *bool                  `json:"Force,omitempty"`
	ValidatePolicy                        *bool                  `json:"ValidatePolicy,omitempty"`
}

type DlpCompliancePolicyRequestUpdateParameters struct {
	Identity                                    string                 `json:"Identity"`
	AddEndpointDlpLocation                      []string               `json:"AddEndpointDlpLocation,omitempty"`
	AddEndpointDlpLocationException             []string               `json:"AddEndpointDlpLocationException,omitempty"`
	AddExchangeLocation                         []string               `json:"AddExchangeLocation,omitempty"`
	AddOneDriveLocation                         []string               `json:"AddOneDriveLocation,omitempty"`
	AddOneDriveLocationException                []string               `json:"AddOneDriveLocationException,omitempty"`
	AddOnPremisesScannerDlpLocation             []string               `json:"AddOnPremisesScannerDlpLocation,omitempty"`
	AddOnPremisesScannerDlpLocationException    []string               `json:"AddOnPremisesScannerDlpLocationException,omitempty"`
	AddPowerBIDlpLocation                       []string               `json:"AddPowerBIDlpLocation,omitempty"`
	AddPowerBIDlpLocationException              []string               `json:"AddPowerBIDlpLocationException,omitempty"`
	AddSharePointLocation                       []string               `json:"AddSharePointLocation,omitempty"`
	AddSharePointLocationException              []string               `json:"AddSharePointLocationException,omitempty"`
	AddTeamsLocation                            []string               `json:"AddTeamsLocation,omitempty"`
	AddTeamsLocationException                   []string               `json:"AddTeamsLocationException,omitempty"`
	AddThirdPartyAppDlpLocation                 []string               `json:"AddThirdPartyAppDlpLocation,omitempty"`
	AddThirdPartyAppDlpLocationException        []string               `json:"AddThirdPartyAppDlpLocationException,omitempty"`
	Comment                                     *string                `json:"Comment,omitempty"`
	EndpointDlpAdaptiveScopes                   []string               `json:"EndpointDlpAdaptiveScopes,omitempty"`
	EndpointDlpAdaptiveScopesException          []string               `json:"EndpointDlpAdaptiveScopesException,omitempty"`
	EndpointDlpExtendedLocations                *string                `json:"EndpointDlpExtendedLocations,omitempty"`
	EnforcementPlanes                           []string               `json:"EnforcementPlanes,omitempty"`
	ExceptIfOneDriveSharedBy                    []string               `json:"ExceptIfOneDriveSharedBy,omitempty"`
	ExceptIfOneDriveSharedByMemberOf            []string               `json:"ExceptIfOneDriveSharedByMemberOf,omitempty"`
	ExchangeAdaptiveScopes                      []string               `json:"ExchangeAdaptiveScopes,omitempty"`
	ExchangeAdaptiveScopesException             []string               `json:"ExchangeAdaptiveScopesException,omitempty"`
	ExchangeSenderMemberOf                      []string               `json:"ExchangeSenderMemberOf,omitempty"`
	ExchangeSenderMemberOfException             []string               `json:"ExchangeSenderMemberOfException,omitempty"`
	Force                                       *bool                  `json:"Force,omitempty"`
	IsFromSmartInsights                         *bool                  `json:"IsFromSmartInsights,omitempty"`
	Locations                                   *string                `json:"Locations,omitempty"`
	Mode                                        *string                `json:"Mode,omitempty"`
	OneDriveAdaptiveScopes                      []string               `json:"OneDriveAdaptiveScopes,omitempty"`
	OneDriveAdaptiveScopesException             []string               `json:"OneDriveAdaptiveScopesException,omitempty"`
	OneDriveSharedBy                            []string               `json:"OneDriveSharedBy,omitempty"`
	OneDriveSharedByMemberOf                    []string               `json:"OneDriveSharedByMemberOf,omitempty"`
	PolicyRBACScopes                            []string               `json:"PolicyRBACScopes,omitempty"`
	PolicyTemplateInfo                          map[string]interface{} `json:"PolicyTemplateInfo,omitzero"`
	Priority                                    *int                   `json:"Priority,omitempty"`
	RemoveEndpointDlpLocation                   []string               `json:"RemoveEndpointDlpLocation,omitempty"`
	RemoveEndpointDlpLocationException          []string               `json:"RemoveEndpointDlpLocationException,omitempty"`
	RemoveExchangeLocation                      []string               `json:"RemoveExchangeLocation,omitempty"`
	RemoveOneDriveLocation                      []string               `json:"RemoveOneDriveLocation,omitempty"`
	RemoveOneDriveLocationException             []string               `json:"RemoveOneDriveLocationException,omitempty"`
	RemoveOnPremisesScannerDlpLocation          []string               `json:"RemoveOnPremisesScannerDlpLocation,omitempty"`
	RemoveOnPremisesScannerDlpLocationException []string               `json:"RemoveOnPremisesScannerDlpLocationException,omitempty"`
	RemovePowerBIDlpLocation                    []string               `json:"RemovePowerBIDlpLocation,omitempty"`
	RemovePowerBIDlpLocationException           []string               `json:"RemovePowerBIDlpLocationException,omitempty"`
	RemoveSharePointLocation                    []string               `json:"RemoveSharePointLocation,omitempty"`
	RemoveSharePointLocationException           []string               `json:"RemoveSharePointLocationException,omitempty"`
	RemoveTeamsLocation                         []string               `json:"RemoveTeamsLocation,omitempty"`
	RemoveTeamsLocationException                []string               `json:"RemoveTeamsLocationException,omitempty"`
	RemoveThirdPartyAppDlpLocation              []string               `json:"RemoveThirdPartyAppDlpLocation,omitempty"`
	RemoveThirdPartyAppDlpLocationException     []string               `json:"RemoveThirdPartyAppDlpLocationException,omitempty"`
	RetryDistribution                           *bool                  `json:"RetryDistribution,omitempty"`
	SharePointAdaptiveScopes                    []string               `json:"SharePointAdaptiveScopes,omitempty"`
	SharePointAdaptiveScopesException           []string               `json:"SharePointAdaptiveScopesException,omitempty"`
	StartSimulation                             *bool                  `json:"StartSimulation,omitempty"`
	TeamsAdaptiveScopes                         []string               `json:"TeamsAdaptiveScopes,omitempty"`
	TeamsAdaptiveScopesException                []string               `json:"TeamsAdaptiveScopesException,omitempty"`
}

type DlpCompliancePolicyRequestDeleteParameters struct {
	Identity string `json:"Identity"`
}

type DlpCompliancePolicyResponse struct {
	Mode                                  string   `json:"Mode"`
	DisplayName                           string   `json:"DisplayName"`
	Type                                  string   `json:"Type"`
	ExchangeLocation                      []string `json:"ExchangeLocation"`
	SharePointLocation                    []string `json:"SharePointLocation"`
	SharePointLocationException           []string `json:"SharePointLocationException"`
	OneDriveLocation                      []string `json:"OneDriveLocation"`
	OneDriveLocationException             []string `json:"OneDriveLocationException"`
	ExchangeOnPremisesLocation            []string `json:"ExchangeOnPremisesLocation"`
	SharePointOnPremisesLocation          []string `json:"SharePointOnPremisesLocation"`
	SharePointOnPremisesLocationException []string `json:"SharePointOnPremisesLocationException"`
	TeamsLocation                         []string `json:"TeamsLocation"`
	TeamsLocationException                []string `json:"TeamsLocationException"`
	EndpointDlpLocation                   []string `json:"EndpointDlpLocation"`
	EndpointDlpLocationException          []string `json:"EndpointDlpLocationException"`
	ThirdPartyAppDlpLocation              []string `json:"ThirdPartyAppDlpLocation"`
	ThirdPartyAppDlpLocationException     []string `json:"ThirdPartyAppDlpLocationException"`
	OnPremisesScannerDlpLocation          []string `json:"OnPremisesScannerDlpLocation"`
	OnPremisesScannerDlpLocationException []string `json:"OnPremisesScannerDlpLocationException"`
	PowerBIDlpLocation                    []string `json:"PowerBIDlpLocation"`
	PowerBIDlpLocationException           []string `json:"PowerBIDlpLocationException"`
	// Locations is a JSON string
	Locations                        string                  `json:"Locations"`
	LocationInclusions               []string                `json:"LocationInclusions"`
	LocationExclusions               []string                `json:"LocationExclusions"`
	EndpointDlpExtendedLocations     string                  `json:"EndpointDlpExtendedLocations"`
	ExchangeSender                   []string                `json:"ExchangeSender"`
	ExchangeSenderException          []string                `json:"ExchangeSenderException"`
	PolicyTemplateInfo               *map[string]interface{} `json:"PolicyTemplateInfo"`
	PolicyCategory                   string                  `json:"PolicyCategory"`
	MatchedItemsCount                *int                    `json:"MatchedItemsCount"`
	TotalItemsCount                  *int                    `json:"TotalItemsCount"`
	TopNLocationStatistics           *string                 `json:"TopNLocationStatistics"`
	WorkloadStatistics               *string                 `json:"WorkloadStatistics"`
	IsSimulationPolicy               bool                    `json:"IsSimulationPolicy"`
	SimulationStatus                 *string                 `json:"SimulationStatus"`
	AutoEnableAfter                  *string                 `json:"AutoEnableAfter"`
	IsFromSmartInsights              *bool                   `json:"IsFromSmartInsights"`
	IsColdDataSimulationPolicy       bool                    `json:"IsColdDataSimulationPolicy"`
	ExtendedProperties               *string                 `json:"ExtendedProperties"`
	Summary                          bool                    `json:"Summary"`
	EnforcementPlanes                *[]string               `json:"EnforcementPlanes"`
	LogicalWorkload                  *string                 `json:"LogicalWorkload"`
	OneDriveSharedBy                 []string                `json:"OneDriveSharedBy"`
	ExceptIfOneDriveSharedBy         []string                `json:"ExceptIfOneDriveSharedBy"`
	OneDriveSharedByMemberOf         []string                `json:"OneDriveSharedByMemberOf"`
	ExceptIfOneDriveSharedByMemberOf []string                `json:"ExceptIfOneDriveSharedByMemberOf"`
	// ExchangeSender item is a JSON string
	ExchangeSenderMemberOf              []string  `json:"ExchangeSenderMemberOf"`
	ExchangeSenderMemberOfException     []string  `json:"ExchangeSenderMemberOfException"`
	ExchangeAdaptiveScopes              *[]string `json:"ExchangeAdaptiveScopes"`
	ExchangeAdaptiveScopesException     *[]string `json:"ExchangeAdaptiveScopesException"`
	SharePointAdaptiveScopes            *[]string `json:"SharePointAdaptiveScopes"`
	SharePointAdaptiveScopesException   *[]string `json:"SharePointAdaptiveScopesException"`
	OneDriveAdaptiveScopes              *[]string `json:"OneDriveAdaptiveScopes"`
	OneDriveAdaptiveScopesException     *[]string `json:"OneDriveAdaptiveScopesException"`
	TeamsAdaptiveScopes                 *[]string `json:"TeamsAdaptiveScopes"`
	TeamsAdaptiveScopesException        *[]string `json:"TeamsAdaptiveScopesException"`
	EndpointDlpAdaptiveScopes           *[]string `json:"EndpointDlpAdaptiveScopes"`
	EndpointDlpAdaptiveScopesException  *[]string `json:"EndpointDlpAdaptiveScopesException"`
	ExpectedLocations                   int       `json:"ExpectedLocations"`
	CompletedLocations                  int       `json:"CompletedLocations"`
	FailedLocations                     int       `json:"FailedLocations"`
	ItemStatistics                      *string   `json:"ItemStatistics"`
	RuleMatchBlob                       *string   `json:"RuleMatchBlob"`
	ErrorMetadata                       *string   `json:"ErrorMetadata"`
	UserAdministrativeUnitMembershipMap *string   `json:"UserAdministrativeUnitMembershipMap"`
	ForceValidate                       bool      `json:"ForceValidate"`
	// PolicyRulesMetaData is a JSON string
	PolicyRulesMetaData   string `json:"PolicyRulesMetaData"`
	ReusableComponentType string `json:"ReusableComponentType"`
	// PolicyConstraints is a JSON string
	PolicyConstraints      string                 `json:"PolicyConstraints"`
	Workload               string                 `json:"Workload"`
	Priority               int                    `json:"Priority"`
	ObjectVersion          string                 `json:"ObjectVersion"`
	CreatedBy              string                 `json:"CreatedBy"`
	LastModifiedBy         string                 `json:"LastModifiedBy"`
	ReadOnly               bool                   `json:"ReadOnly"`
	ExternalIdentity       string                 `json:"ExternalIdentity"`
	Comment                string                 `json:"Comment"`
	Enabled                bool                   `json:"Enabled"`
	ModeMode               string                 `json:"Mode(Mode)"`
	DistributionStatus     string                 `json:"DistributionStatus"`
	DistributionSyncStatus string                 `json:"DistributionSyncStatus"`
	DistributionResults    *string                `json:"DistributionResults"`
	LastStatusUpdateTime   *types.MultiFormatTime `json:"LastStatusUpdateTime"`
	ModificationTimeUtc    types.MultiFormatTime  `json:"ModificationTimeUtc"`
	CreationTimeUtc        types.MultiFormatTime  `json:"CreationTimeUtc"`
	PolicyRBACScopes       []string               `json:"PolicyRBACScopes"`
	Identity               string                 `json:"Identity"`
	Id                     string                 `json:"Id"`
	IsValid                bool                   `json:"IsValid"`
	ExchangeVersion        string                 `json:"ExchangeVersion"`
	Name                   string                 `json:"Name"`
	DistinguishedName      string                 `json:"DistinguishedName"`
	ObjectCategory         *string                `json:"ObjectCategory"`
	ObjectClass            []string               `json:"ObjectClass"`
	WhenChanged            types.MultiFormatTime  `json:"WhenChanged"`
	WhenCreated            types.MultiFormatTime  `json:"WhenCreated"`
	WhenChangedUTC         types.MultiFormatTime  `json:"WhenChangedUTC"`
	WhenCreatedUTC         types.MultiFormatTime  `json:"WhenCreatedUTC"`
	ExchangeObjectId       string                 `json:"ExchangeObjectId"`
	OrganizationalUnitRoot string                 `json:"OrganizationalUnitRoot"`
	OrganizationId         string                 `json:"OrganizationId"`
	Guid                   string                 `json:"Guid"`
	OriginatingServer      string                 `json:"OriginatingServer"`
}

type DlpCompliancePolicyManager manager

func NewDlpCompliancePolicyManager(commandClient *command.Client) *DlpCompliancePolicyManager {
	return &DlpCompliancePolicyManager{
		commandClient: commandClient,
	}
}

func (m *DlpCompliancePolicyManager) List(ctx context.Context) ([]DlpCompliancePolicyResponse, error) {
	data := struct {
		Value []DlpCompliancePolicyResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[struct{}]{
		CmdletInput: command.RequestPayloadCmdletInput[struct{}]{
			CmdletName: "Get-DlpCompliancePolicy",
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list DLP compliance policies: %w", err)
	}

	return data.Value, nil
}

func (m *DlpCompliancePolicyManager) Read(ctx context.Context, params DlpCompliancePolicyRequestReadParameters) (*DlpCompliancePolicyResponse, error) {
	data := struct {
		Value []DlpCompliancePolicyResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpCompliancePolicyRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpCompliancePolicyRequestReadParameters]{
			CmdletName: "Get-DlpCompliancePolicy",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to read DLP compliance policy: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("DLP compliance policy not found")
	}

	return &data.Value[0], nil
}

func (m *DlpCompliancePolicyManager) Create(ctx context.Context, params DlpCompliancePolicyRequestCreateParameters) (*DlpCompliancePolicyResponse, error) {
	data := struct {
		Value []DlpCompliancePolicyResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpCompliancePolicyRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpCompliancePolicyRequestCreateParameters]{
			CmdletName: "New-DlpCompliancePolicy",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create DLP compliance policy: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no DLP compliance policy returned from create operation")
	}

	return &data.Value[0], nil
}

func (m *DlpCompliancePolicyManager) Update(ctx context.Context, params DlpCompliancePolicyRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpCompliancePolicyRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpCompliancePolicyRequestUpdateParameters]{
			CmdletName: "Set-DlpCompliancePolicy",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update DLP compliance policy: %w", err)
	}

	return nil
}

func (m *DlpCompliancePolicyManager) Delete(ctx context.Context, params DlpCompliancePolicyRequestDeleteParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpCompliancePolicyRequestDeleteParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpCompliancePolicyRequestDeleteParameters]{
			CmdletName: "Remove-DlpCompliancePolicy",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete DLP compliance policy: %w", err)
	}

	return nil
}
