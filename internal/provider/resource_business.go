package provider

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const impactPath = "/api/v1/business-impact"

type impactResource struct {
	client  *client
	manager bool
}

func NewBusinessServiceResource() resource.Resource { return &impactResource{} }

func NewBusinessImpactManagerResource() resource.Resource { return &impactResource{manager: true} }

func (r *impactResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_business_service"
	if r.manager {
		resp.TypeName = req.ProviderTypeName + "_business_impact_manager"
	}
}

func (r *impactResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*client)
	}
}

type impactManager struct {
	ID   types.String `tfsdk:"id"`
	Team string       `tfsdk:"team_id"`
	User string       `tfsdk:"user_id"`
}

type impactRule struct {
	Integration string            `tfsdk:"integration_id" json:"integration_id"`
	Labels      map[string]string `tfsdk:"labels" json:"labels"`
	Percent     int64             `tfsdk:"percent" json:"percent"`
}

type impactEscalation struct {
	User      string `tfsdk:"user_id" json:"user_id"`
	Limit     int64  `tfsdk:"limit" json:"limit"`
	PerMinute bool   `tfsdk:"per_minute" json:"per_minute"`
}

type businessService struct {
	ID           types.String       `tfsdk:"id" json:"-"`
	Objectives   types.String       `tfsdk:"objectives" json:"-"`
	TeamID       string             `tfsdk:"team_id" json:"team_id"`
	Name         string             `tfsdk:"name" json:"name"`
	Enabled      bool               `tfsdk:"enabled" json:"enabled"`
	Rate         int64              `tfsdk:"rate" json:"rate"`
	OffRate      int64              `tfsdk:"off_rate" json:"off_rate"`
	Timezone     string             `tfsdk:"timezone" json:"timezone"`
	Days         []int64            `tfsdk:"days" json:"days"`
	Start        int64              `tfsdk:"start" json:"start"`
	End          int64              `tfsdk:"end" json:"end"`
	Rules        []impactRule       `tfsdk:"rules" json:"rules"`
	Currency     string             `tfsdk:"currency" json:"currency"`
	Priority     string             `tfsdk:"priority" json:"priority"`
	StaleMinutes int64              `tfsdk:"stale_minutes" json:"stale_minutes"`
	Customer     string             `tfsdk:"customer" json:"customer"`
	Model        string             `tfsdk:"model" json:"model"`
	OrderUnit    string             `tfsdk:"order_unit" json:"order_unit"`
	PromQL       string             `tfsdk:"promql" json:"promql"`
	Escalations  []impactEscalation `tfsdk:"escalations" json:"escalations"`
	Dependencies []string           `tfsdk:"dependencies" json:"depends_on"`
	RevenueGroup string             `tfsdk:"revenue_group" json:"revenue_group"`
	Thresholds   []int64            `tfsdk:"thresholds" json:"thresholds"`
}

func (r *impactResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	if r.manager {
		resp.Schema = schema.Schema{Description: "Grants team impact report access to a user. Requires an administrator session. Destroy revokes the grant.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "team_id": immutableString(), "user_id": immutableString()}}
		return
	}
	resp.Schema = schema.Schema{Description: "Business impact service. Requires an administrator session. Destroy disables the service while retaining historical data.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true},
		"objectives":    schema.StringAttribute{Optional: true, Description: "Objective policy JSON object without the server-generated version. Include all clock and calendar fields."},
		"team_id":       immutableString(),
		"name":          schema.StringAttribute{Required: true},
		"enabled":       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"rate":          schema.Int64Attribute{Required: true, Description: "Hundredths of the selected currency per business minute."},
		"off_rate":      schema.Int64Attribute{Required: true, Description: "Hundredths per minute outside business hours."},
		"timezone":      schema.StringAttribute{Required: true},
		"days":          schema.ListAttribute{Required: true, Description: "ISO weekdays, Monday 1 through Sunday 7.", ElementType: types.Int64Type},
		"start":         schema.Int64Attribute{Required: true, Description: "Minutes after midnight. Equal bounds cover the whole day."},
		"end":           schema.Int64Attribute{Required: true, Description: "Minutes after midnight."},
		"rules":         schema.ListNestedAttribute{Required: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{"integration_id": schema.StringAttribute{Required: true}, "labels": schema.MapAttribute{Required: true, ElementType: types.StringType}, "percent": schema.Int64Attribute{Required: true}}}},
		"currency":      schema.StringAttribute{Optional: true, Description: "Currency code. An empty value selects RUB.", Computed: true, Default: stringdefault.StaticString("")},
		"priority":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		"stale_minutes": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"customer":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		"model":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		"order_unit":    schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		"promql":        schema.StringAttribute{Optional: true, Description: "Enterprise metric query.", Computed: true, Default: stringdefault.StaticString("")},
		"escalations":   schema.ListNestedAttribute{Optional: true, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{"user_id": schema.StringAttribute{Required: true}, "limit": schema.Int64Attribute{Required: true}, "per_minute": schema.BoolAttribute{Required: true}}}},
		"dependencies":  schema.ListAttribute{Optional: true, Description: "Enterprise upstream business service IDs in this team.", ElementType: types.StringType},
		"revenue_group": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("")},
		"thresholds":    schema.SetAttribute{Optional: true, Description: "Distinct positive Enterprise thresholds.", ElementType: types.Int64Type},
	}}
}

func (r *impactResource) grant(ctx context.Context, m impactManager, enabled bool) error {
	_, err := r.client.post(ctx, impactPath+"/managers", map[string]any{"team_id": m.Team, "user_id": m.User, "enabled": enabled})
	return err
}

func (r *impactResource) save(ctx context.Context, m *businessService, id string) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	var body map[string]any
	if err = json.Unmarshal(raw, &body); err != nil {
		return err
	}
	if !m.Objectives.IsNull() {
		var obj map[string]any
		if json.Unmarshal([]byte(m.Objectives.ValueString()), &obj) != nil || obj == nil {
			return fmt.Errorf("objectives must be a JSON object")
		}
		if _, ok := obj["version"]; ok {
			return fmt.Errorf("omit the server-generated objectives version")
		}
		body["objectives"] = obj
	}
	c := *r.client
	if id != "" {
		body["id"] = id
	} else {
		c.maxRetries = 0
	}
	result, err := c.post(ctx, impactPath, body)
	if err != nil {
		return err
	}
	saved := strFromMap(result, "id")
	if saved == "" || id != "" && id != saved {
		return fmt.Errorf("unexpected business service ID")
	}
	m.ID = types.StringValue(saved)
	return nil
}

func (r *impactResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	if r.manager {
		var m impactManager
		resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := r.grant(ctx, m, true); err != nil {
			resp.Diagnostics.AddError("Grant impact access failed", err.Error())
			return
		}
		m.ID = types.StringValue(m.Team + "/" + m.User)
		resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		return
	}
	var m businessService
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.save(ctx, &m, ""); err != nil {
		resp.Diagnostics.AddError("Create business service failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *impactResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.manager {
		resp.Diagnostics.AddError("Replacement required", "Manager grants are immutable.")
		return
	}
	var m businessService
	var id string
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.save(ctx, &m, id); err != nil {
		resp.Diagnostics.AddError("Update business service failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *impactResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	result, err := r.client.get(ctx, impactPath)
	if err != nil {
		resp.Diagnostics.AddError("Read impact catalog failed", err.Error())
		return
	}
	catalog, ok := result["catalog"].(map[string]any)
	if !ok || !boolFromMap(result, "admin", false) {
		resp.Diagnostics.AddError("Incomplete impact catalog", "An administrator user session is required.")
		return
	}
	if r.manager {
		var m impactManager
		resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, row := range mapSliceFromMap(catalog, "managers") {
			if strFromMap(row, "team_id") == m.Team && strFromMap(row, "id") == m.User {
				m.ID = types.StringValue(m.Team + "/" + m.User)
				resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
				return
			}
		}
	} else {
		var id string
		var prior types.String
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("objectives"), &prior)...)
		if resp.Diagnostics.HasError() {
			return
		}
		for _, row := range mapSliceFromMap(catalog, "services") {
			if strFromMap(row, "id") != id {
				continue
			}
			var m businessService
			raw, err := json.Marshal(row)
			if err == nil {
				err = json.Unmarshal(raw, &m)
			}
			if err != nil {
				resp.Diagnostics.AddError("Invalid service configuration", err.Error())
				return
			}
			m.ID = types.StringValue(id)
			if obj, ok := row["objectives"].(map[string]any); ok {
				delete(obj, "version")
				m.Objectives = keepEquivalentJSON(readJSONAttribute(obj), prior)
			}
			// The API omits empty optional collections.
			var deps, esc types.List
			var thresholds types.Set
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("dependencies"), &deps)...)
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("escalations"), &esc)...)
			resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("thresholds"), &thresholds)...)
			if !deps.IsNull() && m.Dependencies == nil {
				m.Dependencies = []string{}
			}
			if !esc.IsNull() && m.Escalations == nil {
				m.Escalations = []impactEscalation{}
			}
			if !thresholds.IsNull() && m.Thresholds == nil {
				m.Thresholds = []int64{}
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *impactResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if r.manager {
		var m impactManager
		resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := r.grant(ctx, m, false); err != nil {
			resp.Diagnostics.AddError("Revoke impact access failed", err.Error())
		}
		return
	}
	var m businessService
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() || !m.Enabled {
		return
	}
	m.Enabled = false
	if err := r.save(ctx, &m, m.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Disable service failed", err.Error())
	}
}

func (r *impactResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if r.manager {
		importPair(ctx, req, resp, "user_id")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
