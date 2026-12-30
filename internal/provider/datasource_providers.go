package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &ProvidersDataSource{}

type ProvidersDataSource struct {
	client *StratumClient
}

func NewProvidersDataSource() datasource.DataSource {
	return &ProvidersDataSource{}
}

type ProvidersDataSourceModel struct {
	TypeFilter types.String `tfsdk:"type"`
	Providers  types.List   `tfsdk:"providers"`
}

var providerObjectType = types.ObjectType{
	AttrTypes: map[string]attr.Type{
		"id":     types.StringType,
		"name":   types.StringType,
		"type":   types.StringType,
		"status": types.StringType,
	},
}

func (d *ProvidersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_providers"
}

func (d *ProvidersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Lists all provider credentials registered in Stratum. Use to reference existing providers by name or type.",
		Attributes: map[string]schema.Attribute{
			"type": schema.StringAttribute{
				Optional:    true,
				Description: "Filter by provider type (proxmox, digitalocean, aws, etc). Omit to list all.",
			},
			"providers": schema.ListNestedAttribute{
				Computed:    true,
				Description: "List of matching provider credentials.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id":     schema.StringAttribute{Computed: true},
						"name":   schema.StringAttribute{Computed: true},
						"type":   schema.StringAttribute{Computed: true},
						"status": schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func (d *ProvidersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *ProvidersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config ProvidersDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	creds, err := d.client.ListProviderCreds()
	if err != nil {
		resp.Diagnostics.AddError("Failed to list providers", err.Error())
		return
	}

	typeFilter := config.TypeFilter.ValueString()

	var items []attr.Value
	for _, c := range creds {
		if typeFilter != "" && c.Type != typeFilter {
			continue
		}
		obj, diags := types.ObjectValue(providerObjectType.AttrTypes, map[string]attr.Value{
			"id":     types.StringValue(c.ID),
			"name":   types.StringValue(c.Name),
			"type":   types.StringValue(c.Type),
			"status": types.StringValue(c.Status),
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

	list, diags := types.ListValue(providerObjectType, items)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	config.Providers = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &config)...)
}
