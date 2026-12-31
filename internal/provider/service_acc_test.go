package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTechnicalService(t *testing.T) {
	testAccPreCheck(t)
	cfg := providerConfig() + `
resource "anomaly_user" "test" {
 name = "Finance test"
 finance = true
}
data "anomaly_user" "test" {id=anomaly_user.test.id}
resource "anomaly_escalation_chain" "test" {
 name = "Simulation"
 steps = [{kind = "RESOLVE"}]
}
resource "anomaly_integration" "test" {
 name = "Zabbix service"
 type = "zabbix"
 technical_service = jsonencode({
   name = "API"
   criticality = "P2"
   runbook_url_template = "https://docs.example.org/{project}/{alertname}"
   redmine_profile = "OPS"
 })
 routes = [{
  name = "default"
  is_default = true
  match_type = "all"
  escalation_chain_id = anomaly_escalation_chain.test.id
 }]
}
data "anomaly_capabilities" "test" {}
data "anomaly_integration" "test" {id=anomaly_integration.test.id}
data "anomaly_route_simulation" "test" {
 integration_id=anomaly_integration.test.id
 request=jsonencode({at="2026-12-31T12:00:00Z",event={labels={alertname="Test"}}})
}
`
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: cfg, Check: resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttr("data.anomaly_user.test", "finance", "true"),
			resource.TestCheckResourceAttrSet("data.anomaly_capabilities.test", "edition"),
			resource.TestCheckResourceAttrSet("data.anomaly_route_simulation.test", "samples"),
			resource.TestCheckResourceAttrPair("data.anomaly_route_simulation.test", "chain_id", "anomaly_escalation_chain.test", "id"),
			resource.TestCheckResourceAttrPair("data.anomaly_integration.test", "technical_service", "anomaly_integration.test", "technical_service"),
		)},
		{Config: cfg, PlanOnly: true},
	}})
}
