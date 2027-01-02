package provider_test

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccOperations121(t *testing.T) {
	testAccPreCheck(t)
	if os.Getenv("NXS_ANOMALY_SESSION_TOKEN") == "" {
		t.Skip("Enterprise administrator session required")
	}
	cfg := providerConfig() + `
resource "anomaly_user" "ops" { name="Impact manager" }
resource "anomaly_team" "ops" {
 name="Impact team"
 member_ids=[anomaly_user.ops.id]
}
resource "anomaly_integration" "ops" {
 name="Impact integration"
 team_id=anomaly_team.ops.id
 technical_service=jsonencode({name="Checkout",criticality="P2",depends_on=["DB"]})
}
resource "anomaly_business_service" "ops" {
 team_id=anomaly_team.ops.id
 name="Checkout"
 rate=200
 thresholds=[250,100]
 objectives=jsonencode({timezone="UTC",days=[1,2,3,4,5],start=480,end=1080,ack_minutes=10,response_minutes=0,recovery_minutes=0,pause_maintenance=false})
 off_rate=50
 timezone="UTC"
 days=[1,2,3,4,5]
 start=480
 end=1080
 rules=[{integration_id=anomaly_integration.ops.id,labels={severity="high"},percent=100}]
}
resource "anomaly_business_impact_manager" "ops" {
 team_id=anomaly_team.ops.id
 user_id=anomaly_user.ops.id
}
resource "anomaly_status_page" "ops" {
 team_id=anomaly_team.ops.id
 title="Checkout status"
 readers=["ops@example.org"]
}
resource "anomaly_runbook" "ops" {
 name="Checkout recovery"
 team_id=anomaly_team.ops.id
 trigger="declare"
 steps=[{kind="note",text="Check database health"}]
}
data "anomaly_service_map" "ops" {
 team_id=anomaly_team.ops.id
 depends_on=[anomaly_integration.ops]
}
`
	steps := []resource.TestStep{{Config: cfg, Check: resource.TestCheckResourceAttrSet("data.anomaly_service_map.ops", "nodes")}, {Config: cfg, PlanOnly: true}}
	for _, kind := range []string{"business_service", "business_impact_manager", "status_page", "runbook"} {
		name := "anomaly_" + kind + ".ops"
		step := resource.TestStep{ResourceName: name, ImportState: true, ImportStateVerify: true}
		if kind == "runbook" || kind == "status_page" {
			step.ImportStateIdFunc = func(s *terraform.State) (string, error) {
				attrs := s.RootModule().Resources[name].Primary.Attributes
				return attrs["team_id"] + "/" + attrs["id"], nil
			}
		}
		steps = append(steps, step)
	}
	cfg = strings.NewReplacer("rate=200", "rate=350", "ops@example.org", "oncall@example.org", "Check database health", "Check health", `["DB"]`, "[]").Replace(cfg)
	steps = append(steps, resource.TestStep{Config: cfg}, resource.TestStep{Config: cfg, PlanOnly: true})
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: steps})
}

func TestAccTrackers121(t *testing.T) {
	testAccPreCheck(t)
	cfg := providerConfig() + `
resource "anomaly_escalation_chain" "issues" {
 name="Tracker checks"
 steps=[
 {kind="CREATE_ISSUE",tracker_type="jira",jira_issue_type="Bug",url="https://example.org/",project="OPS",token_env="ISSUE_TOKEN"},
 {kind="CREATE_ISSUE",tracker_type="yandex_tracker",yandex_org_id="42",url="https://example.org",project="OPS",token_env="ISSUE_TOKEN"},
 {kind="CREATE_ISSUE",tracker_type="gitlab",url="https://example.org",project="OPS",token_env="ISSUE_TOKEN"},
 {kind="CREATE_ISSUE",tracker_type="youtrack",url="https://example.org",project="OPS",token_env="ISSUE_TOKEN"}]
}
data "anomaly_escalation_chain" "issues" {id=anomaly_escalation_chain.issues.id}
resource "anomaly_integration" "debug" {
 name="Debug"
 technical_service=jsonencode({name="API",criticality="P2",depends_on=[]})
}
data "anomaly_route_debug" "test" {
 integration_key=anomaly_integration.debug.key
 request=jsonencode({labels={alertname="Test"}})
}
data "anomaly_readiness" "test" {}
`
	cloud := strings.Replace(cfg, "yandex_org_id", "yandex_cloud_org_id", 1)
	resource.Test(t, resource.TestCase{ProtoV6ProviderFactories: testAccProtoV6ProviderFactories, Steps: []resource.TestStep{
		{Config: strings.Replace(cfg, `yandex_org_id="42",`, "", 1), PlanOnly: true, ExpectError: regexp.MustCompile("exactly one")},
		{Config: strings.Replace(cfg, `yandex_org_id="42"`, `yandex_org_id="42",yandex_cloud_org_id="1"`, 1), PlanOnly: true, ExpectError: regexp.MustCompile("exactly one")},
		{Config: strings.Replace(cfg, "https://", "http://", 1), PlanOnly: true, ExpectError: regexp.MustCompile("HTTPS")},
		{Config: cfg, Check: resource.ComposeTestCheckFunc(resource.TestCheckResourceAttr("data.anomaly_escalation_chain.issues", "steps.0.jira_issue_type", "Bug"), resource.TestCheckResourceAttr("data.anomaly_escalation_chain.issues", "steps.1.yandex_org_id", "42"), resource.TestCheckResourceAttrSet("data.anomaly_route_debug.test", "result"), resource.TestCheckResourceAttrSet("data.anomaly_readiness.test", "channel_diagnostics"),
			resource.TestCheckResourceAttrSet("data.anomaly_readiness.test", "attempts_available"),
			resource.TestCheckResourceAttrSet("data.anomaly_readiness.test", "replication"))},
		{Config: cloud, Check: resource.TestCheckResourceAttr("data.anomaly_escalation_chain.issues", "steps.1.yandex_cloud_org_id", "42")},
		{Config: cloud, PlanOnly: true},
	}})
}
