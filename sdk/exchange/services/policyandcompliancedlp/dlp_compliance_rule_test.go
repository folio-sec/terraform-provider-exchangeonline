package policyandcompliancedlp_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
)

func Test_DlpComplianceRule_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("CRUD", func(t *testing.T) {
		createdPolicy, err := complianceClient.DlpCompliancePolicy.Create(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestCreateParameters{
			Name: fmt.Sprintf("test-policy-%s", acctest.RandString(5)),
		})
		if err != nil {
			t.Fatalf("failed to create DLP compliance policy: %v", err)
		}
		defer func() {
			if err := complianceClient.DlpCompliancePolicy.Delete(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestDeleteParameters{
				Identity: createdPolicy.Guid,
			}); err != nil {
				t.Logf("failed to delete DLP compliance policy: %v", err)
			}
		}()

		created, err := complianceClient.DlpComplianceRule.Create(ctx, policyandcompliancedlp.DlpComplianceRuleRequestCreateParameters{
			Name:                                fmt.Sprintf("test-rule-%s", acctest.RandString(5)),
			Policy:                              createdPolicy.Guid,
			ContentContainsSensitiveInformation: []map[string]interface{}{{"Name": "Credit Card Number"}},
			BlockAccess:                         utils.ToPtr(false),
		})
		if err != nil {
			t.Fatalf("failed to create DLP compliance rule: %v", err)
		}

		if _, err := complianceClient.DlpComplianceRule.Read(ctx, policyandcompliancedlp.DlpComplianceRuleRequestReadParameters{
			Identity: created.Guid,
		}); err != nil {
			t.Fatalf("failed to read DLP compliance rule: %v", err)
		}

		updatingComment := "updated comment"

		if err := complianceClient.DlpComplianceRule.Update(ctx, policyandcompliancedlp.DlpComplianceRuleRequestUpdateParameters{
			Identity: created.Guid,
			Comment:  utils.ToPtr(updatingComment),
		}); err != nil {
			t.Fatalf("failed to update DLP compliance rule: %v", err)
		}

		res, err := complianceClient.DlpComplianceRule.Read(ctx, policyandcompliancedlp.DlpComplianceRuleRequestReadParameters{
			Identity: created.Guid,
		})
		if err != nil {
			t.Fatalf("failed to read DLP compliance rule: %v", err)
		}
		assert.Equal(t, res.Comment, updatingComment)

		if err := complianceClient.DlpComplianceRule.Delete(ctx, policyandcompliancedlp.DlpComplianceRuleRequestDeleteParameters{
			Identity: created.Guid,
		}); err != nil {
			t.Fatalf("failed to delete DLP compliance rule: %v", err)
		}
	})
}
