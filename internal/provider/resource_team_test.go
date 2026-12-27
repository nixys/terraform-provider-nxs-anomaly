package provider_test

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccTeamResource_lifecycle(t *testing.T) {
	testAccPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create without members
			{
				Config: providerConfig() + `
resource "anomaly_team" "test" {
  name = "TF Test Team"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("anomaly_team.test", "id"),
					resource.TestCheckResourceAttr("anomaly_team.test", "name", "TF Test Team"),
				),
			},
			// Update name
			{
				Config: providerConfig() + `
resource "anomaly_team" "test" {
  name = "TF Test Team Renamed"
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("anomaly_team.test", "name", "TF Test Team Renamed"),
				),
			},
		},
	})
}

func TestAccTeamResource_withMembers(t *testing.T) {
	testAccPreCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig() + `
resource "anomaly_user" "member" {
  name = "Team Member TF"
}

resource "anomaly_team" "with_members" {
  name       = "Team With Members"
  member_ids = [anomaly_user.member.id]
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet("anomaly_team.with_members", "id"),
					resource.TestCheckResourceAttr("anomaly_team.with_members", "member_ids.#", "1"),
				),
			},
		},
	})
}

func TestAccTeamResource_teamlead(t *testing.T) {
	testAccPreCheck(t)
	const team = "anomaly_team.test"
	config := func(assignment string) string {
		return providerConfig() + `
resource "anomaly_user" "alice" { name = "Terraform Lead Alice" }
resource "anomaly_user" "bob" { name = "Terraform Lead Bob" }
resource "anomaly_team" "test" {
  name = "Terraform Lead Team"
  member_ids = [anomaly_user.alice.id, anomaly_user.bob.id]
  ` + assignment + `
}
data "anomaly_team" "single" { id = anomaly_team.test.id }
data "anomaly_teams" "all" { depends_on = [anomaly_team.test] }
output "listed_matches_single" {
  value = one([for team in data.anomaly_teams.all.teams : team.teamlead_id if team.id == anomaly_team.test.id]) == data.anomaly_team.single.teamlead_id
}
`
	}
	assigned := func(user string) resource.TestCheckFunc {
		return resource.ComposeTestCheckFunc(
			resource.TestCheckResourceAttrPair(team, "teamlead_id", user, "id"),
			resource.TestCheckResourceAttrPair("data.anomaly_team.single", "teamlead_id", user, "id"),
			resource.TestCheckOutput("listed_matches_single", "true"),
		)
	}
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("teamlead_id = anomaly_user.alice.id"), Check: assigned("anomaly_user.alice")},
			{ResourceName: team, ImportState: true, ImportStateVerify: true},
			{Config: config("teamlead_id = anomaly_user.bob.id"), Check: assigned("anomaly_user.bob")},
			{Config: config(""), Check: assigned("anomaly_user.bob")},
			{Config: config(`teamlead_id = ""`), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr(team, "teamlead_id", ""),
				resource.TestCheckNoResourceAttr("data.anomaly_team.single", "teamlead_id"),
			)},
		},
	})
}
