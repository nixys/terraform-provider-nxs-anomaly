data "anomaly_schedule_overrides" "example" {
  schedule_id = anomaly_schedule.weekdays.id
}
