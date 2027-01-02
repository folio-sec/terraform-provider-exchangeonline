// Package validate contains validators that are not specific to a resource.
package validate

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// UUIDPattern is lowercase only, because that is how Exchange Online and Entra return IDs.
var UUIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func UUID() validator.String {
	return stringvalidator.RegexMatches(UUIDPattern, "must be a lowercase UUID")
}

// Rejecting rejects values for which Check returns true.
type Rejecting struct {
	Check   func(string) bool
	Message string
}

func (v Rejecting) Description(context.Context) string         { return v.Message }
func (v Rejecting) MarkdownDescription(context.Context) string { return v.Message }

func (v Rejecting) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if v.Check(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", "The value "+v.Message+".")
	}
}
