package policyandcompliancedlp_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/types"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
)

func Test_DlpSensitiveInformationType_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("CRUD with FileData", func(t *testing.T) {
		suffix := acctest.RandString(8)
		typeName := fmt.Sprintf("test-sensitive-type-%s", suffix)
		description := "Test: detects documents matching the employee information form template."

		// Each test run must use a unique template to avoid
		// "fingerprint already exists" errors from the Exchange API.
		// The random suffix in the document body ensures uniqueness. (must be 256+ characters)
		// See: https://learn.microsoft.com/en-us/purview/sit-document-fingerprinting
		templateContent := fmt.Sprintf(`CONFIDENTIAL EMPLOYEE INFORMATION FORM [%s]

Employee Name: ___________________________
Employee ID: _____________________________
Department: ______________________________
Position: ________________________________
Date of Birth: ___________________________
Social Security Number: ___________________
Home Address: _____________________________
Phone Number: _____________________________
Emergency Contact: ________________________
Salary Information: _______________________
Bank Account Number: ______________________`, suffix)

		created, err := complianceClient.DlpSensitiveInformationType.Create(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestCreateParameters{
			Name:        typeName,
			Description: utils.ToPtr(description),
			FileData:    &types.ExchangeByteArray{Data: []byte(templateContent)},
			IsExact:     utils.ToPtr(false),
			ThresholdConfig: &policyandcompliancedlp.DlpSensitiveInformationTypeThresholdConfig{
				Low:    40,
				Medium: 60,
				High:   80,
			},
		})
		if err != nil {
			t.Fatalf("failed to create DLP sensitive information type: %v", err)
		}
		assert.True(t, created.IsValid)

		readResult, err := complianceClient.DlpSensitiveInformationType.Read(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestReadParameters{
			Identity: typeName,
		})
		if err != nil {
			t.Fatalf("failed to read DLP sensitive information type: %v", err)
		}
		assert.Equal(t, typeName, readResult.Name)

		updatedDescription := "Updated sensitive information type description"

		if err := complianceClient.DlpSensitiveInformationType.Update(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestUpdateParameters{
			Identity:    typeName,
			Description: utils.ToPtr(updatedDescription),
		}); err != nil {
			t.Fatalf("failed to update DLP sensitive information type: %v", err)
		}

		res, err := complianceClient.DlpSensitiveInformationType.Read(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestReadParameters{
			Identity: typeName,
		})
		if err != nil {
			t.Fatalf("failed to read DLP sensitive information type after update: %v", err)
		}
		assert.Equal(t, updatedDescription, res.Description)

		if err := complianceClient.DlpSensitiveInformationType.Delete(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestDeleteParameters{
			Identity: typeName,
		}); err != nil {
			t.Fatalf("failed to delete DLP sensitive information type: %v", err)
		}
	})

	t.Run("CRUD with Fingerprints", func(t *testing.T) {
		suffix := acctest.RandString(8)
		typeName := fmt.Sprintf("test-sensitive-type-fp-%s", suffix)
		description := "Test: detects documents matching fingerprints."

		templateContent := fmt.Sprintf(`CONFIDENTIAL EMPLOYEE INFORMATION FORM [%s]

Employee Name: ___________________________
Employee ID: _____________________________
Department: ______________________________
Position: ________________________________
Date of Birth: ___________________________
Social Security Number: ___________________
Home Address: _____________________________
Phone Number: _____________________________
Emergency Contact: ________________________
Salary Information: _______________________
Bank Account Number: ______________________`, suffix)

		fingerprints, err := complianceClient.DlpFingerprint.Create(ctx, policyandcompliancedlp.DlpFingerprintRequestCreateParameters{
			FileData:    types.ExchangeByteArray{Data: []byte(templateContent)},
			Description: "Employee Information Template for SIT",
		})
		if err != nil {
			t.Fatalf("failed to create DLP fingerprint: %v", err)
		}
		assert.NotEmpty(t, fingerprints)

		created, err := complianceClient.DlpSensitiveInformationType.Create(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestCreateParameters{
			Name:         typeName,
			Description:  utils.ToPtr(description),
			Fingerprints: &fingerprints,
		})
		if err != nil {
			t.Fatalf("failed to create DLP sensitive information type with fingerprints: %v", err)
		}
		assert.True(t, created.IsValid)

		readResult, err := complianceClient.DlpSensitiveInformationType.Read(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestReadParameters{
			Identity: typeName,
		})
		if err != nil {
			t.Fatalf("failed to read DLP sensitive information type: %v", err)
		}
		assert.Equal(t, typeName, readResult.Name)

		if err := complianceClient.DlpSensitiveInformationType.Delete(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestDeleteParameters{
			Identity: typeName,
		}); err != nil {
			t.Fatalf("failed to delete DLP sensitive information type: %v", err)
		}
	})
}
