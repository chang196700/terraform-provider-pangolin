---
page_title: "pangolin_role_client_settings Data Source - pangolin"
description: |-
  Reads an existing role client settings.
---

# pangolin_role_client_settings (Data Source)

Reads an existing role client settings.

## Example Usage

```terraform
data "pangolin_role_client_settings" "example" {
  role_id = "1"
}
```

## Schema

| Attribute | Type | Usage | Description |
|---|---|---|---|
| `enabled` | Bool | Read-only | Whether the settings are applied to the role's members. Default: `true`. |
| `exit_node_locked` | Bool | Read-only | Whether users are prevented from changing the exit node. Requires exit_node_site_resource_id. Default: `false`. |
| `exit_node_site_resource_id` | String (numeric API ID) | Read-only | Gateway private resource in the role's organization that clients use as exit node. |
| `exit_node_takes_precedence` | Bool | Read-only | Whether the exit node takes precedence over other routes. |
| `id` | String | Read-only |  |
| `match_domains` | Set of String | Read-only | Split DNS: only names matching these domain patterns use the configured DNS servers. 1 to 256 entries of 1 to 255 characters; omit the attribute instead of setting an empty set. Order is not significant. |
| `mtu` | Int | Read-only | Tunnel MTU, 576 to 65535. |
| `override_dns` | Bool | Read-only | Whether clients use primary_dns and secondary_dns instead of their system resolvers. |
| `prefer_local_routes` | Bool | Read-only | Whether local network routes are preferred over tunnel routes. |
| `primary_dns` | String | Read-only | Primary DNS server, an IPv4 or IPv6 address. |
| `role_id` | String (numeric API ID) | Required, replacement | Role whose members receive these settings. Retained in state when the API does not return it. |
| `secondary_dns` | String | Read-only | Secondary DNS server, an IPv4 or IPv6 address. |
| `tunnel_dns` | Bool | Read-only | Whether DNS queries are sent through the tunnel. |
