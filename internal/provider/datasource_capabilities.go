package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type capabilitiesSource struct{ client *client }

func NewCapabilitiesDataSource() datasource.DataSource { return &capabilitiesSource{} }
func (d *capabilitiesSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_capabilities"
}
func (d *capabilitiesSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSourceClient(req, resp)
}
func (d *capabilitiesSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Description: "Reports the server edition and availability of configurable features.", Attributes: map[string]schema.Attribute{
		"edition": schema.StringAttribute{Computed: true},
		"capabilities": schema.MapNestedAttribute{Computed: true, Description: "Features keyed by name.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"state":  schema.StringAttribute{Computed: true, Description: "available, not_configured or unavailable_in_edition."},
			"detail": schema.StringAttribute{Computed: true},
		}}},
	}}
}

type capabilityModel struct {
	State  types.String `tfsdk:"state"`
	Detail types.String `tfsdk:"detail"`
}
type capabilitiesModel struct {
	Edition      types.String               `tfsdk:"edition"`
	Capabilities map[string]capabilityModel `tfsdk:"capabilities"`
}

func (d *capabilitiesSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	result, err := d.client.get(ctx, "/api/v1/capabilities")
	if err != nil {
		resp.Diagnostics.AddError("Read capabilities failed", err.Error())
		return
	}
	model := capabilitiesModel{Edition: types.StringValue(strFromMap(result, "edition")), Capabilities: map[string]capabilityModel{}}
	for _, c := range mapSliceFromMap(result, "capabilities") {
		model.Capabilities[strFromMap(c, "name")] = capabilityModel{State: types.StringValue(strFromMap(c, "state")), Detail: types.StringValue(strFromMap(c, "detail"))}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
