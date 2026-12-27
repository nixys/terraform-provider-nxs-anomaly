mock_provider "anomaly" {}
run "old_and_new" {
  command = plan
  variables {
    integrations = {
      old  = { name = "old", routes = [] }
      pods = { name = "pods", routes = [], grafana = jsonencode({ base_url = "https://grafana.example.org/grafana", dashboards = [] }) }
    }
  }
  assert {
    condition     = jsondecode(anomaly_integration.this["pods"].grafana).base_url == "https://grafana.example.org/grafana" && var.integrations["old"].grafana == null
    error_message = "Grafana must be optional and preserve the installation path."
  }
}
