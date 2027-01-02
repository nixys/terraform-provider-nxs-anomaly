variable "business_services" {
  type = map(object({
    name          = string
    team_id       = optional(string)
    enabled       = optional(bool, true)
    rate          = number
    off_rate      = number
    timezone      = string
    days          = list(number)
    start         = number
    end           = number
    currency      = optional(string)
    priority      = optional(string)
    stale_minutes = optional(number)
    customer      = optional(string)
    model         = optional(string)
    order_unit    = optional(string)
    promql        = optional(string)
    objectives    = optional(string)
    revenue_group = optional(string)
    thresholds    = optional(set(number))
    dependencies  = optional(list(string))
    escalations   = optional(list(object({ user_id = string, limit = number, per_minute = bool })))
    rules         = list(object({ integration_key = optional(string), integration_id = optional(string), labels = map(string), percent = number }))
  }))
  default = {}
  validation {
    condition     = alltrue(flatten([for s in values(var.business_services) : [for rule in s.rules : (rule.integration_key == null) != (rule.integration_id == null)]]))
    error_message = "Choose exactly one integration_key or integration_id for each rule."
  }
}
resource "anomaly_business_service" "this" {
  for_each = var.business_services
  team_id  = each.value.team_id == null ? local.team_id : each.value.team_id
  name     = each.value.name
  enabled  = each.value.enabled
  rate     = each.value.rate
  off_rate = each.value.off_rate
  timezone = each.value.timezone
  days     = each.value.days
  start    = each.value.start
  end      = each.value.end
  rules = [for rule in each.value.rules : {
    integration_id = rule.integration_key == null ? rule.integration_id : local.integration_ids[rule.integration_key]
    labels         = rule.labels
    percent        = rule.percent
  }]
  currency      = each.value.currency
  priority      = each.value.priority
  stale_minutes = each.value.stale_minutes
  customer      = each.value.customer
  model         = each.value.model
  order_unit    = each.value.order_unit
  promql        = each.value.promql
  objectives    = each.value.objectives
  revenue_group = each.value.revenue_group
  thresholds    = each.value.thresholds
  dependencies  = each.value.dependencies
  escalations   = each.value.escalations
}
output "business_service_ids" {
  value = { for k, v in anomaly_business_service.this : k => v.id }
}

variable "business_impact_managers" {
  type    = map(object({ team_id = optional(string), user_id = optional(string), user_key = optional(string) }))
  default = {}
  validation {
    condition     = alltrue([for m in values(var.business_impact_managers) : (m.user_id == null) != (m.user_key == null)])
    error_message = "Choose exactly one user_key or user_id."
  }
}
resource "anomaly_business_impact_manager" "this" {
  for_each = var.business_impact_managers
  team_id  = each.value.team_id == null ? local.team_id : each.value.team_id
  user_id  = each.value.user_key == null ? each.value.user_id : local.user_ids[each.value.user_key]
}
output "business_impact_manager_ids" {
  value = { for k, v in anomaly_business_impact_manager.this : k => v.id }
}

variable "status_pages" {
  type    = map(object({ team_id = optional(string), title = string, client = optional(string), readers = optional(set(string)) }))
  default = {}
}
resource "anomaly_status_page" "this" {
  for_each = var.status_pages
  team_id  = each.value.team_id == null ? local.team_id : each.value.team_id
  title    = each.value.title
  client   = each.value.client
  readers  = each.value.readers
}
output "status_page_ids" {
  sensitive = true
  value     = { for k, v in anomaly_status_page.this : k => v.id }
}

variable "runbooks" {
  type = map(object({
    team_id      = optional(string)
    name         = string
    trigger      = string
    service      = optional(string)
    contains     = optional(string)
    min_episodes = optional(number)
    steps        = list(object({ kind = string, text = string, when = optional(string) }))
  }))
  default = {}
}
resource "anomaly_runbook" "this" {
  for_each     = var.runbooks
  team_id      = each.value.team_id == null ? local.team_id : each.value.team_id
  name         = each.value.name
  trigger      = each.value.trigger
  service      = each.value.service
  contains     = each.value.contains
  min_episodes = each.value.min_episodes
  steps        = each.value.steps
}
output "runbook_ids" {
  value = { for k, v in anomaly_runbook.this : k => v.id }
}

variable "service_maps" {
  type    = map(object({ team_id = optional(string) }))
  default = {}
}
data "anomaly_service_map" "this" {
  for_each   = var.service_maps
  team_id    = each.value.team_id == null ? local.team_id : each.value.team_id
  depends_on = [anomaly_integration.this]
}
output "service_maps" {
  value = data.anomaly_service_map.this
}

variable "schedule_override_queries" {
  type    = map(object({ schedule_id = optional(string), schedule_key = optional(string) }))
  default = {}
  validation {
    condition     = alltrue([for q in values(var.schedule_override_queries) : (q.schedule_id == null) != (q.schedule_key == null)])
    error_message = "Choose exactly one schedule_key or schedule_id."
  }
}
data "anomaly_schedule_overrides" "this" {
  for_each    = var.schedule_override_queries
  schedule_id = each.value.schedule_key == null ? each.value.schedule_id : local.schedule_ids[each.value.schedule_key]
  depends_on  = [anomaly_schedule_override.this]
}
output "schedule_override_results" {
  value = { for k, v in data.anomaly_schedule_overrides.this : k => v.overrides }
}

variable "route_debug" {
  type      = map(object({ integration_key = optional(string), routing_key = optional(string), request = string }))
  default   = {}
  sensitive = true
  validation {
    condition     = alltrue([for q in values(var.route_debug) : (q.integration_key == null) != (q.routing_key == null)])
    error_message = "Choose exactly one local integration_key or external routing_key."
  }
}
data "anomaly_route_debug" "this" {
  for_each        = nonsensitive(toset(keys(var.route_debug)))
  integration_key = var.route_debug[each.key].integration_key == null ? var.route_debug[each.key].routing_key : anomaly_integration.this[var.route_debug[each.key].integration_key].key
  request         = var.route_debug[each.key].request
}
output "route_debug" {
  sensitive = true
  value     = data.anomaly_route_debug.this
}
