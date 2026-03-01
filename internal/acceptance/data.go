package acceptance

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

type TestData struct {
	ResourceLabel         string
	ResourceName          string
	TerraformResourceType string
}

func NewTestData(_ *testing.T, tfResourceType, resourceLabel string) TestData {
	return TestData{
		ResourceLabel:         resourceLabel,
		ResourceName:          fmt.Sprintf("%s.%s", tfResourceType, resourceLabel),
		TerraformResourceType: tfResourceType,
	}
}

func (td TestData) RandomStringOfLength(length int) string {
	return acctest.RandString(length)
}
