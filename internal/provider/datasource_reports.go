package provider

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type reportSource struct {
	client                   *client
	name, description, input string
	fields                   []string
}

func NewRouteDebugDataSource() datasource.DataSource {
	return &reportSource{name: "route_debug", description: "Preview routing and notifications without delivery. Use synthetic data. Terraform stores the input and results.", input: "integration_key", fields: []string{"route", "notification_preview", "pipeline", "incident_preview", "coordinator", "result"}}
}

func NewServiceMapDataSource() datasource.DataSource {
	return &reportSource{name: "service_map", description: "Service topology and incident correlations for one team. Requires a user session.", input: "team_id", fields: []string{"nodes", "edges", "relations", "incidents", "clusters"}}
}

func NewScheduleOverridesDataSource() datasource.DataSource {
	return &reportSource{name: "schedule_overrides", description: "Lists the overrides returned by a schedule.", input: "schedule_id"}
}

func (d *reportSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.name
}

func (d *reportSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureDataSourceClient(req, resp)
}

var overrideFields = []string{"id", "user_id", "start_at", "until", "reason", "created_at", "updated_at", "created_by", "updated_by"}

func (d *reportSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	debug := d.name == "route_debug"
	a := map[string]schema.Attribute{d.input: schema.StringAttribute{Required: true, Sensitive: debug}}
	for _, k := range d.fields {
		a[k] = schema.StringAttribute{Computed: true, Sensitive: debug, Description: "JSON value. Decode with jsondecode()."}
	}
	if debug {
		a["request"] = schema.StringAttribute{Required: true, Sensitive: true, Description: "JSON object with the incoming event payload."}
		for _, k := range []string{"message_preview", "dedupe_key"} {
			a[k] = schema.StringAttribute{Computed: true, Sensitive: true}
		}
	}
	if d.name == "schedule_overrides" {
		fields := map[string]schema.Attribute{}
		for _, k := range overrideFields {
			fields[k] = schema.StringAttribute{Computed: true}
		}
		a["overrides"] = schema.ListNestedAttribute{Computed: true, NestedObject: schema.NestedAttributeObject{Attributes: fields}}
	}
	resp.Schema = schema.Schema{Description: d.description, Attributes: a}
}

func (d *reportSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id string
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(d.input), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if id == "" || id == "." || id == ".." || strings.Contains(id, "/") {
		resp.Diagnostics.AddError("Invalid "+d.input, "Supply a non-empty identifier without path separators.")
		return
	}
	resp.State.Raw = req.Config.Raw
	set := func(key string, value any) {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(key), value)...)
	}
	var m map[string]any
	var err error
	switch d.name {
	case "route_debug":
		var request string
		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("request"), &request)...)
		var payload map[string]any
		if json.Unmarshal([]byte(request), &payload) != nil || payload == nil {
			resp.Diagnostics.AddError("Invalid debug request", "Supply a JSON object.")
			return
		}
		m, err = d.client.post(ctx, "/api/v1/routes/debug/"+url.PathEscape(id), payload)
		if err != nil {
			resp.Diagnostics.AddError("Route debug failed", "Check the integration key, payload, access rights and connectivity.")
			return
		}
		set("message_preview", strFromMap(m, "message_preview"))
		set("dedupe_key", strFromMap(m, "dedupe_key"))
	case "service_map":
		m, err = d.client.get(ctx, "/api/v1/incidents?map=true&team_id="+url.QueryEscape(id))
	case "schedule_overrides":
		m, err = d.client.get(ctx, "/api/v1/schedules/"+url.PathEscape(id))
	}
	if err != nil {
		resp.Diagnostics.AddError("Read "+d.name+" failed", err.Error())
		return
	}
	if d.name == "schedule_overrides" {
		fields := map[string]attr.Type{}
		for _, k := range overrideFields {
			fields[k] = types.StringType
		}
		rows := []types.Object{}
		for _, o := range mapSliceFromMap(m, "overrides") {
			row := map[string]attr.Value{}
			for _, k := range overrideFields {
				row[k] = nullableString(strFromMap(o, k))
			}
			obj, diags := types.ObjectValue(fields, row)
			resp.Diagnostics.Append(diags...)
			rows = append(rows, obj)
		}
		set("overrides", rows)
	}
	for _, k := range d.fields {
		if k == "result" {
			set(k, readJSONAttribute(m))
		} else {
			set(k, readJSONAttribute(m[k]))
		}
	}
}
