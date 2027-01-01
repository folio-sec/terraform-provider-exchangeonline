package provider

import (
	"context"
	"html"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

type rejecting struct {
	check   func(string) bool
	message string
}

func (v rejecting) Description(context.Context) string         { return v.message }
func (v rejecting) MarkdownDescription(context.Context) string { return v.message }

func (v rejecting) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if v.check(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid attribute value", "The value "+v.message+".")
	}
}

// hasHTMLEntity detects text that Exchange does not return as it was sent. It
// stores "&amp;" and "&" in the same way, so the two cannot be told apart.
func hasHTMLEntity(s string) bool {
	return html.UnescapeString(s) != s
}
