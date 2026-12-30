package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &InstancesDataSource{}

type InstancesDataSource struct {
	client *StratumClient
}

func NewInstancesDataSource() datasource.DataSource {
	return &InstancesDataSource{}
}

type InstancesDataSourceModel struct {
	ProviderCredID types.String `tfsdk:"provider_cred_id"`
	StatusFilter   types.String `tfsdk:"status"`
	Instances      types.List   `tfsdk:"instances"`
}

var instanceObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"id":                   types.StringType,
		"name":                 types.StringType,
		"status":               types.StringType,
		"region":               types.StringType,
		"provider_cred_id":     types.StringType,
		"provider_resource_id": types.StringType,
		"created_at":           types.StringType,
	},
}

func (d *InstancesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instances"
}

func (d *InstancesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists compute instances managed by Stratum. Useful for referencing existing instances or building inventories.",
		Attributes: map[string]schema.Attribute{
			"provider_cred_id": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by provider credential ID. Omit to list all.",
			},
			"status": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by status (running, stopped, pending, error). Omit to list all.",
			},
			"instances": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of matching instances.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":                   schema.StringAttribute{Computed: true},
						"name":                 schema.StringAttribute{Computed: true},
						"status":               schema.StringAttribute{Computed: true},
						"region":               schema.StringAttribute{Computed: true},
						"provider_cred_id":     schema.StringAttribute{Computed: true},
						"provider_resource_id": schema.StringAttribute{Computed: true},
						"created_at":           schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *InstancesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*StratumClient)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("expected *StratumClient, got %T", req.ProviderData))
		return
	}
	d.client = client
}

func (d *InstancesDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config InstancesDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	instances, err := d.client.ListInstances(config.ProviderCredID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Failed to list instances", err.Error())
		return
	}

	statusFilter := config.StatusFilter.ValueString()

	var items []attr.Value
	for _, inst := range instances {
		if statusFilter != "" && inst.Status != statusFilter {
			continue
		}
		obj, diags := types.ObjectValue(instanceObjectType.AttrTypes, map[string]attr.Value{
			"id":                   types.StringValue(inst.ID),
			"name":                 types.StringValue(inst.Name),
			"status":               types.StringValue(inst.Status),
			"region":               types.StringValue(inst.Region),
			"provider_cred_id":     types.StringValue(inst.ProviderCredID),
			"provider_resource_id": types.StringValue(inst.ProviderResourceID),
			"created_at":           types.StringValue(inst.CreatedAt),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		items = append(items, obj)
	}

	if items == nil {
		items = []attr.Value{}
	}

	list, diags := types.ListValue(instanceObjectType, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.Instances = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
