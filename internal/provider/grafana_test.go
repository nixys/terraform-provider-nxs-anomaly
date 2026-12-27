package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/types"
	"testing"
)

func TestGrafanaRoundTrip(t *testing.T) {
	old := types.StringValue(`{"base_url":"https://g","dashboards":[{"name":"a"},{"name":"b"}]}`)
	for _, tc := range []struct {
		input   types.String
		present bool
	}{{old, true}, {types.StringNull(), false}, {types.StringUnknown(), false}, {types.StringValue("null"), true}} {
		plan := integrationModel{Grafana: tc.input}
		body := integrationBody(t.Context(), plan)
		v, ok := body["grafana"]
		if ok != tc.present {
			t.Fatal(body)
		}
		if ok {
			model := integrationModelFromAPI(map[string]any{"grafana": v})
			if !keepEquivalentJSON(model.Grafana, tc.input).Equal(tc.input) {
				t.Fatal(model.Grafana)
			}
		}
	}
	if !keepEquivalentJSON(types.StringValue(`{ "dashboards":[{"name":"a"},{"name":"b"}],"base_url":"https://g"}`), old).Equal(old) {
		t.Fatal("format drift")
	}
	if keepEquivalentJSON(types.StringValue(`{"base_url":"https://g","dashboards":[{"name":"b"},{"name":"a"}]}`), old).Equal(old) {
		t.Fatal("order ignored")
	}
}
func TestTeamCatalog(t *testing.T) {
	v := types.StringValue(`[{"id":"svc","name":"API","base_url":"https://g","slug":"api","dashboard_uid":"abc"}]`)
	plan := teamModel{GrafanaCatalog: v}
	body := teamWriteBody(t.Context(), plan, plan)
	if !keepEquivalentJSON(teamModelFromAPI(body).GrafanaCatalog, v).Equal(v) {
		t.Fatal(body)
	}
	if _, ok := teamWriteBody(t.Context(), plan, teamModel{})["grafana_catalog"]; ok {
		t.Fatal("overwrote omitted field")
	}
}
