package policyandcompliancedlp_test

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/stretchr/testify/assert"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/utils"
)

func Test_DlpKeywordDictionary_Integration(t *testing.T) {
	setup(t)
	ctx := t.Context()

	t.Run("CRUD", func(t *testing.T) {
		dictionaryName := fmt.Sprintf("test-dictionary-%s", acctest.RandString(5))
		description := "Test keyword dictionary"

		// Create keywords as UTF-16 encoded bytes
		// Each keyword should be separated by \r\n
		keywords := []string{"keyword1", "keyword2", "keyword3"}
		var fileData []byte
		for _, keyword := range keywords {
			for _, r := range keyword {
				fileData = append(fileData, byte(r), 0) // UTF-16 LE encoding
			}
			// Add \r\n
			fileData = append(fileData, '\r', 0, '\n', 0)
		}

		created, err := complianceClient.DlpKeywordDictionary.Create(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestCreateParameters{
			Name:        dictionaryName,
			Description: utils.ToPtr(description),
			FileData:    fileData,
		})
		if err != nil {
			t.Fatalf("failed to create DLP keyword dictionary: %v", err)
		}

		if _, err := complianceClient.DlpKeywordDictionary.Read(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestReadParameters{
			Name: created.Name,
		}); err != nil {
			t.Fatalf("failed to read DLP keyword dictionary: %v", err)
		}

		updatedDescription := "Updated keyword dictionary description"

		if err := complianceClient.DlpKeywordDictionary.Update(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestUpdateParameters{
			Identity:    created.Name,
			Description: utils.ToPtr(updatedDescription),
		}); err != nil {
			t.Fatalf("failed to update DLP keyword dictionary: %v", err)
		}

		res, err := complianceClient.DlpKeywordDictionary.Read(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestReadParameters{
			Name: created.Name,
		})
		if err != nil {
			t.Fatalf("failed to read DLP keyword dictionary after update: %v", err)
		}
		assert.Equal(t, updatedDescription, res.Description)

		if err := complianceClient.DlpKeywordDictionary.Delete(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestDeleteParameters{
			Name: created.Name,
		}); err != nil {
			t.Fatalf("failed to delete DLP keyword dictionary: %v", err)
		}
	})
}
