mock_provider "anomaly" {}
run "operations" {
  variables {
    team_name                 = "Operations"
    users                     = { owner = { name = "Team owner" } }
    schedules                 = { day = { name = "Day" } }
    integrations              = { api = { name = "API", team = true, routes = [{ name = "default", match_type = "all", is_default = true, escalation_chain_key = "issues" }] } }
    escalation_chains         = { issues = { name = "Issues", steps = [{ kind = "CREATE_ISSUE", tracker_type = "yandex_tracker", yandex_cloud_org_id = "cloud", url = "https://tracker.example.org", project = "API", token_env = "TOKEN" }] } }
    business_services         = { api = { name = "API", rate = 100, off_rate = 10, timezone = "UTC", days = [1, 2], start = 0, end = 0, rules = [{ integration_key = "api", labels = { severity = "high" }, percent = 100 }] } }
    business_impact_managers  = { lead = { user_key = "owner" } }
    status_pages              = { api = { title = "API status" } }
    runbooks                  = { ops = { name = "Recovery", trigger = "declare", steps = [{ kind = "note", text = "Check API" }] } }
    service_maps              = { ops = {} }
    schedule_override_queries = { day = { schedule_key = "day" } }
    route_debug               = { test = { integration_key = "api", request = "{}" } }
  }
  assert {
    condition = alltrue([
      anomaly_business_service.this["api"].rules[0].integration_id == output.integration_ids.api,
      anomaly_business_impact_manager.this["lead"].user_id == output.user_ids.owner,
      anomaly_runbook.this["ops"].team_id == anomaly_status_page.this["api"].team_id,
      anomaly_escalation_chain.this["issues"].steps[0].yandex_cloud_org_id == "cloud",
      data.anomaly_schedule_overrides.this["day"].schedule_id == output.schedule_ids.day,
      output.service_maps.ops.team_id == anomaly_team.this[0].id,
      output.route_debug.test.integration_key == anomaly_integration.this["api"].key
    ])
    error_message = "Check team, user, schedule and integration references."
  }
}
