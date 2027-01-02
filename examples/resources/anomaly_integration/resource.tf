resource "anomaly_integration" "prometheus" {
  name     = "Prometheus Alertmanager"
  type     = "alertmanager"
  group_by = ["alertname", "cluster", "namespace"]

  webhook_secret = var.webhook_secret

  technical_service = jsonencode({
    name                 = "Checkout"
    criticality          = "P2"
    depends_on           = ["Payments", "Inventory"]
    runbook_url          = "https://docs.example.org/checkout"
    runbook_url_template = "https://docs.example.org/{project}/{alertname}"
    redmine_profile      = "CHECKOUT"
  })

  routes = [
    {
      name                = "critical-route"
      escalation_chain_id = anomaly_escalation_chain.critical.id
      match_type          = "labels"
      labels              = { severity = "critical" }
    },
    {
      name                = "default-route"
      escalation_chain_id = anomaly_escalation_chain.critical.id
      is_default          = true
    }
  ]
}

variable "webhook_secret" {
  type      = string
  sensitive = true
  default   = ""
}

output "webhook_url" {
  sensitive = true
  value     = "http://localhost:8080/integrations/v1/alertmanager/${anomaly_integration.prometheus.key}"
}
