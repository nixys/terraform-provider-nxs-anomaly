package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRoadmapDutyImport(t *testing.T) {
	testAccPreCheck(t)
	config := providerConfig() + `
resource "anomaly_user" "oncall" {
 name = "Review Oncall"
 max_id = "9007199254740993"
 notification_targets = [{channel="max",target=""}]
}
resource "anomaly_schedule" "day" {
 name = "Review Day"
 duty_role = "backup"
}
resource "anomaly_schedule" "night" {
 name = "Review Night"
 duty_role = "backup"
}
resource "anomaly_escalation_chain" "chain" {
 name = "Review Schedule"
 steps = [{
  kind = "NOTIFY_SCHEDULE"
  allow_uncovered = true
  duty_role = "backup"
  schedule_id = anomaly_schedule.day.id
  time_window = {
   timezone = "UTC"
   days = ["fri", "mon"]
   start = "22:00"
   end = "06:00"
   outside_schedule_id = anomaly_schedule.night.id
  }
 }]
}
resource "anomaly_integration" "slack" {
 name = "Review Slack"
 type = "slack"
}
data "anomaly_escalation_chain" "saved" {
 id = anomaly_escalation_chain.chain.id
}
resource "anomaly_integration" "alerts" {
 name = "Review Incoming"
 type = "monium"
 routes = [{
  name = "default"
  is_default = true
  match_type = "all"
  coordinator_role = "backup"
  escalation_chain_id = anomaly_escalation_chain.chain.id
 }]
}
`
	steps := []resource.TestStep{{Config: config, Check: resource.ComposeTestCheckFunc(
		resource.TestCheckResourceAttr("anomaly_integration.slack", "type", "slack"),
		resource.TestCheckResourceAttr("anomaly_integration.alerts", "type", "monium"),
		resource.TestCheckResourceAttrPair("data.anomaly_escalation_chain.saved", "steps.0.time_window.outside_schedule_id", "anomaly_schedule.night", "id"),
		resource.TestCheckResourceAttr("anomaly_user.oncall", "max_id", "9007199254740993"),
		resource.TestCheckResourceAttr("anomaly_integration.alerts", "routes.0.coordinator_role", "backup"),
		resource.TestCheckResourceAttr("anomaly_escalation_chain.chain", "steps.0.duty_role", "backup"),
		resource.TestCheckResourceAttrPair("anomaly_escalation_chain.chain", "steps.0.time_window.outside_schedule_id", "anomaly_schedule.night", "id"),
	)}}
	for _, name := range []string{"anomaly_user.oncall", "anomaly_schedule.day", "anomaly_escalation_chain.chain", "anomaly_integration.alerts", "anomaly_integration.slack"} {
		steps = append(steps, resource.TestStep{ResourceName: name, ImportState: true, ImportStateVerify: true})
	}
	steps = append(steps, resource.TestStep{Config: config, PlanOnly: true})
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
}
