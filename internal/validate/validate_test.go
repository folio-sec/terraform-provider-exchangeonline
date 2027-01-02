package validate

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/require"
)

func TestValidators(t *testing.T) {
	rejectsX := Rejecting{Check: func(s string) bool { return s == "x" }, Message: "must not be x"}
	for name, tt := range map[string]struct {
		validator validator.String
		value     types.String
		message   string
	}{
		"UUID":           {UUID(), types.StringValue("00000000-0000-0000-0000-00000000000a"), ""},
		"uppercase UUID": {UUID(), types.StringValue("00000000-0000-0000-0000-00000000000A"), "must be a lowercase UUID"},
		"UUID in a text": {UUID(), types.StringValue("{00000000-0000-0000-0000-00000000000a}"), "must be a lowercase UUID"},
		"URN":            {UUID(), types.StringValue("urn:uuid:00000000-0000-0000-0000-00000000000a"), "must be a lowercase UUID"},
		"no hyphens":     {UUID(), types.StringValue("0000000000000000000000000000000a"), "must be a lowercase UUID"},
		"accepted":       {rejectsX, types.StringValue("y"), ""},
		"rejected":       {rejectsX, types.StringValue("x"), "must not be x"},
		"null":           {Rejecting{Check: func(string) bool { return true }}, types.StringNull(), ""},
		"unknown":        {Rejecting{Check: func(string) bool { return true }}, types.StringUnknown(), ""},
	} {
		t.Run(name, func(t *testing.T) {
			var resp validator.StringResponse
			tt.validator.ValidateString(context.Background(), validator.StringRequest{ConfigValue: tt.value}, &resp)
			if tt.message == "" {
				require.False(t, resp.Diagnostics.HasError(), resp.Diagnostics)
				return
			}
			require.Len(t, resp.Diagnostics.Errors(), 1)
			require.Contains(t, resp.Diagnostics.Errors()[0].Detail(), tt.message)
		})
	}
}
