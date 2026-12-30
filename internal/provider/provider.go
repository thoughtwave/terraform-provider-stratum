package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &StratumProvider{}
var _ provider.ProviderWithFunctions = &StratumProvider{}

type StratumProvider struct {
	version string
}

type StratumProviderModel struct {
	APIURL types.String `tfsdk:"api_url"`
	APIKey types.String `tfsdk:"api_key"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &StratumProvider{version: version}
	}
}

func (p *StratumProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "stratum"
	resp.Version = p.version
}

func (p *StratumProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Interact with the Stratum multi-cloud control plane API.",
		Attributes: map[string]schema.Attribute{
			"api_url": schema.StringAttribute{
				Description: "Stratum API base URL. Defaults to STRATUM_API_URL env var.",
				Optional:    true,
			},
			"api_key": schema.StringAttribute{
				Description: "Stratum API key (stratum_xxx). Defaults to STRATUM_API_KEY env var.",
				Optional:    true,
				Sensitive:   true,
			},
		},
	}
}

func (p *StratumProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config StratumProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	apiURL := os.Getenv("STRATUM_API_URL")
	if !config.APIURL.IsNull() && !config.APIURL.IsUnknown() {
		apiURL = config.APIURL.ValueString()
	}
	if apiURL == "" {
		apiURL = "http://localhost:4000"
	}

	apiKey := os.Getenv("STRATUM_API_KEY")
	if !config.APIKey.IsNull() && !config.APIKey.IsUnknown() {
		apiKey = config.APIKey.ValueString()
	}
	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing Stratum API Key",
			"Set api_key in the provider block or STRATUM_API_KEY env var.",
		)
		return
	}

	client := NewClient(apiURL, apiKey)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *StratumProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewInstanceResource,
		NewProviderResource,
	}
}

func (p *StratumProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProvidersDataSource,
		NewInstancesDataSource,
		NewInstanceDataSource,
	}
}

func (p *StratumProvider) Functions(_ context.Context) []func() function.Function {
	return []func() function.Function{}
}
