package policyandcompliancedlp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
)

func Test_DlpFingerprint_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	templateContent := `CONFIDENTIAL EMPLOYEE INFORMATION FORM

Employee ID: [Employee ID]
Full Name: [Full Name]
Department: [Department]
Position: [Position]
Hire Date: [Hire Date]
Manager: [Manager Name]

CONTACT INFORMATION
Email: [Email Address]
Phone: [Phone Number]
Address: [Street Address]
City: [City]
State: [State]
Zip Code: [Zip Code]

This document contains confidential information.
`

	t.Run("Create with FileData and Description only", func(t *testing.T) {
		description := "Employee Information Template"

		fingerprints, err := complianceClient.DlpFingerprint.Create(ctx, policyandcompliancedlp.DlpFingerprintRequestCreateParameters{
			FileData:    types.ExchangeByteArray{Data: []byte(templateContent)},
			Description: description,
		})
		if err != nil {
			t.Fatalf("failed to create DLP fingerprint: %v", err)
		}

		assert.NotEmpty(t, fingerprints)
		assert.Equal(t, description, fingerprints[0].Description)
		assert.NotEmpty(t, fingerprints[0].Value)
		assert.True(t, fingerprints[0].IsValid)
	})

	t.Run("Create with all parameters", func(t *testing.T) {
		description := "Employee Information Template with ThresholdConfig"

		lowThreshold := 30
		mediumThreshold := 50
		highThreshold := 80

		fingerprints, err := complianceClient.DlpFingerprint.Create(ctx, policyandcompliancedlp.DlpFingerprintRequestCreateParameters{
			FileData:    types.ExchangeByteArray{Data: []byte(templateContent)},
			Description: description,
			IsExact:     utils.ToPtr(true),
			ThresholdConfig: &policyandcompliancedlp.DlpFingerprintThresholdConfig{
				Low:    lowThreshold,
				Medium: mediumThreshold,
				High:   highThreshold,
			},
		})
		if err != nil {
			t.Fatalf("failed to create DLP fingerprint: %v", err)
		}

		assert.NotEmpty(t, fingerprints)
		assert.Equal(t, description, fingerprints[0].Description)
		assert.NotEmpty(t, fingerprints[0].Value)
		assert.True(t, fingerprints[0].IsValid)
		assert.Equal(t, lowThreshold, fingerprints[0].LowThreshold)
		assert.Equal(t, mediumThreshold, fingerprints[0].MediumThreshold)
		assert.Equal(t, highThreshold, fingerprints[0].HighThreshold)
	})
}
