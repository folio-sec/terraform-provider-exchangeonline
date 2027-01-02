// Package validate contains validators that are not specific to a resource.
package validate

import (
	"context"
	"strings"

	"github.com/hashicorp/go-uuid"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// IsUUID accepts only lowercase, because that is how Exchange Online and Entra return IDs.
func IsUUID(s string) bool {
	_, err := uuid.ParseUUID(s)
	return err == nil && s == strings.ToLower(s)
}

func UUID() validator.String {
	return Rejecting{Check: func(s string) bool { return !IsUUID(s) }, Message: "must be a lowercase UUID"}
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
