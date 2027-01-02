resource "anomaly_status_page" "checkout" {
  team_id = anomaly_team.ops.id
  title   = "Checkout status"
  # Enterprise access control. Omit readers for a link-only page.
  readers = ["ops@example.org"]
}
