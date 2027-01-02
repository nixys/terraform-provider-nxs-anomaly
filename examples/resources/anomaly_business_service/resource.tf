resource "anomaly_business_service" "checkout" {
  team_id  = anomaly_team.ops.id
  name     = "Checkout"
  currency = "RUB"
  rate     = 200
  off_rate = 50
  timezone = "Europe/Moscow"
  days     = [1, 2, 3, 4, 5]
  start    = 540
  end      = 1080
  rules = [{
    integration_id = anomaly_integration.prometheus.id
    labels         = { severity = "critical" }
    percent        = 100
  }]
}
