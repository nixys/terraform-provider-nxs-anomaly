package provider

import (
	"context"
	"encoding/json"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"reflect"
)

type grafanaJSON struct{ array bool }

func (g grafanaJSON) Description(context.Context) string {
	if g.array {
		return "JSON array of team dashboards"
	}
	return "Grafana JSON object or jsonencode(null)"
}
func (g grafanaJSON) MarkdownDescription(ctx context.Context) string { return g.Description(ctx) }
func (g grafanaJSON) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	var v any
	err := json.Unmarshal([]byte(req.ConfigValue.ValueString()), &v)
	_, object := v.(map[string]any)
	_, list := v.([]any)
	if err != nil || g.array && !list || !g.array && v != nil && !object {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid Grafana value", g.Description(ctx))
	}
}
func writeJSONAttribute(body map[string]any, key string, v types.String) {
	if v.IsUnknown() || v.IsNull() {
		return
	}
	var decoded any
	if json.Unmarshal([]byte(v.ValueString()), &decoded) == nil {
		body[key] = decoded
	}
}
func readJSONAttribute(raw any) types.String {
	if raw == nil {
		return types.StringNull()
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return types.StringNull()
	}
	return types.StringValue(string(b))
}
func keepEquivalentJSON(current, prior types.String) types.String {
	if prior.IsUnknown() || prior.IsNull() {
		return current
	}
	var a, b any
	if json.Unmarshal([]byte(prior.ValueString()), &a) != nil {
		return current
	}
	if !current.IsNull() && json.Unmarshal([]byte(current.ValueString()), &b) != nil {
		return current
	}
	if reflect.DeepEqual(a, b) {
		return prior
	}
	return current
}
