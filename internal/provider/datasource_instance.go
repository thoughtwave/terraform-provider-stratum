package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &InstanceDataSource{}

// InstanceDataSource is the singular data source: data "stratum_instance" "x" { id = "..." }
// It fetches a single instance by its Stratum ID and exposes its attributes read-only.
type InstanceDataSource struct {
	client *StratumClient
}

func NewInstanceDataSource() datasource.DataSource {
	return &InstanceDataSource{}
}

// InstanceDataSourceModel is the read-only state model for a single stratum_instance data source.
type InstanceDataSourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Status             types.String `tfsdk:"status"`
	Region             types.String `tfsdk:"region"`
	ProviderCredID     types.String `tfsdk:"provider_cred_id"`
	ProviderResourceID types.String `tfsdk:"provider_resource_id"`
	CreatedAt          types.String `tfsdk:"created_at"`
	UpdatedAt          types.String `tfsdk:"updated_at"`
}

func (d *InstanceDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance"
}

func (d *InstanceDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Fetches a single Stratum compute instance by its ID. Use this to reference instances not managed by this Terraform configuration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:    true,
				Description: "The Stratum instance ID to look up.",
			},
			"name": schema.StringAttribute{
				Computed:    true,
				Description: "Instance name.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Current instance status (running, stopped, pending, error, etc).",
			},
			"region": schema.StringAttribute{
				Computed:    true,
				Description: "Region or node the instance is deployed to.",
			},
			"provider_cred_id": schema.StringAttribute{
				Computed:    true,
				Description: "ID of the provider credential used by this instance.",
			},
			"provider_resource_id": schema.StringAttribute{
				Computed:    true,
				Description: "Provider-native resource ID (e.g. node/qemu/vmid for Proxmox, droplet ID for DigitalOcean).",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Timestamp when the instance was created in Stratum.",
			},
			"updated_at": schema.StringAttribute{
				Computed:    true,
				Description: "Timestamp of the last update to the instance record.",
			},
		},
	}
}

func (d *InstanceDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*StratumClient)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected provider data type",
			fmt.Sprintf("expected *StratumClient, got %T", req.ProviderData),
		)
		return
	}
	d.client = client
}

func (d *InstanceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config InstanceDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	inst, err := d.client.GetInstance(config.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Failed to read instance",
			fmt.Sprintf("Could not fetch instance %q: %s", config.ID.ValueString(), err),
		)
		return
	}

	config.ID = types.StringValue(inst.ID)
	config.Name = types.StringValue(inst.Name)
	config.Status = types.StringValue(inst.Status)
	config.Region = types.StringValue(inst.Region)
	config.ProviderCredID = types.StringValue(inst.ProviderCredID)
	config.ProviderResourceID = types.StringValue(inst.ProviderResourceID)
	config.CreatedAt = types.StringValue(inst.CreatedAt)
	config.UpdatedAt = types.StringValue(inst.UpdatedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
