data "anomaly_route_debug" "example" {
  integration_key = anomaly_integration.prometheus.key
  request         = jsonencode({ labels = { alertname = "SyntheticProbe", severity = "critical" } })
}
