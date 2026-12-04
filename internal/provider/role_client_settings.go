package provider

import (
	"context"
	"fmt"
	"net"
	"strings"

	"github.com/chang196700/terraform-provider-pangolin/internal/client"
)

// Role client settings arrived with Pangolin 1.27.0, after the 1.24.0 OpenAPI
// baseline. The server stores one row per role and offers only GET and an
// upsert POST whose strict body requires every key, so this resource always
// sends the complete object and destroys by disabling the row.
func init() { registerDefinitions(roleClientSettingsDefinitions) }

func roleClientSettingsDefinitions() []Definition {
	return []Definition{roleClientSettingsDefinition()}
}

func roleClientSettingsDefinition() Definition {
	minMTU, maxMTU := float64(576), float64(65535)
	matchDomains := StringSet("matchDomains")
	matchDomains.Default = nil

	d := Definition{
		Name:         "role_client_settings",
		Description:  "Manages the client settings (DNS, split DNS, MTU, exit node) that Pangolin pushes to the clients of a role's members. Settings are never merged across roles: a user or machine client with several enabled roles gets only the enabled role with the lowest role ID. Requires Pangolin 1.27.0 or later with a valid license and the client settings feature. Creating the resource replaces settings that already exist for the role; import to adopt them instead. Destroying the resource disables the settings and clears every value. Import as role_id.",
		IDField:      "roleId",
		ImportFields: []string{"role_id"},
		Read:         Endpoint{Method: "GET", Path: "/role/{role_id}/client-settings"},
		Update:       Endpoint{Method: "POST", Path: "/role/{role_id}/client-settings"},
		Fields: map[string]Field{
			"role_id":                    Local(Immutable(Required(ID("roleId")))),
			"enabled":                    WithDefault(Bool("enabled"), true),
			"override_dns":               Bool("overrideDns"),
			"tunnel_dns":                 Bool("tunnelDns"),
			"primary_dns":                String("primaryDns"),
			"secondary_dns":              String("secondaryDns"),
			"match_domains":              matchDomains,
			"mtu":                        Int("mtu"),
			"exit_node_site_resource_id": ID("exitNodeSiteResourceId"),
			"exit_node_locked":           WithDefault(Bool("exitNodeLocked"), false),
			"exit_node_takes_precedence": Bool("exitNodeTakesPrecedence"),
			"prefer_local_routes":        Bool("preferLocalRoutes"),
		},
	}

	descriptions := map[string]string{
		"role_id":                    "Role whose members receive these settings.",
		"enabled":                    "Whether the settings are applied to the role's members.",
		"override_dns":               "Whether clients use primary_dns and secondary_dns instead of their system resolvers.",
		"tunnel_dns":                 "Whether DNS queries are sent through the tunnel.",
		"primary_dns":                "Primary DNS server, an IPv4 or IPv6 address.",
		"secondary_dns":              "Secondary DNS server, an IPv4 or IPv6 address.",
		"match_domains":              "Split DNS: only names matching these domain patterns use the configured DNS servers. 1 to 256 entries of 1 to 255 characters; omit the attribute instead of setting an empty set. Order is not significant.",
		"mtu":                        "Tunnel MTU, 576 to 65535.",
		"exit_node_site_resource_id": "Gateway private resource in the role's organization that clients use as exit node.",
		"exit_node_locked":           "Whether users are prevented from changing the exit node. Requires exit_node_site_resource_id.",
		"exit_node_takes_precedence": "Whether the exit node takes precedence over other routes.",
		"prefer_local_routes":        "Whether local network routes are preferred over tunnel routes.",
	}
	for name, text := range descriptions {
		SetField(&d, name, func(f *Field) {
			f.Description = text
			if name != "role_id" && f.Default == nil {
				f.Nullable = true
			}
		})
	}
	SetField(&d, "mtu", func(f *Field) { f.Min, f.Max = &minMTU, &maxMTU })

	d.Validate = func(v Values) error {
		for _, key := range []string{"primary_dns", "secondary_dns"} {
			if v[key] != nil && net.ParseIP(Text(v[key])) == nil {
				return fmt.Errorf("%s must be an IPv4 or IPv6 address", key)
			}
		}
		if v["match_domains"] != nil {
			domains := Strings(v["match_domains"])
			if len(domains) == 0 || len(domains) > 256 {
				return fmt.Errorf("match_domains must contain 1 to 256 entries; omit it to clear")
			}
			for _, domain := range domains {
				if n := len([]rune(domain)); n == 0 || n > 255 {
					return fmt.Errorf("match_domains entries must be 1 to 255 characters")
				}
				// The server trims entries, so padded values would not round-trip.
				if strings.TrimSpace(domain) != domain {
					return fmt.Errorf("match_domains entries must not have leading or trailing whitespace")
				}
			}
		}
		// The server stores exitNodeLocked as false without an exit node.
		if v["exit_node_locked"] == true && v["exit_node_site_resource_id"] == nil {
			return fmt.Errorf("exit_node_locked requires exit_node_site_resource_id")
		}
		return nil
	}

	write := func(ctx context.Context, c *client.Client, v Values) (Object, error) {
		// An update body carries null for every unset nullable field, which
		// is the complete object the strict POST requires.
		body, err := Body(d, v, false)
		if err != nil {
			return nil, err
		}
		o, err := Call(ctx, c, d.Update, v, body)
		if o != nil {
			o["roleId"] = Text(v["role_id"])
		}
		return o, err
	}
	d.CreateFunc = write
	d.DeleteFunc = func(ctx context.Context, c *client.Client, v Values) error {
		_, err := write(ctx, c, Values{"role_id": v["role_id"], "enabled": false, "exit_node_locked": false})
		return err
	}
	d.EnrichRead = func(_ context.Context, _ *client.Client, v Values, o Object) error {
		o["roleId"] = Text(v["role_id"])
		// The server stores matchDomains as sent, duplicates included; a
		// Terraform set cannot hold duplicates.
		if domains, ok := o["matchDomains"].([]any); ok {
			seen, unique := map[string]bool{}, []any{}
			for _, domain := range domains {
				if !seen[Text(domain)] {
					seen[Text(domain)] = true
					unique = append(unique, domain)
				}
			}
			o["matchDomains"] = unique
		}
		return nil
	}
	d.ImportFunc = func(id string) (Values, error) {
		if _, err := wireValue(d.Fields["role_id"], id); err != nil {
			return nil, fmt.Errorf("expected import ID role_id: %w", err)
		}
		return Values{"role_id": id, "id": id}, nil
	}

	return d
}
