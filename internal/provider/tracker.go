package provider

import (
	"context"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func (r *EscalationChainResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var steps types.List
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("steps"), &steps)...)
	for i, item := range steps.Elements() {
		if item.IsUnknown() || item.IsNull() {
			continue
		}
		a := item.(types.Object).Attributes()
		field := func(k string) string { return strings.TrimSpace(attrStr(a, k)) }
		fail := func(k, msg string) {
			resp.Diagnostics.AddAttributeError(path.Root("steps").AtListIndex(i).AtName(k), "Invalid issue tracker configuration", msg)
		}
		if a["kind"].IsUnknown() || a["tracker_type"].IsUnknown() {
			continue
		}
		tracker := field("tracker_type")
		issue := strings.EqualFold(field("kind"), "CREATE_ISSUE")
		for k, want := range map[string]string{"jira_issue_type": "jira", "yandex_org_id": "yandex_tracker", "yandex_cloud_org_id": "yandex_tracker"} {
			if !a[k].IsNull() && !a[k].IsUnknown() && (!issue || tracker != want || field(k) == "" || field(k) != attrStr(a, k)) {
				fail(k, "Provide a non-empty value without surrounding spaces only for CREATE_ISSUE with "+want+".")
			}
		}
		if !issue {
			continue
		}
		if tracker != attrStr(a, "tracker_type") {
			fail("tracker_type", "Remove surrounding whitespace.")
		}
		switch tracker {
		case "", "redmine", "generic":
			continue
		case "jira", "gitlab", "youtrack", "yandex_tracker":
		default:
			fail("tracker_type", "Expected redmine, generic, jira, gitlab, youtrack or yandex_tracker.")
			continue
		}
		if !a["url"].IsUnknown() {
			raw := field("url")
			u, err := url.Parse(raw)
			if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "?#") || raw != attrStr(a, "url") {
				fail("url", "Use an HTTPS base URL without credentials, query or fragment.")
			}
		}
		if p := field("project"); !a["project"].IsUnknown() && (p == "" || p == "." || p == "..") {
			fail("project", "Supply a project identifier.")
		}
		if !a["token_env"].IsUnknown() && field("token_env") == "" {
			fail("token_env", "Supply the server environment variable containing the token.")
		}
		if attrStr(a, "token") != "" {
			fail("token", "Native trackers only accept token_env.")
		}
		if tracker == "yandex_tracker" && !a["yandex_org_id"].IsUnknown() && !a["yandex_cloud_org_id"].IsUnknown() && (field("yandex_org_id") == "") == (field("yandex_cloud_org_id") == "") {
			fail("yandex_org_id", "Supply exactly one of yandex_org_id and yandex_cloud_org_id.")
		}
	}
}
