package policyandcompliancedlp_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
)

func Test_DlpCompliancePolicy_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("CRUD", func(t *testing.T) {
		created, err := complianceClient.DlpCompliancePolicy.Create(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestCreateParameters{
			Name: fmt.Sprintf("test-policy-%s", acctest.RandString(5)),
		})
		if err != nil {
			t.Fatalf("failed to create DLP compliance policy: %v", err)
		}

		if _, err := complianceClient.DlpCompliancePolicy.Read(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestReadParameters{
			Identity: created.Guid,
		}); err != nil {
			t.Fatalf("failed to read DLP compliance policy: %v", err)
		}

		updatingComment := "updated comment"

		if err := complianceClient.DlpCompliancePolicy.Update(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestUpdateParameters{
			Identity: created.Guid,
			Comment:  utils.ToPtr(updatingComment),
		}); err != nil {
			t.Fatalf("failed to update DLP compliance policy: %v", err)
		}

		res, err := complianceClient.DlpCompliancePolicy.Read(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestReadParameters{
			Identity: created.Guid,
		})
		if err != nil {
			t.Fatalf("failed to read DLP compliance policy: %v", err)
		}
		assert.Equal(t, res.Comment, updatingComment)

		if err := complianceClient.DlpCompliancePolicy.Delete(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestDeleteParameters{
			Identity: created.Guid,
		}); err != nil {
			t.Fatalf("failed to delete DLP compliance policy: %v", err)
		}
	})
}
