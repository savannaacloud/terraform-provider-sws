// sws_cspm_suppression — suppress a specific CSPM finding with a reason.
package provider

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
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

// Read refreshes from the API so a suppression restored in the console leaves state,
// and so `terraform import` can fill the reason instead of planning a change.
func (r *CspmSuppressionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CspmSuppressionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cid, arn := state.ControlID.ValueString(), state.ResourceArn.ValueString()
	if cid == "" || arn == "" { // imported: the id is "<control_id>|<resource_arn>"
		if parts := strings.SplitN(state.ID.ValueString(), "|", 2); len(parts) == 2 {
			cid, arn = parts[0], parts[1]
		}
	}
	var rows []struct {
		ControlID   string `json:"control_id"`
		ResourceArn string `json:"resource_arn"`
		Reason      string `json:"reason"`
	}
	q := "?control_id=" + url.QueryEscape(cid) + "&resource_arn=" + url.QueryEscape(arn)
	if err := r.client.Do("GET", "/api/security/cspm/suppressions"+q, nil, &rows); err != nil {
		resp.Diagnostics.AddError("read suppression", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.State.RemoveResource(ctx) // restored outside Terraform
		return
	}
	state.ID = types.StringValue(rows[0].ControlID + "|" + rows[0].ResourceArn)
	state.ControlID = types.StringValue(rows[0].ControlID)
	state.ResourceArn = types.StringValue(rows[0].ResourceArn)
	state.Reason = types.StringValue(rows[0].Reason)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// ImportState adopts a suppression made in the console. Import id: "<control_id>|<resource_arn>".
func (r *CspmSuppressionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "|", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("invalid import id", "expected \"<control_id>|<resource_arn>\", e.g. SAV-EBS.1|arn:savannaa:compute:ng-abuja-1:…:instance/2f1b3a4c")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("control_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_arn"), parts[1])...)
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
