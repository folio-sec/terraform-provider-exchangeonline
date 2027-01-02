package policyandcompliancedlp_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
)

func Test_DlpEdmSchema_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("CRUD", func(t *testing.T) {
		dataStoreName := fmt.Sprintf("testdatastore%s", acctest.RandString(5))

		edmSchemaXml := fmt.Sprintf(`<EdmSchema xmlns="http://schemas.microsoft.com/office/2018/edm">
  <DataStore name="%s" description="Test data store" version="1">
    <Field name="Name" searchable="true" />
    <Field name="BirthDate" searchable="true" />
    <Field name="SSN" searchable="true" />
  </DataStore>
</EdmSchema>`, dataStoreName)

		created, err := complianceClient.DlpEdmSchema.Create(ctx, policyandcompliancedlp.DlpEdmSchemaRequestCreateParameters{
			EdmSchemaXml: []byte(edmSchemaXml),
		})
		if err != nil {
			t.Fatalf("failed to create DLP EDM schema: %v", err)
		}

		if _, err := complianceClient.DlpEdmSchema.Read(ctx, policyandcompliancedlp.DlpEdmSchemaRequestReadParameters{
			Identity: created.DataStoreName,
		}); err != nil {
			t.Fatalf("failed to read DLP EDM schema: %v", err)
		}

		// Update description
		updatedEdmSchemaXml := fmt.Sprintf(`<EdmSchema xmlns="http://schemas.microsoft.com/office/2018/edm">
  <DataStore name="%s" description="Updated test data store" version="1">
    <Field name="Name" searchable="true" />
    <Field name="BirthDate" searchable="true" />
    <Field name="SSN" searchable="true" />
  </DataStore>
</EdmSchema>`, dataStoreName)

		if err := complianceClient.DlpEdmSchema.Update(ctx, policyandcompliancedlp.DlpEdmSchemaRequestUpdateParameters{
			EdmSchemaXml: []byte(updatedEdmSchemaXml),
		}); err != nil {
			t.Fatalf("failed to update DLP EDM schema: %v", err)
		}

		res, err := complianceClient.DlpEdmSchema.Read(ctx, policyandcompliancedlp.DlpEdmSchemaRequestReadParameters{
			Identity: created.DataStoreName,
		})
		if err != nil {
			t.Fatalf("failed to read DLP EDM schema after update: %v", err)
		}
		assert.Equal(t, "Updated test data store", res.Description)

		if err := complianceClient.DlpEdmSchema.Delete(ctx, policyandcompliancedlp.DlpEdmSchemaRequestDeleteParameters{
			Identity: created.DataStoreName,
		}); err != nil {
			t.Fatalf("failed to delete DLP EDM schema: %v", err)
		}
	})
}
