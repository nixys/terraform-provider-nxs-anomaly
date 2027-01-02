resource "anomaly_runbook" "checkout" {
  team_id = anomaly_team.ops.id
  name    = "Checkout incident"
  trigger = "declare"
  service = "Checkout"
  steps = [
    { kind = "task", text = "Inspect database connections" },
    { kind = "note", text = "Confirm the affected regions", when = "always" }
  ]
}
