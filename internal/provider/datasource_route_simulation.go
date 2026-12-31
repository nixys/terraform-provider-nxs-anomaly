package provider

import (
	"context"
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"net/url"
)

type routeSimulationSource struct{ client *client }

func NewRouteSimulationDataSource() datasource.DataSource { return &routeSimulationSource{} }
func (d *routeSimulationSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_route_simulation"
}
func (d *routeSimulationSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSourceClient(req, resp)
}
func (d *routeSimulationSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Simulates a saved integration without delivery. Requires a global administrator.", Attributes: map[string]schema.Attribute{
		"integration_id": schema.StringAttribute{Required: true},
		"request":        schema.StringAttribute{Required: true, Sensitive: true, Description: "JSON object with event and RFC3339 at. Optional until (within 24 hours), candidate_chain_id, status, fail_first and training. Use synthetic data as Terraform stores this request."},
		"route_id":       schema.StringAttribute{Computed: true},
		"route_reason":   schema.StringAttribute{Computed: true},
		"chain_id":       schema.StringAttribute{Computed: true},
		"samples":        schema.StringAttribute{Computed: true, Description: "JSON timeline with current and candidate events."},
		"versions":       schema.MapAttribute{Computed: true, ElementType: types.StringType},
	}}
}

type simulationModel struct {
	IntegrationID types.String `tfsdk:"integration_id"`
	Request       types.String `tfsdk:"request"`
	RouteID       types.String `tfsdk:"route_id"`
	Reason        types.String `tfsdk:"route_reason"`
	ChainID       types.String `tfsdk:"chain_id"`
	Samples       types.String `tfsdk:"samples"`
	Versions      types.Map    `tfsdk:"versions"`
}

func (d *routeSimulationSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model simulationModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var input map[string]any
	if json.Unmarshal([]byte(model.Request.ValueString()), &input) != nil || input == nil {
		resp.Diagnostics.AddError("Invalid simulation request", "Supply a JSON object with event and at.")
		return
	}
	result, err := d.client.post(ctx, "/api/v1/routes/simulate/"+url.PathEscape(model.IntegrationID.ValueString()), input)
	if err != nil {
		resp.Diagnostics.AddError("Route simulation failed", err.Error())
		return
	}
	model.RouteID = types.StringValue(strFromMap(result, "route_id"))
	model.Reason = types.StringValue(strFromMap(result, "route_reason"))
	model.ChainID = types.StringValue(strFromMap(result, "chain_id"))
	model.Samples = readJSONAttribute(result["samples"])
	raw, _ := result["versions"].(map[string]any)
	values := map[string]string{}
	for k := range raw {
		values[k] = strFromMap(raw, k)
	}
	versions, diags := types.MapValueFrom(ctx, types.StringType, values)
	resp.Diagnostics.Append(diags...)
	model.Versions = versions
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	}
}
