// sws_regions — the regions this account can deploy into, from the platform itself, so a
// configuration never hard-codes a slug that does not exist (or one the caller cannot use).
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type RegionsDataSource struct{ client *Client }

type regionModel struct {
	ID      types.String `tfsdk:"id"`
	Label   types.String `tfsdk:"label"`
	Country types.String `tfsdk:"country"`
	Status  types.String `tfsdk:"status"`
	ETA     types.String `tfsdk:"eta"`
}

type RegionsDataModel struct {
	ID       types.String  `tfsdk:"id"`
	Current  types.String  `tfsdk:"current"`
	IDs      types.List    `tfsdk:"ids"`
	Regions  []regionModel `tfsdk:"regions"`
	Planned  []regionModel `tfsdk:"planned"`
	Included types.Bool    `tfsdk:"include_planned"`
}

func NewRegionsDataSource() datasource.DataSource { return &RegionsDataSource{} }

func (d *RegionsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_regions"
}

func (d *RegionsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError("internal", fmt.Sprintf("expected *Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func regionAttrs(desc string) schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed:            true,
		MarkdownDescription: desc,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "the region slug, e.g. `ng-abuja-1` — what you put in `provider \"sws\" { region = … }` or `X-Region`"},
				"label":   schema.StringAttribute{Computed: true, MarkdownDescription: "human name, e.g. Abuja"},
				"country": schema.StringAttribute{Computed: true},
				"status":  schema.StringAttribute{Computed: true, MarkdownDescription: "`live` or `planned`"},
				"eta":     schema.StringAttribute{Computed: true, MarkdownDescription: "`live`, or when a planned region is expected"},
			},
		},
	}
}

func (d *RegionsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Every Savannaa region, read from the platform. Use it instead of writing a slug by hand:\n\n" +
			"```hcl\ndata \"sws_regions\" \"all\" {}\n\noutput \"where\" { value = data.sws_regions.all.ids }\n\n" +
			"resource \"sws_network\" \"app\" {\n  name = \"app-net\"\n  # the provider's region applies; data.sws_regions.all.current names it\n}\n```",
		Attributes: map[string]schema.Attribute{
			"id":      schema.StringAttribute{Computed: true, MarkdownDescription: "always `regions` — this data source is a singleton"},
			"current": schema.StringAttribute{Computed: true, MarkdownDescription: "the region this provider is configured with"},
			"ids":     schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: "slugs of the live regions, in platform order"},
			"regions": regionAttrs("the regions you can deploy into now"),
			"planned": regionAttrs("regions on the roadmap — shown so a plan can be written ahead of time, NOT usable yet"),
			"include_planned": schema.BoolAttribute{Optional: true,
				MarkdownDescription: "kept for symmetry; `planned` is always populated"},
		},
	}
}

func (d *RegionsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg RegionsDataModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var got struct {
		Live []struct {
			ID      string `json:"id"`
			Label   string `json:"label"`
			Country string `json:"country"`
			Status  string `json:"status"`
			ETA     string `json:"eta"`
		} `json:"live"`
		Planned []struct {
			ID      string `json:"id"`
			Label   string `json:"label"`
			Country string `json:"country"`
			Status  string `json:"status"`
			ETA     string `json:"eta"`
		} `json:"planned"`
	}
	if err := d.client.Do("GET", "/api/regions/all", nil, &got); err != nil {
		resp.Diagnostics.AddError("list regions", err.Error())
		return
	}
	ids := make([]string, 0, len(got.Live))
	cfg.Regions = nil
	for _, r := range got.Live {
		ids = append(ids, r.ID)
		cfg.Regions = append(cfg.Regions, regionModel{ID: types.StringValue(r.ID), Label: types.StringValue(r.Label),
			Country: types.StringValue(r.Country), Status: types.StringValue(firstSet(r.Status, "live")), ETA: types.StringValue(firstSet(r.ETA, "live"))})
	}
	cfg.Planned = nil
	for _, r := range got.Planned {
		cfg.Planned = append(cfg.Planned, regionModel{ID: types.StringValue(r.ID), Label: types.StringValue(r.Label),
			Country: types.StringValue(r.Country), Status: types.StringValue(firstSet(r.Status, "planned")), ETA: types.StringValue(r.ETA)})
	}
	list, diags := types.ListValueFrom(ctx, types.StringType, ids)
	resp.Diagnostics.Append(diags...)
	cfg.IDs = list
	cfg.ID = types.StringValue("regions")
	cfg.Current = types.StringValue(d.client.Region)
	if cfg.Included.IsNull() {
		cfg.Included = types.BoolValue(true)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &cfg)...)
}
