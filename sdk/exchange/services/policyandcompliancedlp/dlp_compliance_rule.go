package policyandcompliancedlp

import (
	"context"
	"fmt"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
)

type DlpComplianceRuleRequestCreateParameters struct {
	Name                                         string                   `json:"Name"`
	Policy                                       string                   `json:"Policy"`
	AccessScope                                  *string                  `json:"AccessScope,omitempty"`
	ActivationDate                               *types.MultiFormatTime   `json:"ActivationDate,omitempty"`
	AddRecipients                                map[string]interface{}   `json:"AddRecipients,omitzero"`
	AdvancedRule                                 *string                  `json:"AdvancedRule,omitempty"`
	AlertProperties                              map[string]interface{}   `json:"AlertProperties,omitzero"`
	AnyOfRecipientAddressContainsWords           []string                 `json:"AnyOfRecipientAddressContainsWords,omitempty"`
	AnyOfRecipientAddressMatchesPatterns         []string                 `json:"AnyOfRecipientAddressMatchesPatterns,omitempty"`
	ApplyBrandingTemplate                        *string                  `json:"ApplyBrandingTemplate,omitempty"`
	ApplyHtmlDisclaimer                          map[string]interface{}   `json:"ApplyHtmlDisclaimer,omitzero"`
	AttachmentIsNotLabeled                       *bool                    `json:"AttachmentIsNotLabeled,omitempty"`
	BlockAccess                                  *bool                    `json:"BlockAccess,omitempty"`
	BlockAccessScope                             *string                  `json:"BlockAccessScope,omitempty"`
	Comment                                      *string                  `json:"Comment,omitempty"`
	ContentCharacterSetContainsWords             []string                 `json:"ContentCharacterSetContainsWords,omitempty"`
	ContentContainsSensitiveInformation          []map[string]interface{} `json:"ContentContainsSensitiveInformation,omitempty"`
	ContentExtensionMatchesWords                 []string                 `json:"ContentExtensionMatchesWords,omitempty"`
	ContentFileTypeMatches                       []string                 `json:"ContentFileTypeMatches,omitempty"`
	ContentIsNotLabeled                          *bool                    `json:"ContentIsNotLabeled,omitempty"`
	ContentIsShared                              *bool                    `json:"ContentIsShared,omitempty"`
	ContentPropertyContainsWords                 []string                 `json:"ContentPropertyContainsWords,omitempty"`
	Disabled                                     *bool                    `json:"Disabled,omitempty"`
	DocumentContainsWords                        []string                 `json:"DocumentContainsWords,omitempty"`
	DocumentCreatedBy                            []string                 `json:"DocumentCreatedBy,omitempty"`
	DocumentCreatedByMemberOf                    []string                 `json:"DocumentCreatedByMemberOf,omitempty"`
	DocumentIsPasswordProtected                  *bool                    `json:"DocumentIsPasswordProtected,omitempty"`
	DocumentIsUnsupported                        *bool                    `json:"DocumentIsUnsupported,omitempty"`
	DocumentMatchesPatterns                      []string                 `json:"DocumentMatchesPatterns,omitempty"`
	DocumentNameMatchesPatterns                  []string                 `json:"DocumentNameMatchesPatterns,omitempty"`
	DocumentNameMatchesWords                     []string                 `json:"DocumentNameMatchesWords,omitempty"`
	DocumentSizeOver                             *string                  `json:"DocumentSizeOver,omitempty"`
	DomainCountOver                              *uint32                  `json:"DomainCountOver,omitempty"`
	EncryptRMSTemplate                           *string                  `json:"EncryptRMSTemplate,omitempty"`
	EndpointDlpBrowserRestrictions               []map[string]interface{} `json:"EndpointDlpBrowserRestrictions,omitempty"`
	EndpointDlpRestrictions                      []map[string]interface{} `json:"EndpointDlpRestrictions,omitempty"`
	EnforcePortalAccess                          *bool                    `json:"EnforcePortalAccess,omitempty"`
	EvaluateRulePerComponent                     *bool                    `json:"EvaluateRulePerComponent,omitempty"`
	ExceptIfAccessScope                          *string                  `json:"ExceptIfAccessScope,omitempty"`
	ExceptIfAnyOfRecipientAddressContainsWords   []string                 `json:"ExceptIfAnyOfRecipientAddressContainsWords,omitempty"`
	ExceptIfAnyOfRecipientAddressMatchesPatterns []string                 `json:"ExceptIfAnyOfRecipientAddressMatchesPatterns,omitempty"`
	ExceptIfContentCharacterSetContainsWords     []string                 `json:"ExceptIfContentCharacterSetContainsWords,omitempty"`
	ExceptIfContentContainsSensitiveInformation  []map[string]interface{} `json:"ExceptIfContentContainsSensitiveInformation,omitempty"`
	ExceptIfContentExtensionMatchesWords         []string                 `json:"ExceptIfContentExtensionMatchesWords,omitempty"`
	ExceptIfContentFileTypeMatches               []string                 `json:"ExceptIfContentFileTypeMatches,omitempty"`
	ExceptIfContentIsShared                      *bool                    `json:"ExceptIfContentIsShared,omitempty"`
	ExceptIfContentPropertyContainsWords         []string                 `json:"ExceptIfContentPropertyContainsWords,omitempty"`
	ExceptIfDocumentContainsWords                []string                 `json:"ExceptIfDocumentContainsWords,omitempty"`
	ExceptIfDocumentCreatedBy                    []string                 `json:"ExceptIfDocumentCreatedBy,omitempty"`
	ExceptIfDocumentCreatedByMemberOf            []string                 `json:"ExceptIfDocumentCreatedByMemberOf,omitempty"`
	ExceptIfDocumentIsPasswordProtected          *bool                    `json:"ExceptIfDocumentIsPasswordProtected,omitempty"`
	ExceptIfDocumentIsUnsupported                *bool                    `json:"ExceptIfDocumentIsUnsupported,omitempty"`
	ExceptIfDocumentMatchesPatterns              []string                 `json:"ExceptIfDocumentMatchesPatterns,omitempty"`
	ExceptIfDocumentNameMatchesPatterns          []string                 `json:"ExceptIfDocumentNameMatchesPatterns,omitempty"`
	ExceptIfDocumentNameMatchesWords             []string                 `json:"ExceptIfDocumentNameMatchesWords,omitempty"`
	ExceptIfDocumentSizeOver                     map[string]interface{}   `json:"ExceptIfDocumentSizeOver,omitzero"`
	ExceptIfFrom                                 []string                 `json:"ExceptIfFrom,omitempty"`
	ExceptIfFromAddressContainsWords             []string                 `json:"ExceptIfFromAddressContainsWords,omitempty"`
	ExceptIfFromAddressMatchesPatterns           []string                 `json:"ExceptIfFromAddressMatchesPatterns,omitempty"`
	ExceptIfFromMemberOf                         []string                 `json:"ExceptIfFromMemberOf,omitempty"`
	ExceptIfFromScope                            *string                  `json:"ExceptIfFromScope,omitempty"`
	ExceptIfHasSenderOverride                    *bool                    `json:"ExceptIfHasSenderOverride,omitempty"`
	ExceptIfHeaderContainsWords                  []string                 `json:"ExceptIfHeaderContainsWords,omitempty"`
	ExceptIfHeaderMatchesPatterns                []string                 `json:"ExceptIfHeaderMatchesPatterns,omitempty"`
	ExceptIfMessageSizeOver                      *string                  `json:"ExceptIfMessageSizeOver,omitempty"`
	ExceptIfMessageTypeMatches                   *string                  `json:"ExceptIfMessageTypeMatches,omitempty"`
	ExceptIfProcessingLimitExceeded              *bool                    `json:"ExceptIfProcessingLimitExceeded,omitempty"`
	ExceptIfRecipientADAttributeContainsWords    []string                 `json:"ExceptIfRecipientADAttributeContainsWords,omitempty"`
	ExceptIfRecipientADAttributeMatchesPatterns  []string                 `json:"ExceptIfRecipientADAttributeMatchesPatterns,omitempty"`
	ExceptIfRecipientDomainIs                    []string                 `json:"ExceptIfRecipientDomainIs,omitempty"`
	ExceptIfSenderADAttributeContainsWords       []string                 `json:"ExceptIfSenderADAttributeContainsWords,omitempty"`
	ExceptIfSenderADAttributeMatchesPatterns     []string                 `json:"ExceptIfSenderADAttributeMatchesPatterns,omitempty"`
	ExceptIfSenderDomainIs                       []string                 `json:"ExceptIfSenderDomainIs,omitempty"`
	ExceptIfSenderIPRanges                       []string                 `json:"ExceptIfSenderIPRanges,omitempty"`
	ExceptIfSentTo                               []string                 `json:"ExceptIfSentTo,omitempty"`
	ExceptIfSentToMemberOf                       []string                 `json:"ExceptIfSentToMemberOf,omitempty"`
	ExceptIfSubjectContainsWords                 []string                 `json:"ExceptIfSubjectContainsWords,omitempty"`
	ExceptIfSubjectMatchesPatterns               []string                 `json:"ExceptIfSubjectMatchesPatterns,omitempty"`
	ExceptIfSubjectOrBodyContainsWords           []string                 `json:"ExceptIfSubjectOrBodyContainsWords,omitempty"`
	ExceptIfSubjectOrBodyMatchesPatterns         []string                 `json:"ExceptIfSubjectOrBodyMatchesPatterns,omitempty"`
	ExceptIfUnscannableDocumentExtensionIs       []string                 `json:"ExceptIfUnscannableDocumentExtensionIs,omitempty"`
	ExceptIfWithImportance                       *string                  `json:"ExceptIfWithImportance,omitempty"`
	ExpiryDate                                   *types.MultiFormatTime   `json:"ExpiryDate,omitempty"`
	From                                         []string                 `json:"From,omitempty"`
	FromAddressContainsWords                     []string                 `json:"FromAddressContainsWords,omitempty"`
	FromAddressMatchesPatterns                   []string                 `json:"FromAddressMatchesPatterns,omitempty"`
	FromMemberOf                                 []string                 `json:"FromMemberOf,omitempty"`
	FromScope                                    *string                  `json:"FromScope,omitempty"`
	GenerateAlert                                []string                 `json:"GenerateAlert,omitempty"`
	GenerateIncidentReport                       []string                 `json:"GenerateIncidentReport,omitempty"`
	HasSenderOverride                            *bool                    `json:"HasSenderOverride,omitempty"`
	HeaderContainsWords                          []string                 `json:"HeaderContainsWords,omitempty"`
	HeaderMatchesPatterns                        []string                 `json:"HeaderMatchesPatterns,omitempty"`
	ImmutableId                                  *string                  `json:"ImmutableId,omitempty"`
	IncidentReportContent                        []string                 `json:"IncidentReportContent,omitempty"`
	MessageIsNotLabeled                          *bool                    `json:"MessageIsNotLabeled,omitempty"`
	MessageSizeOver                              *string                  `json:"MessageSizeOver,omitempty"`
	MessageTypeMatches                           *string                  `json:"MessageTypeMatches,omitempty"`
	MipRestrictAccess                            []map[string]interface{} `json:"MipRestrictAccess,omitempty"`
	Moderate                                     map[string]interface{}   `json:"Moderate,omitzero"`
	ModifySubject                                map[string]interface{}   `json:"ModifySubject,omitzero"`
	NonBifurcatingAccessScope                    *string                  `json:"NonBifurcatingAccessScope,omitempty"`
	NotifyAllowOverride                          []string                 `json:"NotifyAllowOverride,omitempty"`
	NotifyEmailCustomSenderDisplayName           *string                  `json:"NotifyEmailCustomSenderDisplayName,omitempty"`
	NotifyEmailCustomSubject                     *string                  `json:"NotifyEmailCustomSubject,omitempty"`
	NotifyEmailCustomText                        *string                  `json:"NotifyEmailCustomText,omitempty"`
	NotifyEmailExchangeIncludeAttachment         *bool                    `json:"NotifyEmailExchangeIncludeAttachment,omitempty"`
	NotifyEmailOnedriveRemediationActions        *string                  `json:"NotifyEmailOnedriveRemediationActions,omitempty"`
	NotifyEndpointUser                           map[string]interface{}   `json:"NotifyEndpointUser,omitzero"`
	NotifyOverrideRequirements                   *string                  `json:"NotifyOverrideRequirements,omitempty"`
	NotifyPolicyTipCustomDialog                  *string                  `json:"NotifyPolicyTipCustomDialog,omitempty"`
	NotifyPolicyTipCustomText                    *string                  `json:"NotifyPolicyTipCustomText,omitempty"`
	NotifyPolicyTipCustomTextTranslations        []string                 `json:"NotifyPolicyTipCustomTextTranslations,omitempty"`
	NotifyPolicyTipDisplayOption                 *string                  `json:"NotifyPolicyTipDisplayOption,omitempty"`
	NotifyPolicyTipUrl                           *string                  `json:"NotifyPolicyTipUrl,omitempty"`
	NotifyUser                                   []string                 `json:"NotifyUser,omitempty"`
	NotifyUserType                               *string                  `json:"NotifyUserType,omitempty"`
	OnPremisesScannerDlpRestrictions             []map[string]interface{} `json:"OnPremisesScannerDlpRestrictions,omitempty"`
	PrependSubject                               *string                  `json:"PrependSubject,omitempty"`
	Priority                                     *int32                   `json:"Priority,omitempty"`
	ProcessingLimitExceeded                      *bool                    `json:"ProcessingLimitExceeded,omitempty"`
	Quarantine                                   *bool                    `json:"Quarantine,omitempty"`
	RecipientADAttributeContainsWords            []string                 `json:"RecipientADAttributeContainsWords,omitempty"`
	RecipientADAttributeMatchesPatterns          []string                 `json:"RecipientADAttributeMatchesPatterns,omitempty"`
	RecipientCountOver                           *uint32                  `json:"RecipientCountOver,omitempty"`
	RecipientDomainIs                            []string                 `json:"RecipientDomainIs,omitempty"`
	RedirectMessageTo                            []string                 `json:"RedirectMessageTo,omitempty"`
	RemoveHeader                                 []string                 `json:"RemoveHeader,omitempty"`
	RemoveRMSTemplate                            *bool                    `json:"RemoveRMSTemplate,omitempty"`
	ReportSeverityLevel                          *string                  `json:"ReportSeverityLevel,omitempty"`
	RestrictAccess                               []map[string]interface{} `json:"RestrictAccess,omitempty"`
	RestrictBrowserAccess                        *bool                    `json:"RestrictBrowserAccess,omitempty"`
	RuleErrorAction                              *string                  `json:"RuleErrorAction,omitempty"`
	SenderADAttributeContainsWords               []string                 `json:"SenderADAttributeContainsWords,omitempty"`
	SenderADAttributeMatchesPatterns             []string                 `json:"SenderADAttributeMatchesPatterns,omitempty"`
	SenderAddressLocation                        *string                  `json:"SenderAddressLocation,omitempty"`
	SenderDomainIs                               []string                 `json:"SenderDomainIs,omitempty"`
	SenderIPRanges                               []string                 `json:"SenderIPRanges,omitempty"`
	SentTo                                       []string                 `json:"SentTo,omitempty"`
	SentToMemberOf                               []string                 `json:"SentToMemberOf,omitempty"`
	SetHeader                                    []string                 `json:"SetHeader,omitempty"`
	SharedByIRMUserRisk                          []string                 `json:"SharedByIRMUserRisk,omitempty"`
	StopPolicyProcessing                         *bool                    `json:"StopPolicyProcessing,omitempty"`
	SubjectContainsWords                         []string                 `json:"SubjectContainsWords,omitempty"`
	SubjectMatchesPatterns                       []string                 `json:"SubjectMatchesPatterns,omitempty"`
	SubjectOrBodyContainsWords                   []string                 `json:"SubjectOrBodyContainsWords,omitempty"`
	SubjectOrBodyMatchesPatterns                 []string                 `json:"SubjectOrBodyMatchesPatterns,omitempty"`
	ThirdPartyAppDlpRestrictions                 []map[string]interface{} `json:"ThirdPartyAppDlpRestrictions,omitempty"`
	TriggerPowerAutomateFlow                     *string                  `json:"TriggerPowerAutomateFlow,omitempty"`
	UnscannableDocumentExtensionIs               []string                 `json:"UnscannableDocumentExtensionIs,omitempty"`
	ValidateRule                                 *bool                    `json:"ValidateRule,omitempty"`
	WithImportance                               *string                  `json:"WithImportance,omitempty"`
}

type DlpComplianceRuleRequestReadParameters struct {
	Identity string `json:"Identity"`
}

type DlpComplianceRuleRequestUpdateParameters struct {
	Identity                                     string                   `json:"Identity"`
	AccessScope                                  *string                  `json:"AccessScope,omitempty"`
	ActivationDate                               *types.MultiFormatTime   `json:"ActivationDate,omitempty"`
	AddRecipients                                map[string]interface{}   `json:"AddRecipients,omitzero"`
	AdvancedRule                                 *string                  `json:"AdvancedRule,omitempty"`
	AlertProperties                              map[string]interface{}   `json:"AlertProperties,omitzero"`
	AnyOfRecipientAddressContainsWords           []string                 `json:"AnyOfRecipientAddressContainsWords,omitempty"`
	AnyOfRecipientAddressMatchesPatterns         []string                 `json:"AnyOfRecipientAddressMatchesPatterns,omitempty"`
	ApplyBrandingTemplate                        *string                  `json:"ApplyBrandingTemplate,omitempty"`
	ApplyHtmlDisclaimer                          map[string]interface{}   `json:"ApplyHtmlDisclaimer,omitzero"`
	AttachmentIsNotLabeled                       *bool                    `json:"AttachmentIsNotLabeled,omitempty"`
	BlockAccess                                  *bool                    `json:"BlockAccess,omitempty"`
	BlockAccessScope                             *string                  `json:"BlockAccessScope,omitempty"`
	Comment                                      *string                  `json:"Comment,omitempty"`
	ContentCharacterSetContainsWords             []string                 `json:"ContentCharacterSetContainsWords,omitempty"`
	ContentContainsSensitiveInformation          []map[string]interface{} `json:"ContentContainsSensitiveInformation,omitempty"`
	ContentExtensionMatchesWords                 []string                 `json:"ContentExtensionMatchesWords,omitempty"`
	ContentFileTypeMatches                       []string                 `json:"ContentFileTypeMatches,omitempty"`
	ContentIsNotLabeled                          *bool                    `json:"ContentIsNotLabeled,omitempty"`
	ContentIsShared                              *bool                    `json:"ContentIsShared,omitempty"`
	ContentPropertyContainsWords                 []string                 `json:"ContentPropertyContainsWords,omitempty"`
	Disabled                                     *bool                    `json:"Disabled,omitempty"`
	DocumentContainsWords                        []string                 `json:"DocumentContainsWords,omitempty"`
	DocumentCreatedBy                            []string                 `json:"DocumentCreatedBy,omitempty"`
	DocumentCreatedByMemberOf                    []string                 `json:"DocumentCreatedByMemberOf,omitempty"`
	DocumentIsPasswordProtected                  *bool                    `json:"DocumentIsPasswordProtected,omitempty"`
	DocumentIsUnsupported                        *bool                    `json:"DocumentIsUnsupported,omitempty"`
	DocumentMatchesPatterns                      []string                 `json:"DocumentMatchesPatterns,omitempty"`
	DocumentNameMatchesPatterns                  []string                 `json:"DocumentNameMatchesPatterns,omitempty"`
	DocumentNameMatchesWords                     []string                 `json:"DocumentNameMatchesWords,omitempty"`
	DocumentSizeOver                             *string                  `json:"DocumentSizeOver,omitempty"`
	DomainCountOver                              *uint32                  `json:"DomainCountOver,omitempty"`
	EncryptRMSTemplate                           *string                  `json:"EncryptRMSTemplate,omitempty"`
	EndpointDlpBrowserRestrictions               []map[string]interface{} `json:"EndpointDlpBrowserRestrictions,omitempty"`
	EndpointDlpRestrictions                      []map[string]interface{} `json:"EndpointDlpRestrictions,omitempty"`
	EnforcePortalAccess                          *bool                    `json:"EnforcePortalAccess,omitempty"`
	EvaluateRulePerComponent                     *bool                    `json:"EvaluateRulePerComponent,omitempty"`
	ExceptIfAccessScope                          *string                  `json:"ExceptIfAccessScope,omitempty"`
	ExceptIfAnyOfRecipientAddressContainsWords   []string                 `json:"ExceptIfAnyOfRecipientAddressContainsWords,omitempty"`
	ExceptIfAnyOfRecipientAddressMatchesPatterns []string                 `json:"ExceptIfAnyOfRecipientAddressMatchesPatterns,omitempty"`
	ExceptIfContentCharacterSetContainsWords     []string                 `json:"ExceptIfContentCharacterSetContainsWords,omitempty"`
	ExceptIfContentContainsSensitiveInformation  []map[string]interface{} `json:"ExceptIfContentContainsSensitiveInformation,omitempty"`
	ExceptIfContentExtensionMatchesWords         []string                 `json:"ExceptIfContentExtensionMatchesWords,omitempty"`
	ExceptIfContentFileTypeMatches               []string                 `json:"ExceptIfContentFileTypeMatches,omitempty"`
	ExceptIfContentIsShared                      *bool                    `json:"ExceptIfContentIsShared,omitempty"`
	ExceptIfContentPropertyContainsWords         []string                 `json:"ExceptIfContentPropertyContainsWords,omitempty"`
	ExceptIfDocumentContainsWords                []string                 `json:"ExceptIfDocumentContainsWords,omitempty"`
	ExceptIfDocumentCreatedBy                    []string                 `json:"ExceptIfDocumentCreatedBy,omitempty"`
	ExceptIfDocumentCreatedByMemberOf            []string                 `json:"ExceptIfDocumentCreatedByMemberOf,omitempty"`
	ExceptIfDocumentIsPasswordProtected          *bool                    `json:"ExceptIfDocumentIsPasswordProtected,omitempty"`
	ExceptIfDocumentIsUnsupported                *bool                    `json:"ExceptIfDocumentIsUnsupported,omitempty"`
	ExceptIfDocumentMatchesPatterns              []string                 `json:"ExceptIfDocumentMatchesPatterns,omitempty"`
	ExceptIfDocumentNameMatchesPatterns          []string                 `json:"ExceptIfDocumentNameMatchesPatterns,omitempty"`
	ExceptIfDocumentNameMatchesWords             []string                 `json:"ExceptIfDocumentNameMatchesWords,omitempty"`
	ExceptIfDocumentSizeOver                     map[string]interface{}   `json:"ExceptIfDocumentSizeOver,omitzero"`
	ExceptIfFrom                                 []string                 `json:"ExceptIfFrom,omitempty"`
	ExceptIfFromAddressContainsWords             []string                 `json:"ExceptIfFromAddressContainsWords,omitempty"`
	ExceptIfFromAddressMatchesPatterns           []string                 `json:"ExceptIfFromAddressMatchesPatterns,omitempty"`
	ExceptIfFromMemberOf                         []string                 `json:"ExceptIfFromMemberOf,omitempty"`
	ExceptIfFromScope                            *string                  `json:"ExceptIfFromScope,omitempty"`
	ExceptIfHasSenderOverride                    *bool                    `json:"ExceptIfHasSenderOverride,omitempty"`
	ExceptIfHeaderContainsWords                  []string                 `json:"ExceptIfHeaderContainsWords,omitempty"`
	ExceptIfHeaderMatchesPatterns                []string                 `json:"ExceptIfHeaderMatchesPatterns,omitempty"`
	ExceptIfMessageSizeOver                      *string                  `json:"ExceptIfMessageSizeOver,omitempty"`
	ExceptIfMessageTypeMatches                   *string                  `json:"ExceptIfMessageTypeMatches,omitempty"`
	ExceptIfProcessingLimitExceeded              *bool                    `json:"ExceptIfProcessingLimitExceeded,omitempty"`
	ExceptIfRecipientADAttributeContainsWords    []string                 `json:"ExceptIfRecipientADAttributeContainsWords,omitempty"`
	ExceptIfRecipientADAttributeMatchesPatterns  []string                 `json:"ExceptIfRecipientADAttributeMatchesPatterns,omitempty"`
	ExceptIfRecipientDomainIs                    []string                 `json:"ExceptIfRecipientDomainIs,omitempty"`
	ExceptIfSenderADAttributeContainsWords       []string                 `json:"ExceptIfSenderADAttributeContainsWords,omitempty"`
	ExceptIfSenderADAttributeMatchesPatterns     []string                 `json:"ExceptIfSenderADAttributeMatchesPatterns,omitempty"`
	ExceptIfSenderDomainIs                       []string                 `json:"ExceptIfSenderDomainIs,omitempty"`
	ExceptIfSenderIPRanges                       []string                 `json:"ExceptIfSenderIPRanges,omitempty"`
	ExceptIfSentTo                               []string                 `json:"ExceptIfSentTo,omitempty"`
	ExceptIfSentToMemberOf                       []string                 `json:"ExceptIfSentToMemberOf,omitempty"`
	ExceptIfSubjectContainsWords                 []string                 `json:"ExceptIfSubjectContainsWords,omitempty"`
	ExceptIfSubjectMatchesPatterns               []string                 `json:"ExceptIfSubjectMatchesPatterns,omitempty"`
	ExceptIfSubjectOrBodyContainsWords           []string                 `json:"ExceptIfSubjectOrBodyContainsWords,omitempty"`
	ExceptIfSubjectOrBodyMatchesPatterns         []string                 `json:"ExceptIfSubjectOrBodyMatchesPatterns,omitempty"`
	ExceptIfUnscannableDocumentExtensionIs       []string                 `json:"ExceptIfUnscannableDocumentExtensionIs,omitempty"`
	ExceptIfWithImportance                       *string                  `json:"ExceptIfWithImportance,omitempty"`
	ExpiryDate                                   *types.MultiFormatTime   `json:"ExpiryDate,omitempty"`
	From                                         []string                 `json:"From,omitempty"`
	FromAddressContainsWords                     []string                 `json:"FromAddressContainsWords,omitempty"`
	FromAddressMatchesPatterns                   []string                 `json:"FromAddressMatchesPatterns,omitempty"`
	FromMemberOf                                 []string                 `json:"FromMemberOf,omitempty"`
	FromScope                                    *string                  `json:"FromScope,omitempty"`
	GenerateAlert                                []string                 `json:"GenerateAlert,omitempty"`
	GenerateIncidentReport                       []string                 `json:"GenerateIncidentReport,omitempty"`
	HasSenderOverride                            *bool                    `json:"HasSenderOverride,omitempty"`
	HeaderContainsWords                          []string                 `json:"HeaderContainsWords,omitempty"`
	HeaderMatchesPatterns                        []string                 `json:"HeaderMatchesPatterns,omitempty"`
	ImmutableId                                  *string                  `json:"ImmutableId,omitempty"`
	IncidentReportContent                        []string                 `json:"IncidentReportContent,omitempty"`
	MessageIsNotLabeled                          *bool                    `json:"MessageIsNotLabeled,omitempty"`
	MessageSizeOver                              *string                  `json:"MessageSizeOver,omitempty"`
	MessageTypeMatches                           *string                  `json:"MessageTypeMatches,omitempty"`
	MipRestrictAccess                            []map[string]interface{} `json:"MipRestrictAccess,omitempty"`
	Moderate                                     map[string]interface{}   `json:"Moderate,omitzero"`
	ModifySubject                                map[string]interface{}   `json:"ModifySubject,omitzero"`
	NonBifurcatingAccessScope                    *string                  `json:"NonBifurcatingAccessScope,omitempty"`
	NotifyAllowOverride                          []string                 `json:"NotifyAllowOverride,omitempty"`
	NotifyEmailCustomSenderDisplayName           *string                  `json:"NotifyEmailCustomSenderDisplayName,omitempty"`
	NotifyEmailCustomSubject                     *string                  `json:"NotifyEmailCustomSubject,omitempty"`
	NotifyEmailCustomText                        *string                  `json:"NotifyEmailCustomText,omitempty"`
	NotifyEmailExchangeIncludeAttachment         *bool                    `json:"NotifyEmailExchangeIncludeAttachment,omitempty"`
	NotifyEmailOnedriveRemediationActions        *string                  `json:"NotifyEmailOnedriveRemediationActions,omitempty"`
	NotifyEndpointUser                           map[string]interface{}   `json:"NotifyEndpointUser,omitzero"`
	NotifyOverrideRequirements                   *string                  `json:"NotifyOverrideRequirements,omitempty"`
	NotifyPolicyTipCustomText                    *string                  `json:"NotifyPolicyTipCustomText,omitempty"`
	NotifyPolicyTipCustomTextTranslations        []string                 `json:"NotifyPolicyTipCustomTextTranslations,omitempty"`
	NotifyPolicyTipDisplayOption                 *string                  `json:"NotifyPolicyTipDisplayOption,omitempty"`
	NotifyPolicyTipUrl                           *string                  `json:"NotifyPolicyTipUrl,omitempty"`
	NotifyPolicyTipCustomDialog                  *string                  `json:"NotifyPolicyTipCustomDialog,omitempty"`
	NotifyUser                                   []string                 `json:"NotifyUser,omitempty"`
	NotifyUserType                               *string                  `json:"NotifyUserType,omitempty"`
	OnPremisesScannerDlpRestrictions             []map[string]interface{} `json:"OnPremisesScannerDlpRestrictions,omitempty"`
	PrependSubject                               *string                  `json:"PrependSubject,omitempty"`
	Priority                                     *int32                   `json:"Priority,omitempty"`
	ProcessingLimitExceeded                      *bool                    `json:"ProcessingLimitExceeded,omitempty"`
	Quarantine                                   *bool                    `json:"Quarantine,omitempty"`
	RecipientADAttributeContainsWords            []string                 `json:"RecipientADAttributeContainsWords,omitempty"`
	RecipientADAttributeMatchesPatterns          []string                 `json:"RecipientADAttributeMatchesPatterns,omitempty"`
	RecipientCountOver                           *uint32                  `json:"RecipientCountOver,omitempty"`
	RecipientDomainIs                            []string                 `json:"RecipientDomainIs,omitempty"`
	RedirectMessageTo                            []string                 `json:"RedirectMessageTo,omitempty"`
	RemoveHeader                                 []string                 `json:"RemoveHeader,omitempty"`
	RemoveRMSTemplate                            *bool                    `json:"RemoveRMSTemplate,omitempty"`
	ReportSeverityLevel                          *string                  `json:"ReportSeverityLevel,omitempty"`
	RestrictAccess                               []map[string]interface{} `json:"RestrictAccess,omitempty"`
	RestrictBrowserAccess                        *bool                    `json:"RestrictBrowserAccess,omitempty"`
	RuleErrorAction                              *string                  `json:"RuleErrorAction,omitempty"`
	SenderADAttributeContainsWords               []string                 `json:"SenderADAttributeContainsWords,omitempty"`
	SenderADAttributeMatchesPatterns             []string                 `json:"SenderADAttributeMatchesPatterns,omitempty"`
	SenderAddressLocation                        *string                  `json:"SenderAddressLocation,omitempty"`
	SenderDomainIs                               []string                 `json:"SenderDomainIs,omitempty"`
	SenderIPRanges                               []string                 `json:"SenderIPRanges,omitempty"`
	SentTo                                       []string                 `json:"SentTo,omitempty"`
	SentToMemberOf                               []string                 `json:"SentToMemberOf,omitempty"`
	SetHeader                                    []string                 `json:"SetHeader,omitempty"`
	SharedByIRMUserRisk                          []string                 `json:"SharedByIRMUserRisk,omitempty"`
	StopPolicyProcessing                         *bool                    `json:"StopPolicyProcessing,omitempty"`
	SubjectContainsWords                         []string                 `json:"SubjectContainsWords,omitempty"`
	SubjectMatchesPatterns                       []string                 `json:"SubjectMatchesPatterns,omitempty"`
	SubjectOrBodyContainsWords                   []string                 `json:"SubjectOrBodyContainsWords,omitempty"`
	SubjectOrBodyMatchesPatterns                 []string                 `json:"SubjectOrBodyMatchesPatterns,omitempty"`
	ThirdPartyAppDlpRestrictions                 []map[string]interface{} `json:"ThirdPartyAppDlpRestrictions,omitempty"`
	TriggerPowerAutomateFlow                     *string                  `json:"TriggerPowerAutomateFlow,omitempty"`
	UnscannableDocumentExtensionIs               []string                 `json:"UnscannableDocumentExtensionIs,omitempty"`
	ValidateRule                                 *bool                    `json:"ValidateRule,omitempty"`
	WithImportance                               *string                  `json:"WithImportance,omitempty"`
}

type DlpComplianceRuleRequestDeleteParameters struct {
	Identity string `json:"Identity"`
}

type DlpComplianceRuleResponse struct {
	SubjectContainsWords                         []string                  `json:"SubjectContainsWords"`
	ExceptIfSubjectContainsWords                 []string                  `json:"ExceptIfSubjectContainsWords"`
	SubjectOrBodyMatchesPatterns                 []string                  `json:"SubjectOrBodyMatchesPatterns"`
	ExceptIfSubjectOrBodyMatchesPatterns         []string                  `json:"ExceptIfSubjectOrBodyMatchesPatterns"`
	SubjectOrBodyContainsWords                   []string                  `json:"SubjectOrBodyContainsWords"`
	ExceptIfSubjectOrBodyContainsWords           []string                  `json:"ExceptIfSubjectOrBodyContainsWords"`
	DocumentMatchesPatterns                      []string                  `json:"DocumentMatchesPatterns"`
	ExceptIfDocumentMatchesPatterns              []string                  `json:"ExceptIfDocumentMatchesPatterns"`
	DocumentContainsWords                        []string                  `json:"DocumentContainsWords"`
	ExceptIfDocumentContainsWords                []string                  `json:"ExceptIfDocumentContainsWords"`
	SenderADAttributeMatchesPatterns             *[]string                 `json:"SenderADAttributeMatchesPatterns"`
	ExceptIfSenderADAttributeMatchesPatterns     *[]string                 `json:"ExceptIfSenderADAttributeMatchesPatterns"`
	SenderADAttributeContainsWords               *[]string                 `json:"SenderADAttributeContainsWords"`
	ExceptIfSenderADAttributeContainsWords       *[]string                 `json:"ExceptIfSenderADAttributeContainsWords"`
	RecipientADAttributeMatchesPatterns          *[]string                 `json:"RecipientADAttributeMatchesPatterns"`
	ExceptIfRecipientADAttributeMatchesPatterns  *[]string                 `json:"ExceptIfRecipientADAttributeMatchesPatterns"`
	RecipientADAttributeContainsWords            *[]string                 `json:"RecipientADAttributeContainsWords"`
	ExceptIfRecipientADAttributeContainsWords    *[]string                 `json:"ExceptIfRecipientADAttributeContainsWords"`
	ContentCharacterSetContainsWords             []string                  `json:"ContentCharacterSetContainsWords"`
	ExceptIfContentCharacterSetContainsWords     []string                  `json:"ExceptIfContentCharacterSetContainsWords"`
	DocumentNameMatchesPatterns                  []string                  `json:"DocumentNameMatchesPatterns"`
	ExceptIfDocumentNameMatchesPatterns          []string                  `json:"ExceptIfDocumentNameMatchesPatterns"`
	MessageSizeOver                              string                    `json:"MessageSizeOver"`
	ExceptIfMessageSizeOver                      string                    `json:"ExceptIfMessageSizeOver"`
	AttachmentCountOver                          *uint32                   `json:"AttachmentCountOver"`
	MessageTypeMatches                           *string                   `json:"MessageTypeMatches"`
	ExceptIfMessageTypeMatches                   *string                   `json:"ExceptIfMessageTypeMatches"`
	UnscannableDocumentExtensionIs               []string                  `json:"UnscannableDocumentExtensionIs"`
	ExceptIfUnscannableDocumentExtensionIs       []string                  `json:"ExceptIfUnscannableDocumentExtensionIs"`
	HeaderContainsWords                          *[]string                 `json:"HeaderContainsWords"`
	ExceptIfHeaderContainsWords                  *[]string                 `json:"ExceptIfHeaderContainsWords"`
	HeaderContainsTokens                         *[]string                 `json:"HeaderContainsTokens"`
	ExceptIfHeaderContainsTokens                 *[]string                 `json:"ExceptIfHeaderContainsTokens"`
	DeviceManagementType                         *string                   `json:"DeviceManagementType"`
	ExceptIfDeviceManagementType                 *string                   `json:"ExceptIfDeviceManagementType"`
	AccessedBy                                   []string                  `json:"AccessedBy"`
	ExceptIfAccessedBy                           []string                  `json:"ExceptIfAccessedBy"`
	AccessedByMemberOf                           []string                  `json:"AccessedByMemberOf"`
	ExceptIfAccessedByMemberOf                   []string                  `json:"ExceptIfAccessedByMemberOf"`
	BlockAccess                                  bool                      `json:"BlockAccess"`
	BlockAccessScope                             *string                   `json:"BlockAccessScope"`
	EncryptRMSTemplate                           *string                   `json:"EncryptRMSTemplate"`
	EnforcePortalAccess                          bool                      `json:"EnforcePortalAccess"`
	ApplyBrandingTemplate                        string                    `json:"ApplyBrandingTemplate"`
	RemoveRMSTemplate                            bool                      `json:"RemoveRMSTemplate"`
	EndpointDlpBrowserRestrictions               []map[string]interface{}  `json:"EndpointDlpBrowserRestrictions"`
	ThirdPartyAppDlpRestrictions                 []map[string]interface{}  `json:"ThirdPartyAppDlpRestrictions"`
	OnPremisesScannerDlpRestrictions             []map[string]interface{}  `json:"OnPremisesScannerDlpRestrictions"`
	PowerBIDlpRestrictions                       []map[string]interface{}  `json:"PowerBIDlpRestrictions"`
	GenerateAlert                                []string                  `json:"GenerateAlert"`
	GenerateIncidentReport                       []string                  `json:"GenerateIncidentReport"`
	IncidentReportContent                        *[]string                 `json:"IncidentReportContent"`
	NotifyUser                                   []string                  `json:"NotifyUser"`
	NotifyAllowOverride                          *[]string                 `json:"NotifyAllowOverride"`
	NotifyEmailCustomText                        string                    `json:"NotifyEmailCustomText"`
	NotifyEmailCustomSubject                     string                    `json:"NotifyEmailCustomSubject"`
	NotifyEmailCustomSenderDisplayName           string                    `json:"NotifyEmailCustomSenderDisplayName"`
	NotifyEmailExchangeIncludeAttachment         bool                      `json:"NotifyEmailExchangeIncludeAttachment"`
	NotifyEmailOnedriveRemediationActions        *string                   `json:"NotifyEmailOnedriveRemediationActions"`
	NotifyJustificationCustomText                string                    `json:"NotifyJustificationCustomText"`
	NotifyJustificationCustomTextTranslations    []string                  `json:"NotifyJustificationCustomTextTranslations"`
	NotifyPolicyTipCustomText                    string                    `json:"NotifyPolicyTipCustomText"`
	NotifyUserType                               *string                   `json:"NotifyUserType"`
	NotifyPolicyTipCustomTextTranslations        []string                  `json:"NotifyPolicyTipCustomTextTranslations"`
	NotifyOverrideRequirements                   *string                   `json:"NotifyOverrideRequirements"`
	NotifyPolicyTipDisplayOption                 *string                   `json:"NotifyPolicyTipDisplayOption"`
	NotifyPolicyTipUrl                           string                    `json:"NotifyPolicyTipUrl"`
	NotifyPolicyTipCustomDialog                  string                    `json:"NotifyPolicyTipCustomDialog"`
	NotifyEndpointUser                           map[string]interface{}    `json:"NotifyEndpointUser"`
	RemoveHeader                                 []string                  `json:"RemoveHeader"`
	AccessTimeControl                            *interface{}              `json:"AccessTimeControl"`
	StopPolicyProcessing                         bool                      `json:"StopPolicyProcessing"`
	SetHeader                                    *[]string                 `json:"SetHeader"`
	AddRecipients                                *[]string                 `json:"AddRecipients"`
	Moderate                                     *map[string]interface{}   `json:"Moderate"`
	ModifySubject                                *map[string]interface{}   `json:"ModifySubject"`
	MapRecipients                                *interface{}              `json:"MapRecipients"`
	RedirectMessageTo                            *[]string                 `json:"RedirectMessageTo"`
	PrependSubject                               string                    `json:"PrependSubject"`
	ApplyHtmlDisclaimer                          *map[string]interface{}   `json:"ApplyHtmlDisclaimer"`
	Quarantine                                   bool                      `json:"Quarantine"`
	TriggerPowerAutomateFlow                     string                    `json:"TriggerPowerAutomateFlow"`
	RestrictAccess                               *[]map[string]interface{} `json:"RestrictAccess"`
	MipRestrictAccess                            *[]map[string]interface{} `json:"MipRestrictAccess"`
	SourceType                                   string                    `json:"SourceType"`
	Guid                                         string                    `json:"Guid"`
	AdvancedRuleBuilderContext                   *interface{}              `json:"AdvancedRuleBuilderContext"`
	ParentPolicyName                             string                    `json:"ParentPolicyName"`
	ReportSeverityLevel                          string                    `json:"ReportSeverityLevel"`
	ActivationDate                               *types.MultiFormatTime    `json:"ActivationDate"`
	ExpiryDate                                   *types.MultiFormatTime    `json:"ExpiryDate"`
	SenderType                                   *string                   `json:"SenderType"`
	SenderAddressLocation                        *string                   `json:"SenderAddressLocation"`
	AdvancedRule                                 string                    `json:"AdvancedRule"`
	ExecutionRuleGuids                           *[]string                 `json:"ExecutionRuleGuids"`
	DisplayName                                  string                    `json:"DisplayName"`
	StorageBindings                              *interface{}              `json:"StorageBindings"`
	MlModelManager                               *interface{}              `json:"MlModelManager"`
	EvaluateRulePerComponent                     bool                      `json:"EvaluateRulePerComponent"`
	IsAdvancedRule                               bool                      `json:"IsAdvancedRule"`
	ContentContainsSensitiveInformation          *[][]interface{}          `json:"ContentContainsSensitiveInformation"`
	ExceptIfContentContainsSensitiveInformation  *[][]interface{}          `json:"ExceptIfContentContainsSensitiveInformation"`
	ContentMissingSensitivityLabel               *interface{}              `json:"ContentMissingSensitivityLabel"`
	ContentIsNotLabeled                          bool                      `json:"ContentIsNotLabeled"`
	AttachmentIsNotLabeled                       bool                      `json:"AttachmentIsNotLabeled"`
	MessageIsNotLabeled                          bool                      `json:"MessageIsNotLabeled"`
	DocumentCreatedBy                            []string                  `json:"DocumentCreatedBy"`
	ExceptIfDocumentCreatedBy                    []string                  `json:"ExceptIfDocumentCreatedBy"`
	DocumentSizeOver                             string                    `json:"DocumentSizeOver"`
	ExceptIfDocumentSizeOver                     string                    `json:"ExceptIfDocumentSizeOver"`
	DocumentNameMatchesWords                     []string                  `json:"DocumentNameMatchesWords"`
	ExceptIfDocumentNameMatchesWords             []string                  `json:"ExceptIfDocumentNameMatchesWords"`
	AccessScope                                  *string                   `json:"AccessScope"`
	NonBifurcatingAccessScope                    *string                   `json:"NonBifurcatingAccessScope"`
	ExceptIfAccessScope                          *string                   `json:"ExceptIfAccessScope"`
	FromScope                                    *string                   `json:"FromScope"`
	ExceptIfFromScope                            *string                   `json:"ExceptIfFromScope"`
	WithImportance                               *string                   `json:"WithImportance"`
	ExceptIfWithImportance                       *string                   `json:"ExceptIfWithImportance"`
	ContentPropertyContainsWords                 []string                  `json:"ContentPropertyContainsWords"`
	ExceptIfContentPropertyContainsWords         []string                  `json:"ExceptIfContentPropertyContainsWords"`
	From                                         *[]string                 `json:"From"`
	ExceptIfFrom                                 *[]string                 `json:"ExceptIfFrom"`
	FromMemberOf                                 *[]string                 `json:"FromMemberOf"`
	ExceptIfFromMemberOf                         *[]string                 `json:"ExceptIfFromMemberOf"`
	DocumentIsUnsupported                        bool                      `json:"DocumentIsUnsupported"`
	ExceptIfDocumentIsUnsupported                bool                      `json:"ExceptIfDocumentIsUnsupported"`
	HasSenderOverride                            bool                      `json:"HasSenderOverride"`
	ExceptIfHasSenderOverride                    bool                      `json:"ExceptIfHasSenderOverride"`
	RestrictBrowserAccess                        bool                      `json:"RestrictBrowserAccess"`
	ProcessingLimitExceeded                      bool                      `json:"ProcessingLimitExceeded"`
	ExceptIfProcessingLimitExceeded              bool                      `json:"ExceptIfProcessingLimitExceeded"`
	SentTo                                       []string                  `json:"SentTo"`
	ExceptIfSentTo                               []string                  `json:"ExceptIfSentTo"`
	RecipientDomainIs                            []string                  `json:"RecipientDomainIs"`
	ExceptIfRecipientDomainIs                    []string                  `json:"ExceptIfRecipientDomainIs"`
	DocumentIsPasswordProtected                  bool                      `json:"DocumentIsPasswordProtected"`
	ExceptIfDocumentIsPasswordProtected          bool                      `json:"ExceptIfDocumentIsPasswordProtected"`
	SenderIPRanges                               []string                  `json:"SenderIPRanges"`
	ExceptIfSenderIPRanges                       []string                  `json:"ExceptIfSenderIPRanges"`
	ContentExtensionMatchesWords                 []string                  `json:"ContentExtensionMatchesWords"`
	ExceptIfContentExtensionMatchesWords         []string                  `json:"ExceptIfContentExtensionMatchesWords"`
	ContentFileTypeMatches                       []string                  `json:"ContentFileTypeMatches"`
	ExceptIfContentFileTypeMatches               []string                  `json:"ExceptIfContentFileTypeMatches"`
	HeaderMatchesPatterns                        *[]string                 `json:"HeaderMatchesPatterns"`
	ExceptIfHeaderMatchesPatterns                *[]string                 `json:"ExceptIfHeaderMatchesPatterns"`
	SubjectMatchesPatterns                       []string                  `json:"SubjectMatchesPatterns"`
	ExceptIfSubjectMatchesPatterns               []string                  `json:"ExceptIfSubjectMatchesPatterns"`
	AnyOfRecipientAddressContainsWords           []string                  `json:"AnyOfRecipientAddressContainsWords"`
	ExceptIfAnyOfRecipientAddressContainsWords   []string                  `json:"ExceptIfAnyOfRecipientAddressContainsWords"`
	AnyOfRecipientAddressMatchesPatterns         []string                  `json:"AnyOfRecipientAddressMatchesPatterns"`
	ExceptIfAnyOfRecipientAddressMatchesPatterns []string                  `json:"ExceptIfAnyOfRecipientAddressMatchesPatterns"`
	FromAddressMatchesPatterns                   []string                  `json:"FromAddressMatchesPatterns"`
	ExceptIfFromAddressMatchesPatterns           []string                  `json:"ExceptIfFromAddressMatchesPatterns"`
	FromAddressContainsWords                     []string                  `json:"FromAddressContainsWords"`
	ExceptIfFromAddressContainsWords             []string                  `json:"ExceptIfFromAddressContainsWords"`
	SenderDomainIs                               []string                  `json:"SenderDomainIs"`
	ExceptIfSenderDomainIs                       []string                  `json:"ExceptIfSenderDomainIs"`
	SentToMemberOf                               *[]string                 `json:"SentToMemberOf"`
	ExceptIfSentToMemberOf                       *[]string                 `json:"ExceptIfSentToMemberOf"`
	DocumentCreatedByMemberOf                    *[]string                 `json:"DocumentCreatedByMemberOf"`
	ExceptIfDocumentCreatedByMemberOf            *[]string                 `json:"ExceptIfDocumentCreatedByMemberOf"`
	HasLabelDowngradedFrom                       []string                  `json:"HasLabelDowngradedFrom"`
	ContentIsShared                              bool                      `json:"ContentIsShared"`
	ExceptIfContentIsShared                      bool                      `json:"ExceptIfContentIsShared"`
	SharedByIRMUserRisk                          []string                  `json:"SharedByIRMUserRisk"`
	MessageLabelChangeDetected                   *interface{}              `json:"MessageLabelChangeDetected"`
	ExceptIfMessageLabelChangeDetected           *interface{}              `json:"ExceptIfMessageLabelChangeDetected"`
	RuleErrorAction                              *string                   `json:"RuleErrorAction"`
	RuleXml                                      string                    `json:"RuleXml"`
	ReadOnly                                     bool                      `json:"ReadOnly"`
	ErrorMetadata                                *interface{}              `json:"ErrorMetadata"`
	ExternalIdentity                             string                    `json:"ExternalIdentity"`
	ImmutableId                                  string                    `json:"ImmutableId"`
	Priority                                     int32                     `json:"Priority"`
	Workload                                     string                    `json:"Workload"`
	Policy                                       string                    `json:"Policy"`
	Comment                                      string                    `json:"Comment"`
	Disabled                                     bool                      `json:"Disabled"`
	Mode                                         string                    `json:"Mode"`
	ObjectVersion                                string                    `json:"ObjectVersion"`
	MaximumBlobRuleLength                        int32                     `json:"MaximumBlobRuleLength"`
	CreatedBy                                    string                    `json:"CreatedBy"`
	LastModifiedBy                               string                    `json:"LastModifiedBy"`
	Identity                                     string                    `json:"Identity"`
	Id                                           string                    `json:"Id"`
	IsValid                                      bool                      `json:"IsValid"`
	ExchangeVersion                              string                    `json:"ExchangeVersion"`
	Name                                         string                    `json:"Name"`
	DistinguishedName                            string                    `json:"DistinguishedName"`
	ObjectCategory                               *string                   `json:"ObjectCategory"`
	ObjectClass                                  []string                  `json:"ObjectClass"`
	WhenChanged                                  *types.MultiFormatTime    `json:"WhenChanged"`
	WhenCreated                                  *types.MultiFormatTime    `json:"WhenCreated"`
	WhenChangedUTC                               *types.MultiFormatTime    `json:"WhenChangedUTC"`
	WhenCreatedUTC                               *types.MultiFormatTime    `json:"WhenCreatedUTC"`
	ExchangeObjectId                             string                    `json:"ExchangeObjectId"`
	OrganizationalUnitRoot                       string                    `json:"OrganizationalUnitRoot"`
	OrganizationId                               string                    `json:"OrganizationId"`
	OriginatingServer                            string                    `json:"OriginatingServer"`
	EndpointDlpRestrictions                      []map[string]interface{}  `json:"EndpointDlpRestrictions"`
	AlertProperties                              []map[string]interface{}  `json:"AlertProperties"`
	ExternalScenarioDependancies                 []map[string]interface{}  `json:"ExternalScenarioDependancies"`
}

type DlpComplianceRuleManager manager

func NewDlpComplianceRuleManager(commandClient *command.Client) *DlpComplianceRuleManager {
	return &DlpComplianceRuleManager{
		commandClient: commandClient,
	}
}

func (m *DlpComplianceRuleManager) List(ctx context.Context) ([]DlpComplianceRuleResponse, error) {
	data := struct {
		Value []DlpComplianceRuleResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[struct{}]{
		CmdletInput: command.RequestPayloadCmdletInput[struct{}]{
			CmdletName: "Get-DlpComplianceRule",
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to list DLP compliance policies: %w", err)
	}

	return data.Value, nil
}

func (m *DlpComplianceRuleManager) Read(ctx context.Context, params DlpComplianceRuleRequestReadParameters) (*DlpComplianceRuleResponse, error) {
	data := struct {
		Value []DlpComplianceRuleResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpComplianceRuleRequestReadParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpComplianceRuleRequestReadParameters]{
			CmdletName: "Get-DLPComplianceRule",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to read DLP compliance rule: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("DLP compliance rule not found")
	}

	return &data.Value[0], nil
}

func (m *DlpComplianceRuleManager) Create(ctx context.Context, params DlpComplianceRuleRequestCreateParameters) (*DlpComplianceRuleResponse, error) {
	data := struct {
		Value []DlpComplianceRuleResponse `json:"value"`
	}{}

	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpComplianceRuleRequestCreateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpComplianceRuleRequestCreateParameters]{
			CmdletName: "New-DlpComplianceRule",
			Parameters: params,
		},
	}, &data)

	if err != nil {
		return nil, fmt.Errorf("failed to create DLP compliance rule: %w", err)
	}

	if len(data.Value) == 0 {
		return nil, fmt.Errorf("no DLP compliance rule returned from create operation")
	}

	return &data.Value[0], nil
}

func (m *DlpComplianceRuleManager) Update(ctx context.Context, params DlpComplianceRuleRequestUpdateParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpComplianceRuleRequestUpdateParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpComplianceRuleRequestUpdateParameters]{
			CmdletName: "Set-DlpComplianceRule",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to update DLP compliance rule: %w", err)
	}

	return nil
}

func (m *DlpComplianceRuleManager) Delete(ctx context.Context, params DlpComplianceRuleRequestDeleteParameters) error {
	err := m.commandClient.Request(ctx, "POST", command.RequestPayload[DlpComplianceRuleRequestDeleteParameters]{
		CmdletInput: command.RequestPayloadCmdletInput[DlpComplianceRuleRequestDeleteParameters]{
			CmdletName: "Remove-DlpComplianceRule",
			Parameters: params,
		},
	}, nil)

	if err != nil {
		return fmt.Errorf("failed to delete DLP compliance rule: %w", err)
	}

	return nil
}
