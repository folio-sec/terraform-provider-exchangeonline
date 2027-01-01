package provider

import (
	"context"
	"html"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// rejecting is a validator for strings that fails if check returns true.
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

// hasHTMLEntity reports whether Exchange, which treats the text as HTML, would decode a part of s.
func hasHTMLEntity(s string) bool {
	return html.UnescapeString(s) != s
}
