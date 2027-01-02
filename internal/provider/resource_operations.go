package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const operationsPath = "/api/v1/operations"

type operationResource struct {
	client *client
	kind   string
}

func NewStatusPageResource() resource.Resource { return &operationResource{kind: "page"} }

func NewRunbookResource() resource.Resource { return &operationResource{kind: "runbook"} }

func (r *operationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_runbook"
	if r.kind == "page" {
		resp.TypeName = req.ProviderTypeName + "_status_page"
	}
}

func (r *operationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData != nil {
		r.client = req.ProviderData.(*client)
	}
}

func immutableString() schema.StringAttribute {
	return schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
}

func (r *operationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	a := map[string]schema.Attribute{"team_id": immutableString(), "id": schema.StringAttribute{Computed: true, Sensitive: r.kind == "page", Description: "Operation ID. For status pages this is the private URL key."}}
	resp.Schema = schema.Schema{Attributes: a, Description: "Enterprise incident runbook. Requires a user session. Changes replace the rule. Destroy disables it."}
	if r.kind == "page" {
		resp.Schema.Description = "Status page. Title and client changes replace the page and its URL. Destroy disables access and removes subscriptions."
		a["title"] = immutableString()
		a["client"] = schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "Enterprise client. Supply readers, including an empty set for a locked page."}
		a["readers"] = schema.SetAttribute{Optional: true, Sensitive: true, ElementType: types.StringType, Description: "Enterprise allowlist of lowercase email addresses. Omit for a link-only page. Removing the allowlist replaces the page.", PlanModifiers: []planmodifier.Set{setplanmodifier.RequiresReplaceIf(func(_ context.Context, req planmodifier.SetRequest, resp *setplanmodifier.RequiresReplaceIfFuncResponse) {
			resp.RequiresReplace = req.PlanValue.IsNull()
		}, "Removing access restrictions replaces the page.", "Removing access restrictions replaces the page.")}}
		return
	}
	a["name"] = immutableString()
	trigger := immutableString()
	trigger.Validators = []validator.String{stringvalidator.OneOf("create", "declare", "mitigate", "restore", "close")}
	a["trigger"] = trigger
	for _, k := range []string{"service", "contains"} {
		a[k] = schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	}
	a["min_episodes"] = schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}}
	a["steps"] = schema.ListNestedAttribute{Required: true, PlanModifiers: []planmodifier.List{listplanmodifier.RequiresReplace()}, NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
		"kind": schema.StringAttribute{Required: true, Validators: []validator.String{stringvalidator.OneOf("task", "status_draft", "assign", "note")}},
		"text": schema.StringAttribute{Required: true, Description: "Step text or team member ID for assign."},
		"when": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), Validators: []validator.String{stringvalidator.OneOf("", "always", "assigned", "unassigned", "linked", "unlinked")}},
	}}}
}

type pageModel struct {
	ID      types.String `tfsdk:"id"`
	Team    string       `tfsdk:"team_id"`
	Title   string       `tfsdk:"title"`
	Client  *string      `tfsdk:"client"`
	Readers []string     `tfsdk:"readers"`
}

type runbookStep struct {
	Kind string `tfsdk:"kind" json:"kind"`
	Text string `tfsdk:"text" json:"text"`
	When string `tfsdk:"when" json:"when"`
}

type runbookModel struct {
	ID       types.String  `tfsdk:"id"`
	Team     string        `tfsdk:"team_id"`
	Name     string        `tfsdk:"name"`
	Trigger  string        `tfsdk:"trigger"`
	Service  string        `tfsdk:"service"`
	Contains string        `tfsdk:"contains"`
	Min      int64         `tfsdk:"min_episodes"`
	Steps    []runbookStep `tfsdk:"steps"`
}

func (r *operationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	p := map[string]any{"kind": r.kind, "action": "create"}
	if r.kind == "page" {
		var m pageModel
		resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		p["team_id"], p["title"] = m.Team, m.Title
		if m.Client != nil {
			if m.Readers == nil || *m.Client == "" {
				resp.Diagnostics.AddError("Invalid client page", "Supply a non-empty client and an explicit readers set.")
				return
			}
			p["client"] = *m.Client
		}
		if m.Readers != nil {
			p["readers"] = m.Readers
		}
	} else {
		var m runbookModel
		resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
		if resp.Diagnostics.HasError() {
			return
		}
		p["team_id"], p["name"], p["trigger"] = m.Team, m.Name, m.Trigger
		p["service"], p["contains"], p["min_episodes"], p["steps"] = m.Service, m.Contains, m.Min, m.Steps
	}
	// A retry after an ambiguous response could create another page or rule.
	c := *r.client
	c.maxRetries = 0
	result, err := c.post(ctx, operationsPath, p)
	if err != nil {
		resp.Diagnostics.AddError("Create "+r.kind+" failed", err.Error())
		return
	}
	id := strFromMap(result, "id")
	if id == "" {
		resp.Diagnostics.AddError("Missing operation ID", "The API did not return an ID.")
		return
	}
	resp.State.Raw = req.Plan.Raw
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func (r *operationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var team, id string
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("team_id"), &team)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := r.client.post(ctx, operationsPath, map[string]any{"team_id": team, "kind": r.kind, "action": "list"})
	if err != nil {
		if isNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("List "+r.kind+" failed", err.Error())
		return
	}
	items, ok := result["items"].([]any)
	if !ok {
		resp.Diagnostics.AddError("Invalid operation list", "Expected an array.")
		return
	}
	for _, item := range mapSliceFromMap(result, "items") {
		if strFromMap(item, "id") != id {
			continue
		}
		data, ok := item["data"].(map[string]any)
		if !ok {
			resp.Diagnostics.AddError("Missing operation data", "Expected a data object.")
			return
		}
		if r.kind == "page" {
			m := pageModel{ID: types.StringValue(id), Team: team, Title: strFromMap(data, "title")}
			if v, ok := data["client"].(string); ok {
				m.Client = &v
			}
			if _, ok := data["readers"]; ok {
				m.Readers = append([]string{}, stringSliceFromMap(data, "readers")...)
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		} else {
			m := runbookModel{ID: types.StringValue(id), Team: team, Name: strFromMap(data, "name"), Trigger: strFromMap(data, "trigger"), Contains: strFromMap(data, "contains"), Service: strFromMap(data, "service"), Min: int64FromMap(data, "min_episodes", 0)}
			for _, s := range mapSliceFromMap(data, "steps") {
				m.Steps = append(m.Steps, runbookStep{Kind: strFromMap(s, "kind"), Text: strFromMap(s, "text"), When: strFromMap(s, "when")})
			}
			resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
		}
		return
	}
	if len(items) >= 200 {
		resp.Diagnostics.AddError("Incomplete operation list", "The API returned its limit of 200 entries. Cannot confirm deletion.")
		return
	}
	resp.State.RemoveResource(ctx)
}

func (r *operationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	if r.kind != "page" {
		resp.Diagnostics.AddError("Runbook replacement required", "Runbooks are immutable.")
		return
	}
	var m pageModel
	var id string
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	result, err := r.client.post(ctx, operationsPath, map[string]any{"team_id": m.Team, "id": id, "kind": "page", "action": "access", "readers": m.Readers})
	if err != nil {
		resp.Diagnostics.AddError("Update page access failed", err.Error())
		return
	}
	if !boolFromMap(result, "changed", false) {
		resp.Diagnostics.AddError("Update page access failed", "Page unavailable.")
		return
	}
	m.ID = types.StringValue(id)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *operationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var team, id string
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("team_id"), &team)...)
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.post(ctx, operationsPath, map[string]any{"team_id": team, "id": id, "kind": r.kind, "action": "disable"})
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Disable "+r.kind+" failed", err.Error())
	}
}

func (r *operationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importPair(ctx, req, resp, "id")
}

func importPair(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, key string) {
	team, id, ok := strings.Cut(req.ID, "/")
	if !ok || team == "" || id == "" || strings.Contains(id, "/") {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected team_id/%s.", key))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("team_id"), team)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(key), id)...)
}
