resource "anomaly_escalation_chain" "critical" {
  name = "Critical Incidents"

  steps = [
    {
      kind     = "notify_user"
      user_ids = [anomaly_user.alice.id]
    },
    {
      kind          = "wait"
      delay_minutes = 5
    },
    {
      kind        = "notify_schedule"
      schedule_id = anomaly_schedule.weekdays.id
    },
    {
      kind        = "trigger_webhook"
      webhook_url = "https://hooks.example.com/pagerduty-bridge"
      # Sent with every post; env: is resolved by nxs-anomaly at send time.
      headers = { "Authorization" = "env:PAGERDUTY_BRIDGE_TOKEN" }
    },
    {
      kind            = "CREATE_ISSUE"
      tracker_type    = "jira"
      jira_issue_type = "Bug"
      url             = "https://example.atlassian.net"
      project         = "OPS"
      token_env       = "JIRA_TOKEN"
    },
    {
      kind                = "CREATE_ISSUE"
      tracker_type        = "yandex_tracker"
      yandex_cloud_org_id = "cloud-org-id"
      url                 = "https://api.tracker.yandex.net"
      project             = "OPS"
      token_env           = "TRACKER_TOKEN"
    }
  ]
}
