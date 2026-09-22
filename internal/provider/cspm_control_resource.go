// sws_cspm_control — disable an entire CSPM control with a reason.
package provider

import (
	"context"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type CspmControlResource struct{ client *Client }

type CspmControlModel struct {
	ID        types.String `tfsdk:"id"`
	ControlID types.String `tfsdk:"control_id"`
	Reason    types.String `tfsdk:"reason"`
}

func NewCspmControlResource() resource.Resource { return &CspmControlResource{} }

func (r *CspmControlResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_cspm_control"
}

func (r *CspmControlResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *CspmControlResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Disable an entire CSPM control (stops per-resource findings; excluded from the score) with a required reason. Destroying the resource re-enables it.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
			"control_id": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, MarkdownDescription: "Savannaa control id, e.g. SAV-EBS.1."},
			"reason":     schema.StringAttribute{Required: true, MarkdownDescription: "Why the control is disabled (required)."},
		},
	}
}

func (r *CspmControlResource) disable(m *CspmControlModel) error {
	return r.client.Do("POST", "/api/security/cspm/disable-control", map[string]any{
		"control_id": m.ControlID.ValueString(),
		"reason":     m.Reason.ValueString(),
	}, nil)
}

func (r *CspmControlResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan CspmControlModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.disable(&plan); err != nil {
		resp.Diagnostics.AddError("disable control", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.ControlID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

// Read refreshes from the API: a control somebody re-enabled in the console leaves
// state, and the reason is read back so `terraform import` yields a clean plan.
func (r *CspmControlResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state CspmControlModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	cid := state.ControlID.ValueString()
	if cid == "" {
		cid = state.ID.ValueString()
	}
	var rows []struct {
		ControlID string `json:"control_id"`
		Reason    string `json:"reason"`
	}
	if err := r.client.Do("GET", "/api/security/cspm/disabled-controls?control_id="+url.QueryEscape(cid), nil, &rows); err != nil {
		resp.Diagnostics.AddError("read disabled control", err.Error())
		return
	}
	if len(rows) == 0 {
		resp.State.RemoveResource(ctx) // re-enabled outside Terraform
		return
	}
	state.ID = types.StringValue(rows[0].ControlID)
	state.ControlID = types.StringValue(rows[0].ControlID)
	state.Reason = types.StringValue(rows[0].Reason)
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

// ImportState adopts a control disabled in the console: the import id IS the control id.
func (r *CspmControlResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("control_id"), req.ID)...)
}

func (r *CspmControlResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan CspmControlModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.disable(&plan); err != nil {
		resp.Diagnostics.AddError("re-disable control", err.Error())
		return
	}
	plan.ID = types.StringValue(plan.ControlID.ValueString())
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *CspmControlResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state CspmControlModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Do("POST", "/api/security/cspm/enable-control", map[string]any{
		"control_id": state.ControlID.ValueString(),
	}, nil); err != nil {
		resp.Diagnostics.AddError("enable control", err.Error())
	}
}
