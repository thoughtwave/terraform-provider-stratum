package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/mapplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &InstanceResource{}
var _ resource.ResourceWithImportState = &InstanceResource{}

type InstanceResource struct {
	client *StratumClient
}

func NewInstanceResource() resource.Resource {
	return &InstanceResource{}
}

// InstanceResourceModel is the Terraform state model for stratum_instance.
type InstanceResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	ProviderCredID     types.String `tfsdk:"provider_cred_id"`
	Name               types.String `tfsdk:"name"`
	Region             types.String `tfsdk:"region"`
	Size               types.String `tfsdk:"size"`
	Image              types.String `tfsdk:"image"`
	SSHKeys            types.List   `tfsdk:"ssh_keys"`
	ProviderOptions    types.Map    `tfsdk:"provider_options"`
	Status             types.String `tfsdk:"status"`
	ProviderResourceID types.String `tfsdk:"provider_resource_id"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
}

func (r *InstanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance"
}

func (r *InstanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a compute instance via the Stratum API.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Stratum resource ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"provider_cred_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the provider credential to use.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Instance name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"region": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Region / node to deploy to.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"size": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Instance size / type.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"image": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "OS image to use.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ssh_keys": schema.ListAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "SSH key IDs to inject.",
			},
			"provider_options": schema.MapAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Provider-specific options (e.g. templateId for Proxmox).",
				PlanModifiers: []planmodifier.Map{
					mapplanmodifier.RequiresReplace(),
				},
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Instance status (running, stopped, pending, etc).",
			},
			"provider_resource_id": schema.StringAttribute{
				Computed:    true,
				Description: "Provider-native resource ID (e.g. node/qemu/vmid for Proxmox).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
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

func (r *InstanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *InstanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan InstanceResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Build SSH keys list
	var sshKeys []string
	if !plan.SSHKeys.IsNull() && !plan.SSHKeys.IsUnknown() {
		diags = plan.SSHKeys.ElementsAs(ctx, &sshKeys, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	// Build provider_options map
	var providerOpts map[string]interface{}
	if !plan.ProviderOptions.IsNull() && !plan.ProviderOptions.IsUnknown() {
		rawMap := make(map[string]string)
		diags = plan.ProviderOptions.ElementsAs(ctx, &rawMap, false)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		providerOpts = make(map[string]interface{}, len(rawMap))
		for k, v := range rawMap {
			providerOpts[k] = v
		}
	}

	createReq := CreateInstanceRequest{
		ProviderCredID:  plan.ProviderCredID.ValueString(),
		Name:            plan.Name.ValueString(),
		Region:          plan.Region.ValueString(),
		Size:            plan.Size.ValueString(),
		Image:           plan.Image.ValueString(),
		SSHKeys:         sshKeys,
		ProviderOptions: providerOpts,
	}

	createResp, err := r.client.CreateInstance(createReq)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create instance", err.Error())
		return
	}

	// Wait for the async task to complete
	_, err = r.client.WaitForTask(createResp.TaskID)
	if err != nil {
		resp.Diagnostics.AddError("Instance creation task failed", err.Error())
		return
	}

	// Fetch the created instance
	inst, err := r.client.GetInstance(createResp.ResourceID)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read created instance", err.Error())
		return
	}

	populateState(ctx, &plan, inst)
	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *InstanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state InstanceResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	inst, err := r.client.GetInstance(state.ID.ValueString())
	if err != nil {
		// 404 → remove from state
		resp.State.RemoveResource(ctx)
		return
	}

	populateState(ctx, &state, inst)
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *InstanceResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	// All mutable attributes use RequiresReplace, so Update is never called.
	resp.Diagnostics.AddError("Update not supported", "All instance attributes require replacement.")
}

func (r *InstanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state InstanceResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	deleteResp, err := r.client.DeleteInstance(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to delete instance", err.Error())
		return
	}

	_, err = r.client.WaitForTask(deleteResp.TaskID)
	if err != nil {
		resp.Diagnostics.AddError("Instance deletion task failed", err.Error())
		return
	}
}

func (r *InstanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	inst, err := r.client.GetInstance(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Import failed", err.Error())
		return
	}
	var state InstanceResourceModel
	populateState(ctx, &state, inst)
	diags := resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

// populateState maps an Instance API response onto the Terraform state model.
// It never overwrites provider_options that was already set by the user — the API
// never returns those values, so we preserve whatever is already in state.
func populateState(_ context.Context, state *InstanceResourceModel, inst *Instance) {
	state.ID = types.StringValue(inst.ID)
	state.Name = types.StringValue(inst.Name)
	state.Status = types.StringValue(inst.Status)
	state.Region = types.StringValue(inst.Region)
	state.ProviderCredID = types.StringValue(inst.ProviderCredID)
	state.ProviderResourceID = types.StringValue(inst.ProviderResourceID)
	state.CreatedAt = types.StringValue(inst.CreatedAt)
	state.UpdatedAt = types.StringValue(inst.UpdatedAt)

	// Populate size/image from config map if available (API echoes back what was sent).
	if inst.Config != nil {
		if v, ok := inst.Config["size"].(string); ok && v != "" {
			state.Size = types.StringValue(v)
		}
		if v, ok := inst.Config["image"].(string); ok && v != "" {
			state.Image = types.StringValue(v)
		}
	}

	// Only populate provider_options from provider_data during import (when it's null/unknown).
	// During normal Create/Read we preserve whatever the user specified in config.
	if (state.ProviderOptions.IsNull() || state.ProviderOptions.IsUnknown()) &&
		inst.ProviderData != nil && len(inst.ProviderData) > 0 {
		b, _ := json.Marshal(inst.ProviderData)
		state.ProviderOptions = types.MapValueMust(types.StringType, map[string]attr.Value{
			"_provider_data": types.StringValue(string(b)),
		})
	}
}
