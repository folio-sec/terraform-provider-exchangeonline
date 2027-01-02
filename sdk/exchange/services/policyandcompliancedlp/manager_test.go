package policyandcompliancedlp_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/command"
	"github.com/folio-sec/terraform-provider-exchangeonline/sdk/exchange/services/policyandcompliancedlp"
)

type mockTransport struct {
	status int
	body   string
	cmdlet string
}

func (m *mockTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	var body struct {
		CmdletInput struct{ CmdletName string }
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return nil, err
	}
	m.cmdlet = body.CmdletInput.CmdletName
	return &http.Response{StatusCode: m.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(m.body))}, nil
}

// TestManagers checks for every operation which cmdlet it runs, and how it
// handles a result, an empty result and an error.
func TestManagers(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		cmdlet string
		// needsResult means that an empty result is an error.
		needsResult bool
		call        func(c *command.Client) error
	}{
		{"Get-DlpCompliancePolicy", false, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpCompliancePolicyManager(c).List(ctx)
			return err
		}},
		{"Get-DlpCompliancePolicy", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpCompliancePolicyManager(c).Read(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestReadParameters{})
			return err
		}},
		{"New-DlpCompliancePolicy", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpCompliancePolicyManager(c).Create(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestCreateParameters{})
			return err
		}},
		{"Set-DlpCompliancePolicy", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpCompliancePolicyManager(c).Update(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestUpdateParameters{})
		}},
		{"Remove-DlpCompliancePolicy", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpCompliancePolicyManager(c).Delete(ctx, policyandcompliancedlp.DlpCompliancePolicyRequestDeleteParameters{})
		}},
		{"Get-DlpComplianceRule", false, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpComplianceRuleManager(c).List(ctx)
			return err
		}},
		{"Get-DLPComplianceRule", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpComplianceRuleManager(c).Read(ctx, policyandcompliancedlp.DlpComplianceRuleRequestReadParameters{})
			return err
		}},
		{"New-DlpComplianceRule", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpComplianceRuleManager(c).Create(ctx, policyandcompliancedlp.DlpComplianceRuleRequestCreateParameters{})
			return err
		}},
		{"Set-DlpComplianceRule", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpComplianceRuleManager(c).Update(ctx, policyandcompliancedlp.DlpComplianceRuleRequestUpdateParameters{})
		}},
		{"Remove-DlpComplianceRule", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpComplianceRuleManager(c).Delete(ctx, policyandcompliancedlp.DlpComplianceRuleRequestDeleteParameters{})
		}},
		{"Get-DlpEdmSchema", false, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpEdmSchemaManager(c).List(ctx)
			return err
		}},
		{"Get-DlpEdmSchema", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpEdmSchemaManager(c).Read(ctx, policyandcompliancedlp.DlpEdmSchemaRequestReadParameters{})
			return err
		}},
		{"New-DlpEdmSchema", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpEdmSchemaManager(c).Create(ctx, policyandcompliancedlp.DlpEdmSchemaRequestCreateParameters{})
			return err
		}},
		{"Set-DlpEdmSchema", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpEdmSchemaManager(c).Update(ctx, policyandcompliancedlp.DlpEdmSchemaRequestUpdateParameters{})
		}},
		{"Remove-DlpEdmSchema", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpEdmSchemaManager(c).Delete(ctx, policyandcompliancedlp.DlpEdmSchemaRequestDeleteParameters{})
		}},
		{"New-DlpFingerprint", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpFingerprintManager(c).Create(ctx, policyandcompliancedlp.DlpFingerprintRequestCreateParameters{})
			return err
		}},
		{"Get-DlpKeywordDictionary", false, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpKeywordDictionaryManager(c).List(ctx)
			return err
		}},
		{"Get-DlpKeywordDictionary", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpKeywordDictionaryManager(c).Read(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestReadParameters{})
			return err
		}},
		{"New-DlpKeywordDictionary", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpKeywordDictionaryManager(c).Create(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestCreateParameters{})
			return err
		}},
		{"Set-DlpKeywordDictionary", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpKeywordDictionaryManager(c).Update(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestUpdateParameters{})
		}},
		{"Remove-DlpKeywordDictionary", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpKeywordDictionaryManager(c).Delete(ctx, policyandcompliancedlp.DlpKeywordDictionaryRequestDeleteParameters{})
		}},
		{"Get-DlpSensitiveInformationType", false, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpSensitiveInformationTypeManager(c).List(ctx)
			return err
		}},
		{"Get-DlpSensitiveInformationType", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpSensitiveInformationTypeManager(c).Read(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestReadParameters{})
			return err
		}},
		{"New-DlpSensitiveInformationType", true, func(c *command.Client) error {
			_, err := policyandcompliancedlp.NewDlpSensitiveInformationTypeManager(c).Create(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestCreateParameters{})
			return err
		}},
		{"Set-DlpSensitiveInformationType", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpSensitiveInformationTypeManager(c).Update(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestUpdateParameters{})
		}},
		{"Remove-DlpSensitiveInformationType", false, func(c *command.Client) error {
			return policyandcompliancedlp.NewDlpSensitiveInformationTypeManager(c).Delete(ctx, policyandcompliancedlp.DlpSensitiveInformationTypeRequestDeleteParameters{})
		}},
	}
	for _, tt := range tests {
		t.Run(tt.cmdlet, func(t *testing.T) {
			m := &mockTransport{}
			client, err := exchange.NewExchangeOnlineClientForTest(&http.Client{Transport: m})
			require.NoError(t, err)

			m.status, m.body = 200, `{"value":[{}]}`
			require.NoError(t, tt.call(client.CommandClient))
			require.Equal(t, tt.cmdlet, m.cmdlet)

			m.body = `{"value":[]}`
			if err := tt.call(client.CommandClient); tt.needsResult {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}

			m.status, m.body = 404, `{"error":{"message":"Error","details":[{"message":"|ManagementObjectNotFoundException|gone"}]}}`
			require.True(t, command.IsNotFound(tt.call(client.CommandClient)))
		})
	}
}
