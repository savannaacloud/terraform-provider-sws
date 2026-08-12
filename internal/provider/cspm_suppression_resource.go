// sws_cspm_suppression — suppress a specific CSPM finding with a reason.
package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CspmSuppressionResource struct{ client *Client }

type CspmSuppressionModel struct {
	ID          types.String `tfsdk:"id"`
	ControlID   types.String `tfsdk:"control_id"`
	ResourceArn types.String `tfsdk:"resource_arn"`
	Reason      types.String `tfsdk:"reason"`
}

func NewCspmSuppressionResource() resource.Resource { return &CspmSuppressionResource{} }

func (r *CspmSuppressionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cspm_suppression"
}

func (r *CspmSuppressionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError("internal", fmt.Sprintf("expected *Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *CspmSuppressionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replace := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	resp.Schema = schema.Schema{
		MarkdownDescription: "Suppress a specific CSPM finding (AWS Security Hub Workflow.Status=SUPPRESSED) with a required reason. Excluded from the score; persists across scans; destroying the resource restores the finding.",
		Attributes: map[string]schema.Attribute{
			"id":           schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"control_id":   schema.StringAttribute{Required: true, PlanModifiers: replace, MarkdownDescription: "Savannaa control id, e.g. SAV-SG.1."},
			"resource_arn": schema.StringAttribute{Required: true, PlanModifiers: replace, MarkdownDescription: "The finding's resource ARN."},
			"reason":       schema.StringAttribute{Required: true, MarkdownDescription: "Why the finding is accepted (required)."},
		},
	}
}

func (r *CspmSuppressionResource) suppress(m *CspmSuppressionModel) error {
	return r.client.Do("POST", "/api/security/cspm/suppress", map[string]any{
		"control_id":   m.ControlID.ValueString(),
		"resource_arn": m.ResourceArn.ValueString(),
		"reason":       m.Reason.ValueString(),
	}, nil)
}

func (r *CspmSuppressionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CspmSuppressionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.suppress(&plan); err != nil {
		resp.Diagnostics.AddError("suppress finding", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.ControlID.ValueString() + "|" + plan.ResourceArn.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *CspmSuppressionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CspmSuppressionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *CspmSuppressionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CspmSuppressionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.suppress(&plan); err != nil {
		resp.Diagnostics.AddError("re-suppress finding", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.ControlID.ValueString() + "|" + plan.ResourceArn.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *CspmSuppressionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CspmSuppressionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Do("POST", "/api/security/cspm/restore", map[string]any{
		"control_id":   state.ControlID.ValueString(),
		"resource_arn": state.ResourceArn.ValueString(),
	}, nil); err != nil {
		resp.Diagnostics.AddError("restore finding", err.Error())
	}
}
