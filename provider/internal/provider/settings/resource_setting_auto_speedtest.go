package settings

import (
	"context"
	"fmt"
	"github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/base"
	ut "github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/types"
	"github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/utils"
	"github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/validators"
	"github.com/astrawinski/terraform-provider-unifi/sdk/unifi"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"strings"
)

var (
	_ resource.Resource                = &autoSpeedtestResource{}
	_ resource.ResourceWithConfigure   = &autoSpeedtestResource{}
	_ resource.ResourceWithImportState = &autoSpeedtestResource{}
	_ base.Resource                    = &autoSpeedtestResource{}
)

type autoSpeedtestModel struct {
	base.Model
	CronExpression types.String `tfsdk:"cron"`
	Enabled        types.Bool   `tfsdk:"enabled"`
}

func (d *autoSpeedtestModel) AsUnifiModel(_ context.Context) (interface{}, diag.Diagnostics) {
	return &unifi.SettingAutoSpeedtest{
		ID:       d.ID.ValueString(),
		CronExpr: d.CronExpression.ValueString(),
		Enabled:  d.Enabled.ValueBool(),
	}, diag.Diagnostics{}
}

func (d *autoSpeedtestModel) Merge(_ context.Context, other interface{}) diag.Diagnostics {
	if typed, ok := other.(*unifi.SettingAutoSpeedtest); ok {
		d.ID = types.StringValue(typed.ID)
		d.CronExpression = types.StringValue(typed.CronExpr)
		d.Enabled = types.BoolValue(typed.Enabled)
	}
	return diag.Diagnostics{}
}

type autoSpeedtestResource struct {
	*base.GenericResource[*autoSpeedtestModel]
}

func (a *autoSpeedtestResource) checkClientConfigured() diag.Diagnostics {
	diags := diag.Diagnostics{}
	if a.GetClient() == nil {
		diags.AddError(
			"Client Not Configured",
			"Expected configured client. Please report this issue to the provider developers.",
		)
	}
	return diags
}

func normalizeAutoSpeedtestCron(cron string) (string, bool) {
	fields := strings.Fields(cron)
	if len(fields) != 5 {
		return "", false
	}

	fields[0] = "0"
	return strings.Join(fields, " "), true
}

func (a *autoSpeedtestResource) applyAutoSpeedtestPlan(ctx context.Context, site string, plan *autoSpeedtestModel) (*unifi.SettingAutoSpeedtest, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	body, bodyDiags := plan.AsUnifiModel(ctx)
	if bodyDiags.HasError() {
		diags.Append(bodyDiags...)
		return nil, diags
	}

	res, err := a.Handlers.Update(ctx, a.GetClient(), site, body)
	if err != nil {
		diags.AddError("Error updating resource", err.Error())
		return nil, diags
	}

	typed, ok := res.(*unifi.SettingAutoSpeedtest)
	if !ok || typed == nil {
		diags.AddError("Error updating resource", "No auto speedtest resource returned from the UniFi controller")
		return nil, diags
	}

	desiredCron := plan.CronExpression.ValueString()
	if desiredCron != "" && typed.CronExpr != desiredCron {
		if normalizedCron, ok := normalizeAutoSpeedtestCron(desiredCron); ok && normalizedCron == typed.CronExpr {
			diags.AddError(
				"Controller normalized auto speedtest cron update",
				fmt.Sprintf("Requested cron %q, but controller stored %q. This controller accepts hour/day changes for auto speedtests, but normalizes the minute field to 0.", desiredCron, typed.CronExpr),
			)
			return nil, diags
		}

		diags.AddError(
			"Controller ignored auto speedtest cron update",
			fmt.Sprintf("Requested cron %q, but controller kept %q. This controller accepts the request but does not persist cron changes through this setting path.", desiredCron, typed.CronExpr),
		)
		return nil, diags
	}

	return typed, diags
}

func checkAutoSpeedtestUnsupportedError(err error) error {
	if utils.IsServerErrorContains(err, "api.err.SpeedTestNotSupported") {
		return fmt.Errorf("Auto Speedtest is not supported on this controller")
	}
	return err
}

func NewAutoSpeedtestResource() resource.Resource {
	r := &autoSpeedtestResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_auto_speedtest",
		func() *autoSpeedtestModel { return &autoSpeedtestModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			res, err := client.GetSettingAutoSpeedtest(ctx, site)
			if err != nil {
				return nil, checkAutoSpeedtestUnsupportedError(err)
			}
			return res, nil
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			res, err := client.UpdateSettingAutoSpeedtest(ctx, site, body.(*unifi.SettingAutoSpeedtest))
			if err != nil {
				return nil, checkAutoSpeedtestUnsupportedError(err)
			}
			return res, nil
		},
	)
	return r
}

func (a *autoSpeedtestResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "The `unifi_setting_auto_speedtest` resource manages the automatic speedtest settings in the UniFi controller." +
			"Automatic speedtests can be scheduled to run at regular intervals to monitor the network performance.\n\n" +
			"**NOTE:** Automatic speedtests where not verified and tested on all UniFi controller versions due to limitations of controller used in acceptance testing. ",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"cron": schema.StringAttribute{
				MarkdownDescription: "Cron expression defining the schedule for automatic speedtests. Current UniFi OS controllers only accept schedules with minute `0`.",
				Optional:            true,
				Validators: []validator.String{
					validators.AutoSpeedtestCron(),
				},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the automatic speedtest is enabled.",
				Required:            true,
			},
		},
	}
}

func (a *autoSpeedtestResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	resp.Diagnostics.Append(a.checkClientConfigured()...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan autoSpeedtestModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	site := a.GetClient().ResolveSite(&plan)
	res, diags := a.applyAutoSpeedtestPlan(ctx, site, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Merge(ctx, res)
	plan.SetSite(site)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (a *autoSpeedtestResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.Append(a.checkClientConfigured()...)
	if resp.Diagnostics.HasError() {
		return
	}

	var plan autoSpeedtestModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	site := a.GetClient().ResolveSite(&plan)
	res, diags := a.applyAutoSpeedtestPlan(ctx, site, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.Merge(ctx, res)
	plan.SetSite(site)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
