data "anomaly_route_simulation" "critical" {
  integration_id = anomaly_integration.prometheus.id
  request = jsonencode({
    at    = "2026-12-31T12:00:00Z"
    event = { labels = { severity = "critical" } }
  })
}
