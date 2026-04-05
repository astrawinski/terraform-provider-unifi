package settings

import (
	"context"
	"fmt"
	ut "github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/types"
	"github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/utils"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/base"
	"github.com/astrawinski/terraform-provider-unifi/provider/internal/provider/validators"
	"github.com/astrawinski/terraform-provider-unifi/sdk/unifi"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type localeModel struct {
	base.Model
	Timezone types.String `tfsdk:"timezone"`
}

func (d *localeModel) AsUnifiModel(_ context.Context) (interface{}, diag.Diagnostics) {
	diags := diag.Diagnostics{}

	model := &unifi.SettingLocale{
		ID:       d.ID.ValueString(),
		Timezone: d.Timezone.ValueString(),
	}

	return model, diags
}

func (d *localeModel) Merge(_ context.Context, other interface{}) diag.Diagnostics {
	diags := diag.Diagnostics{}

	model, ok := other.(*unifi.SettingLocale)
	if !ok {
		diags.AddError("Cannot merge", "Cannot merge type that is not *unifi.SettingLocale")
		return diags
	}

	d.ID = types.StringValue(model.ID)
	d.Timezone = types.StringValue(model.Timezone)

	return diags
}

var (
	_ base.ResourceModel               = &localeModel{}
	_ resource.Resource                = &localeResource{}
	_ resource.ResourceWithConfigure   = &localeResource{}
	_ resource.ResourceWithImportState = &localeResource{}
)

type localeResource struct {
	*base.GenericResource[*localeModel]
}

func checkLocaleUnsupportedError(err error) error {
	if utils.IsServerErrorContains(err, "api.err.NoEdit") {
		return fmt.Errorf("locale updates are not editable on this controller API path")
	}
	return err
}

func (r *localeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages locale settings for a UniFi site.\n\n" +
			"Current UniFi OS console controllers may expose this setting through the getter path while rejecting updates with `api.err.NoEdit`.",
		Attributes: map[string]schema.Attribute{
			"id":   ut.ID(),
			"site": ut.SiteAttribute(),
			"timezone": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Timezone for the UniFi controller, e.g., `America/Los_Angeles`",
				Validators: []validator.String{
					validators.Timezone(),
				},
			},
		},
	}
}

func NewLocaleResource() resource.Resource {
	r := &localeResource{}
	r.GenericResource = NewSettingResource(
		"unifi_setting_locale",
		func() *localeModel { return &localeModel{} },
		func(ctx context.Context, client *base.Client, site string) (interface{}, error) {
			return client.GetSettingLocale(ctx, site)
		},
		func(ctx context.Context, client *base.Client, site string, body interface{}) (interface{}, error) {
			res, err := client.UpdateSettingLocale(ctx, site, body.(*unifi.SettingLocale))
			if err != nil {
				return nil, checkLocaleUnsupportedError(err)
			}
			return res, nil
		},
	)
	return r
}
