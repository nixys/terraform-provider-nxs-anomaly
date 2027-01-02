resource "anomaly_business_impact_manager" "checkout" {
  team_id = anomaly_team.ops.id
  user_id = anomaly_user.alice.id
}
