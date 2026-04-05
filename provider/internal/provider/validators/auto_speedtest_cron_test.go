package validators_test

import (
	"context"
	"testing"

	"github.com/astrawinski/unifi-terraform-provider/provider/internal/provider/validators"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestAutoSpeedtestCronValidator(t *testing.T) {
	t.Parallel()

	type testCase struct {
		val         types.String
		expectError bool
	}

	tests := map[string]testCase{
		"unknown": {
			val: types.StringUnknown(),
		},
		"null": {
			val: types.StringNull(),
		},
		"valid-zero-minute-daily": {
			val: types.StringValue("0 5 * * *"),
		},
		"valid-zero-minute-weekly": {
			val: types.StringValue("0 7 * * 1"),
		},
		"invalid-non-zero-minute": {
			val:         types.StringValue("15 5 * * *"),
			expectError: true,
		},
		"invalid-wrong-field-count": {
			val:         types.StringValue("0 5 * *"),
			expectError: true,
		},
	}

	for name, test := range tests {
		name, test := name, test
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			request := validator.StringRequest{
				ConfigValue: test.val,
			}
			response := validator.StringResponse{}
			validators.AutoSpeedtestCron().ValidateString(context.Background(), request, &response)

			if !response.Diagnostics.HasError() && test.expectError {
				t.Fatal("expected error, got no error")
			}

			if response.Diagnostics.HasError() && !test.expectError {
				t.Fatalf("got unexpected error: %s", response.Diagnostics)
			}
		})
	}
}
