// sws_cspm_findings — read the live CSPM posture (AWS Security Hub-style findings).
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CspmFindingsDataSource struct{ client *Client }

type cspmFinding struct {
	ControlID          types.String `tfsdk:"control_id"`
	Namespace          types.String `tfsdk:"namespace"`
	Name               types.String `tfsdk:"name"`
	Status             types.String `tfsdk:"status"`
	Severity           types.String `tfsdk:"severity"`
	SeverityNormalized types.Int64  `tfsdk:"severity_normalized"`
	Resource           types.String `tfsdk:"resource"`
	ResourceArn        types.String `tfsdk:"resource_arn"`
	Region             types.String `tfsdk:"region"`
	Benchmark          types.String `tfsdk:"benchmark"`
	BenchmarkControl   types.String `tfsdk:"benchmark_control"`
	BenchmarkArn       types.String `tfsdk:"benchmark_arn"`
	Reason             types.String `tfsdk:"reason"`
}

type CspmFindingsModel struct {
	StatusFilter types.String  `tfsdk:"status_filter"`
	Findings     []cspmFinding `tfsdk:"findings"`
}

func NewCspmFindingsDataSource() datasource.DataSource { return &CspmFindingsDataSource{} }

func (d *CspmFindingsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cspm_findings"
}

func (d *CspmFindingsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *CspmFindingsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Live CSPM posture findings (AWS Security Hub-style), evaluated in real time. Each finding carries the Savannaa-namespaced control id plus the canonical standard control it maps to and its standard ARN.",
		Attributes: map[string]schema.Attribute{
			"status_filter": schema.StringAttribute{Optional: true, MarkdownDescription: "If set, only findings with this status (PASSED/FAILED/WARNING/NOT_AVAILABLE/SUPPRESSED/DISABLED)."},
			"findings": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
					"control_id":          schema.StringAttribute{Computed: true},
					"namespace":           schema.StringAttribute{Computed: true},
					"name":                schema.StringAttribute{Computed: true},
					"status":              schema.StringAttribute{Computed: true},
					"severity":            schema.StringAttribute{Computed: true},
					"severity_normalized": schema.Int64Attribute{Computed: true},
					"resource":            schema.StringAttribute{Computed: true},
					"resource_arn":        schema.StringAttribute{Computed: true},
					"region":              schema.StringAttribute{Computed: true},
					"benchmark":           schema.StringAttribute{Computed: true},
					"benchmark_control":   schema.StringAttribute{Computed: true},
					"benchmark_arn":       schema.StringAttribute{Computed: true},
					"reason":              schema.StringAttribute{Computed: true},
				}},
			},
		},
	}
}

func (d *CspmFindingsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var cfg CspmFindingsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var out struct {
		Checks []struct {
			ControlID          string `json:"control_id"`
			Namespace          string `json:"namespace"`
			Name               string `json:"name"`
			Status             string `json:"status"`
			Severity           string `json:"severity"`
			SeverityNormalized int64  `json:"severity_normalized"`
			Resource           string `json:"resource"`
			ResourceArn        string `json:"resource_arn"`
			Region             string `json:"region"`
			Benchmark          string `json:"benchmark"`
			BenchmarkControl   string `json:"benchmark_control"`
			BenchmarkArn       string `json:"benchmark_arn"`
			Reason             string `json:"reason"`
		} `json:"checks"`
	}
	if err := d.client.Do("GET", "/api/security/cspm/checks", nil, &out); err != nil {
		resp.Diagnostics.AddError("read cspm findings", err.Error())
		return
	}
	filter := cfg.StatusFilter.ValueString()
	cfg.Findings = nil
	for _, c := range out.Checks {
		if filter != "" && c.Status != filter {
			continue
		}
		cfg.Findings = append(cfg.Findings, cspmFinding{
			ControlID:          types.StringValue(c.ControlID),
			Namespace:          types.StringValue(c.Namespace),
			Name:               types.StringValue(c.Name),
			Status:             types.StringValue(c.Status),
			Severity:           types.StringValue(c.Severity),
			SeverityNormalized: types.Int64Value(c.SeverityNormalized),
			Resource:           types.StringValue(c.Resource),
			ResourceArn:        types.StringValue(c.ResourceArn),
			Region:             types.StringValue(c.Region),
			Benchmark:          types.StringValue(c.Benchmark),
			BenchmarkControl:   types.StringValue(c.BenchmarkControl),
			BenchmarkArn:       types.StringValue(c.BenchmarkArn),
			Reason:             types.StringValue(c.Reason),
		})
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, cfg)...)
}
