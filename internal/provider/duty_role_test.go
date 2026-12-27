package provider

import (
	"reflect"
	"testing"
)

func TestDutyRoleRoundTrip(t *testing.T) {
	if scheduleModelFromAPI(map[string]any{}).DutyRole.ValueString() != "primary" {
		t.Fatal("legacy default")
	}
	if scheduleModelFromAPI(map[string]any{"duty_role": "backup"}).DutyRole.ValueString() != "backup" {
		t.Fatal("schedule role")
	}
	m := integrationModelFromAPI(map[string]any{"routes": []any{map[string]any{"name": "a", "match_type": "all", "is_default": true, "coordinator_role": "lead"}}})
	routes := routesFromPlan(t.Context(), m.Routes)
	if len(routes) != 1 || routes[0].(map[string]any)["coordinator_role"] != "lead" {
		t.Fatal(routes)
	}
	c := escalationChainModelFromAPI(map[string]any{"steps": []any{map[string]any{"kind": "NOTIFY_SCHEDULE", "schedule_id": "s", "duty_role": "backup"}}})
	steps := stepsFromPlan(t.Context(), c.Steps)
	if len(steps) != 1 || steps[0].(map[string]any)["duty_role"] != "backup" {
		t.Fatal(steps)
	}
}

func TestIntegrationAndMaxAccountRoundTrip(t *testing.T) {
	for _, source := range []string{"slack", "monium"} {
		model := integrationModelFromAPI(map[string]any{"type": source})
		if got := integrationBody(t.Context(), model)["type"]; got != source {
			t.Fatalf("source %q became %v", source, got)
		}
	}
	for _, id := range []string{"9007199254740993", ""} {
		model := userModelFromAPI(t.Context(), map[string]any{"max_id": id})
		if got := userBody(model)["max_id"]; got != id {
			t.Fatalf("MAX ID %q became %v", id, got)
		}
	}
}

func TestTimedDutyStepRoundTrip(t *testing.T) {
	window := map[string]any{"days": []any{"mon", "fri"}, "start": "22:00", "end": "06:00", "timezone": "Asia/Novosibirsk", "outside_schedule_id": "secondary"}
	for _, timed := range []bool{false, true} {
		step := map[string]any{"kind": "NOTIFY_SCHEDULE", "schedule_id": "primary", "duty_role": "backup"}
		if timed {
			step["time_window"] = window
		}
		chain := escalationChainModelFromAPI(map[string]any{"steps": []any{step}})
		rows := stepsFromPlan(t.Context(), chain.Steps)
		if len(rows) != 1 {
			t.Fatal(rows)
		}
		got := rows[0].(map[string]any)
		for _, key := range []string{"duty_role", "schedule_id", "time_window"} {
			if !reflect.DeepEqual(got[key], step[key]) {
				t.Fatalf("%s changed: %#v", key, got)
			}
		}
	}
}
