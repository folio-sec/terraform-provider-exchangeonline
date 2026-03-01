package mocks

import (
	"os"
	"testing"
)

// SetupUnitTestEnvironment configures environment variables for unit tests,
// ensuring acceptance tests are not triggered.
func SetupUnitTestEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("TF_ACC", "0")
}

// TestAccPreCheck verifies that the necessary environment variables are set
// for running acceptance tests.
func TestAccPreCheck(t *testing.T) {
	t.Helper()

	tfAcc := os.Getenv("TF_ACC")
	if tfAcc != "1" {
		t.Skipf("Acceptance tests skipped unless env 'TF_ACC' set to '1' (current value: %q)", tfAcc)
		return
	}

	requiredEnvVars := []string{
		"ENTRA_INITIAL_DOMAIN",
		"ENTRA_TENANT_ID",
		"ENTRA_CLIENT_ID",
	}

	for _, envVar := range requiredEnvVars {
		if v := os.Getenv(envVar); v == "" {
			t.Fatalf("%s must be set for acceptance tests", envVar)
		}
	}

	useOIDC := os.Getenv("ENTRA_USE_OIDC") == "true" || os.Getenv("ENTRA_USE_OIDC") == "1"
	hasClientSecret := os.Getenv("ENTRA_CLIENT_SECRET") != ""

	if !useOIDC && !hasClientSecret {
		t.Fatal("Either ENTRA_CLIENT_SECRET or ENTRA_USE_OIDC must be set for acceptance tests")
	}
}
