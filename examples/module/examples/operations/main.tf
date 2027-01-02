terraform {
  required_version = ">= 1.3"
  required_providers {
    anomaly = {
      source  = "nixys/nxs-anomaly"
      version = ">= 1.9.1, < 2.0.0"
    }
  }
}

# Set NXS_ANOMALY_URL, NXS_ANOMALY_API_KEY and NXS_ANOMALY_SESSION_TOKEN.
provider "anomaly" {}

module "operations" {
  source    = "../.."
  team_name = "Checkout operations"
  users     = { owner = { name = "Checkout owner" } }
  schedules = { day = { name = "Checkout day" } }

  integrations = {
    api = {
      name   = "Checkout API"
      team   = true
      routes = [{ name = "default", match_type = "all", is_default = true, escalation_chain_key = "issues" }]
      technical_service = jsonencode({
        name        = "Checkout"
        criticality = "P2"
        depends_on  = ["Payments"]
      })
    }
  }

  escalation_chains = {
    issues = {
      name = "Checkout tickets"
      steps = [{
        kind                = "CREATE_ISSUE"
        tracker_type        = "yandex_tracker"
        yandex_cloud_org_id = "example-cloud-id"
        url                 = "https://api.tracker.yandex.net"
        project             = "OPS"
        token_env           = "TRACKER_TOKEN"
      }]
    }
  }

  business_services = {
    checkout = {
      name     = "Checkout"
      rate     = 200
      off_rate = 50
      timezone = "UTC"
      days     = [1, 2, 3, 4, 5]
      start    = 540
      end      = 1080
      rules = [{
        integration_key = "api"
        labels          = { severity = "critical" }
        percent         = 100
      }]
    }
  }
  business_impact_managers = { owner = { user_key = "owner" } }
  status_pages             = { checkout = { title = "Checkout", readers = [] } }
  runbooks = {
    recovery = {
      name    = "Verify payments"
      trigger = "declare"
      steps   = [{ kind = "task", text = "Check payment service health" }]
    }
  }
  service_maps              = { checkout = {} }
  schedule_override_queries = { day = { schedule_key = "day" } }
  route_debug = {
    probe = {
      integration_key = "api"
      request         = jsonencode({ labels = { alertname = "SyntheticProbe" } })
    }
  }
}
