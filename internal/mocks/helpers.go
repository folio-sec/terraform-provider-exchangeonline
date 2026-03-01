package mocks

import (
	"os"
	"path/filepath"
	"runtime"
)

// LoadUnitTerraformConfig loads a Terraform configuration file from the
// tests/terraform/unit/ directory relative to the caller's file location.
func LoadUnitTerraformConfig(filename string) (string, error) {
	_, callerFile, _, ok := runtime.Caller(1)
	if !ok {
		return "", os.ErrNotExist
	}

	callerDir := filepath.Dir(callerFile)
	configPath := filepath.Join(callerDir, "tests", "terraform", "unit", filename)

	content, err := os.ReadFile(configPath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// ParseJSONFile loads a JSON file from a path relative to the caller's file location.
func ParseJSONFile(relativePath string) (string, error) {
	_, callerFile, _, ok := runtime.Caller(1)
	if !ok {
		return "", os.ErrNotExist
	}

	callerDir := filepath.Dir(callerFile)
	fullPath := filepath.Join(callerDir, relativePath)

	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}

	return string(content), nil
}
