package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestServiceRoundTrip(t *testing.T) {
	for _, v := range []types.String{types.StringNull(), types.StringUnknown(), types.StringValue("null"), types.StringValue(`{"name":"Ops","criticality":"P2","redmine_profile":"OPS","runbook_url_template":"https://docs.example.org/{project}/{alertname}"}`)} {
		body := integrationBody(t.Context(), integrationModel{TechnicalService: v})
		_, present := body["technical_service"]
		if present == (v.IsUnknown() || v.IsNull()) {
			t.Fatal(body)
		}
		if present && !keepService(serviceFromAPI(body), v).Equal(v) {
			t.Fatal(v)
		}
	}
	rule := map[string]any{"version": "generated", "mode": "draft", "step": 1, "invite_user_ids": []any{"a", "b"}}
	current := serviceFromAPI(map[string]any{"technical_service": map[string]any{"name": "Ops", "criticality": "P1", "incident_rule": rule}})
	prior := types.StringValue(`{"name":"Ops","criticality":"P1","incident_rule":{"mode":"draft","step":1,"invite_user_ids":["b","a","b"],"attach_if_unique":false}}`)
	if !keepService(current, prior).Equal(prior) || rule["version"] != "generated" {
		t.Fatal(current)
	}
	rule["step"] = 2
	if keepService(serviceFromAPI(map[string]any{"technical_service": map[string]any{"name": "Ops", "criticality": "P1", "incident_rule": rule}}), prior).Equal(prior) {
		t.Fatal("rule drift hidden")
	}
}

func TestTechnicalDependencies(t *testing.T) {
	for _, tc := range []struct {
		wanted, got string
		equal       bool
	}{
		{"", `,"discover_services":true,"catalog":[{"name":"web"}]`, true},
		{`,"discover_services":false`, `,"discover_services":true`, false},
		{`,"catalog":[]`, `,"catalog":[{"name":"web"}]`, false},
		{`,"depends_on":[]`, "", true},
		{`,"depends_on":null`, "", true},
		{"", `,"depends_on":["DB"]`, true},
		{`,"depends_on":[" DB "]`, `,"depends_on":["DB"]`, true},
		{`,"depends_on":["DB"]`, `,"depends_on":["Cache"]`, false},
		{`,"depends_on":[]`, `,"depends_on":["DB"]`, false},
	} {
		card := func(deps string) types.String {
			return types.StringValue(`{"name":"API","criticality":"P2"` + deps + "}")
		}
		prior := card(tc.wanted)
		if keepService(card(tc.got), prior).Equal(prior) != tc.equal {
			t.Errorf("wanted %s, got %s", tc.wanted, tc.got)
		}
	}
}
