package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ProviderResource{}
var _ resource.ResourceWithImportState = &ProviderResource{}

type ProviderResource struct {
	client *StratumClient
}

func NewProviderResource() resource.Resource {
	return &ProviderResource{}
}

type ProviderResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Type        types.String `tfsdk:"type"`
	Credentials types.String `tfsdk:"credentials"`
	Status      types.String `tfsdk:"status"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (r *ProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_provider"
}

func (r *ProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a cloud provider credential in Stratum. Credentials are encrypted at rest.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Stratum provider credential ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable name for this provider credential.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Provider type: proxmox, digitalocean, aws, openstack, or thoughtwave.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"credentials": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "JSON-encoded provider credentials (e.g. jsonencode({token = var.do_token})).",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Credential validation status (active, invalid, unchecked).",
			},
			"created_at": schema.StringAttribute{
				Computed: true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				Computed: true,
			},
		},
	}
}

func (r *ProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*StratumClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *StratumClient, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *ProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ProviderResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Parse credentials JSON
	var creds map[string]interface{}
	if err := json.Unmarshal([]byte(plan.Credentials.ValueString()), &creds); err != nil {
		resp.Diagnostics.AddError("Invalid credentials JSON", fmt.Sprintf("credentials must be valid JSON: %s", err))
		return
	}

	prov, err := r.client.CreateProvider(plan.Name.ValueString(), plan.Type.ValueString(), creds)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create provider", err.Error())
		return
	}

	populateProviderState(&plan, prov)
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *ProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ProviderResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	prov, err := r.client.GetProvider(state.ID.ValueString())
	if err != nil {
		resp.State.RemoveResource(ctx)
		return
	}

	// Preserve credentials in state (Stratum never returns them)
	populateProviderState(&state, prov)
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *ProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ProviderResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := map[string]interface{}{
		"name": plan.Name.ValueString(),
	}

	// Re-send credentials if they changed
	if plan.Credentials.ValueString() != state.Credentials.ValueString() {
		var creds map[string]interface{}
		if err := json.Unmarshal([]byte(plan.Credentials.ValueString()), &creds); err != nil {
			resp.Diagnostics.AddError("Invalid credentials JSON", err.Error())
			return
		}
		updateReq["credentials"] = creds
	}

	prov, err := r.client.UpdateProvider(state.ID.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update provider", err.Error())
		return
	}

	plan.ID = state.ID
	plan.CreatedAt = state.CreatedAt
	populateProviderState(&plan, prov)
	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *ProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ProviderResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteProvider(state.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Failed to delete provider", err.Error())
		return
	}
}

func (r *ProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	prov, err := r.client.GetProvider(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Import failed", err.Error())
		return
	}
	var state ProviderResourceModel
	populateProviderState(&state, prov)
	// credentials can't be imported (never returned by API) — set empty JSON
	state.Credentials = types.StringValue("{}")
	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func populateProviderState(state *ProviderResourceModel, p *ProviderCredential) {
	state.ID = types.StringValue(p.ID)
	state.Name = types.StringValue(p.Name)
	state.Type = types.StringValue(p.Type)
	state.Status = types.StringValue(p.Status)
	if p.CreatedAt != "" {
		state.CreatedAt = types.StringValue(p.CreatedAt)
	}
	if p.UpdatedAt != "" {
		state.UpdatedAt = types.StringValue(p.UpdatedAt)
	}
}
