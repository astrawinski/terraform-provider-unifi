package validators

import (
	"context"
	"fmt"
	"strings"

	ptypes "github.com/astrawinski/unifi-terraform-provider/provider/internal/provider/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/helpers/validatordiag"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// AutoSpeedtestCron returns a validator for the controller-backed
// auto-speedtest cron rule shape.
func AutoSpeedtestCron() validator.String {
	return autoSpeedtestCronValidator{}
}

type autoSpeedtestCronValidator struct{}

func (v autoSpeedtestCronValidator) Description(_ context.Context) string {
	return "must be a five-field cron expression with minute set to 0"
}

func (v autoSpeedtestCronValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v autoSpeedtestCronValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	value := req.ConfigValue
	if !ptypes.IsDefined(value) {
		return
	}

	cron := value.ValueString()
	fields := strings.Fields(cron)
	if len(fields) != 5 {
		resp.Diagnostics.Append(
			validatordiag.InvalidAttributeValueDiagnostic(
				req.Path,
				v.Description(ctx),
				fmt.Sprintf("%q must contain exactly five cron fields", cron),
			),
		)
		return
	}

	if fields[0] != "0" {
		resp.Diagnostics.Append(
			validatordiag.InvalidAttributeValueDiagnostic(
				req.Path,
				v.Description(ctx),
				fmt.Sprintf("%q uses minute %q, but this controller only accepts auto speedtest schedules at minute 0", cron, fields[0]),
			),
		)
	}
}
