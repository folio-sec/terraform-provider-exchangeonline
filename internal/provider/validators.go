package provider

import (
	"context"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// notMatching rejects strings that match pattern.
type notMatching struct {
	pattern *regexp.Regexp
	message string
}

func (v notMatching) Description(context.Context) string         { return v.message }
func (v notMatching) MarkdownDescription(context.Context) string { return v.message }

func (v notMatching) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if v.pattern.MatchString(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", "The value "+v.message+".")
	}
}
