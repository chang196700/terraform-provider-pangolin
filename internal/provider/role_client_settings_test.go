package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chang196700/terraform-provider-pangolin/internal/client"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// roleClientSettingsKeys is the strict POST body of
// server/private/routers/roleClientSettings/updateRoleClientSettings.ts.
var roleClientSettingsKeys = []string{"enabled", "exitNodeLocked", "exitNodeSiteResourceId", "exitNodeTakesPrecedence", "matchDomains", "mtu", "overrideDns", "preferLocalRoutes", "primaryDns", "secondaryDns", "tunnelDns"}

// roleClientSettingsFixture mirrors the 1.27 handlers: GET returns defaults
// when no row exists, POST upserts, exitNodeLocked is stored as false without
// an exit node, and an empty matchDomains list is stored as null. A role
// listed in gone answers 404, as verifyApiKeyRoleAccess does for a missing role.
type roleClientSettingsFixture struct {
	mu   sync.Mutex
	rows map[string]Object
	gone map[string]bool
	last Object
}

func (f *roleClientSettingsFixture) handler(t *testing.T) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		roleID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/v1/role/"), "/client-settings")
		if roleID == r.URL.Path || !strings.HasSuffix(r.URL.Path, "/client-settings") || f.gone[roleID] {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodGet:
			row := f.rows[roleID]
			if row == nil {
				row = Object{"enabled": false, "exitNodeLocked": false}
				for _, k := range roleClientSettingsKeys {
					if _, ok := row[k]; !ok {
						row[k] = nil
					}
				}
			}
			writeRoleClientSettings(w, row)
		case http.MethodPost:
			var body Object
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("invalid body: %v", err)
			}
			keys := make([]string, 0, len(body))
			for k := range body {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			if strings.Join(keys, ",") != strings.Join(roleClientSettingsKeys, ",") {
				w.WriteHeader(http.StatusBadRequest)
				t.Errorf("strict body rejected, keys: %v", keys)
				return
			}
			if body["exitNodeSiteResourceId"] == nil {
				body["exitNodeLocked"] = false
			}
			if d, ok := body["matchDomains"].([]any); ok && len(d) == 0 {
				body["matchDomains"] = nil
			}
			f.rows[roleID], f.last = body, body
			writeRoleClientSettings(w, body)
		default:
			http.NotFound(w, r)
		}
	}
}

func writeRoleClientSettings(w http.ResponseWriter, data Object) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Object{"success": true, "error": false, "status": 200, "data": data})
}

func TestAccRoleClientSettings(t *testing.T) {
	f := &roleClientSettingsFixture{rows: map[string]Object{}}
	address := "pangolin_role_client_settings.test"
	runLifecycle(t, lifecycleCase{
		Resource:         "role_client_settings",
		CreateAttributes: "role_id = \"7\"\noverride_dns = true\nprimary_dns = \"10.0.0.53\"\nmatch_domains = [\"corp.example.com\", \"*.int.example.com\"]",
		UpdateAttributes: "role_id = \"7\"\noverride_dns = true\nprimary_dns = \"10.0.0.53\"\nsecondary_dns = \"fd00::53\"\nmtu = 1380",
		ImportID:         "7",
		Handler:          f.handler(t),
		Remove:           func() { f.mu.Lock(); defer f.mu.Unlock(); delete(f.rows, "7") },
		Exists: func() bool {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.rows["7"] != nil && f.rows["7"]["enabled"] == true
		},
		Checks: []resource.TestCheckFunc{
			resource.TestCheckResourceAttr(address, "id", "7"),
			resource.TestCheckResourceAttr(address, "enabled", "true"),
			resource.TestCheckResourceAttr(address, "match_domains.#", "2"),
			resource.TestCheckTypeSetElemAttr(address, "match_domains.*", "*.int.example.com"),
			resource.TestCheckNoResourceAttr(address, "mtu"),
		},
		UpdateChecks: []resource.TestCheckFunc{
			resource.TestCheckResourceAttr(address, "secondary_dns", "fd00::53"),
			resource.TestCheckResourceAttr(address, "mtu", "1380"),
			resource.TestCheckNoResourceAttr(address, "match_domains.#"),
		},
	})
}

// Settings written outside Terraform are adopted by import without a diff,
// whatever order (and duplicates) the server stored matchDomains in.
func TestAccRoleClientSettingsImportExisting(t *testing.T) {
	f := &roleClientSettingsFixture{rows: map[string]Object{"4": {
		"enabled": true, "overrideDns": true, "tunnelDns": true, "primaryDns": "10.0.0.53", "secondaryDns": "10.0.0.54",
		"mtu": nil, "exitNodeTakesPrecedence": nil, "exitNodeSiteResourceId": nil, "exitNodeLocked": false, "preferLocalRoutes": nil,
		"matchDomains": []any{"*.int.example.com", "corp.example.com", "*.int.example.com"},
	}}}
	server := testHTTPServer(t, f.handler(t))
	config := fmt.Sprintf(`provider "pangolin" {
  endpoint = %q
  api_key  = "lifecycle-fixture-key"
}
resource "pangolin_role_client_settings" "test" {
  role_id       = "4"
  override_dns  = true
  tunnel_dns    = true
  primary_dns   = "10.0.0.53"
  secondary_dns = "10.0.0.54"
  match_domains = ["corp.example.com", "*.int.example.com"]
}
`, server.URL+"/v1")
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: config, ResourceName: "pangolin_role_client_settings.test", ImportState: true, ImportStateId: "4", ImportStatePersist: true},
			{Config: config, PlanOnly: true, ExpectNonEmptyPlan: false},
		},
	})
}

// The exit node ID round-trips between the numeric API value and the string
// attribute, the data source reads the same object, and a role deleted outside
// Terraform drops the resource from state instead of failing the refresh.
func TestAccRoleClientSettingsExitNodeAndMissingRole(t *testing.T) {
	f := &roleClientSettingsFixture{rows: map[string]Object{}, gone: map[string]bool{}}
	server := testHTTPServer(t, f.handler(t))
	managed := fmt.Sprintf(`provider "pangolin" {
  endpoint = %q
  api_key  = "lifecycle-fixture-key"
}
resource "pangolin_role_client_settings" "test" {
  role_id                    = "9"
  exit_node_site_resource_id = "3"
  exit_node_locked           = true
}
`, server.URL+"/v1")
	withData := managed + `data "pangolin_role_client_settings" "test" {
  role_id = pangolin_role_client_settings.test.role_id
}
`
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{Config: withData, Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("pangolin_role_client_settings.test", "exit_node_site_resource_id", "3"),
				resource.TestCheckResourceAttr("pangolin_role_client_settings.test", "exit_node_locked", "true"),
				resource.TestCheckResourceAttr("data.pangolin_role_client_settings.test", "exit_node_site_resource_id", "3"),
				resource.TestCheckResourceAttr("data.pangolin_role_client_settings.test", "enabled", "true"),
			)},
			{PreConfig: func() { f.mu.Lock(); defer f.mu.Unlock(); f.gone["9"] = true }, Config: managed, PlanOnly: true, ExpectNonEmptyPlan: true},
		},
	})
}

func TestRoleClientSettingsDeleteDisablesAndClears(t *testing.T) {
	f := &roleClientSettingsFixture{rows: map[string]Object{}}
	srv := testHTTPServer(t, f.handler(t))
	c, err := client.New(srv.URL+"/v1", "lifecycle-fixture-key", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	d := roleClientSettingsDefinition()
	if err := d.DeleteFunc(context.Background(), c, Values{"role_id": "7", "primary_dns": "10.0.0.53"}); err != nil {
		t.Fatal(err)
	}
	for _, k := range roleClientSettingsKeys {
		want := any(nil)
		if k == "enabled" || k == "exitNodeLocked" {
			want = false
		}
		if f.last[k] != want {
			t.Fatalf("delete sent %s=%v, want %v", k, f.last[k], want)
		}
	}
}

func TestRoleClientSettingsValidate(t *testing.T) {
	d := roleClientSettingsDefinition()
	for name, v := range map[string]Values{
		"bad dns":       {"primary_dns": "dns.example.com"},
		"empty domains": {"match_domains": []any{}},
		"empty domain":  {"match_domains": []any{""}},
		"blank domain":  {"match_domains": []any{"  "}},
		"padded domain": {"match_domains": []any{" corp.example.com"}},
		"lock no exit":  {"exit_node_locked": true},
	} {
		if err := d.Validate(v); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
	if err := d.Validate(Values{"primary_dns": "fd00::53", "match_domains": []any{"*.example.com"}, "exit_node_locked": true, "exit_node_site_resource_id": "3"}); err != nil {
		t.Fatal(err)
	}
}
