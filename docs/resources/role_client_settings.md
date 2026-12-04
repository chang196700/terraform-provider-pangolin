---
page_title: "pangolin_role_client_settings Resource - pangolin"
description: |-
  Manages the client settings (DNS, split DNS, MTU, exit node) that Pangolin pushes to the clients of a role's members. Settings are never merged across roles: a user or machine client with several enabled roles gets only the enabled role with the lowest role ID. Requires Pangolin 1.27.0 or later with a valid license and the client settings feature. Creating the resource replaces settings that already exist for the role; import to adopt them instead. Destroying the resource disables the settings and clears every value. Import as role_id.
---

# pangolin_role_client_settings (Resource)

Manages the client settings (DNS, split DNS, MTU, exit node) that Pangolin pushes to the clients of a role's members. Settings are never merged across roles: a user or machine client with several enabled roles gets only the enabled role with the lowest role ID. Requires Pangolin 1.27.0 or later with a valid license and the client settings feature. Creating the resource replaces settings that already exist for the role; import to adopt them instead. Destroying the resource disables the settings and clears every value. Import as role_id.

## Example Usage

```terraform
resource "pangolin_role_client_settings" "example" {
  match_domains = ["corp.example.com"]
  override_dns  = true
  primary_dns   = "10.0.0.53"
  role_id       = "1"
}
```

## Schema

| Attribute | Type | Usage | Description |
|---|---|---|---|
| `enabled` | Bool | Optional | Whether the settings are applied to the role's members. Default: `true`. |
| `exit_node_locked` | Bool | Optional | Whether users are prevented from changing the exit node. Requires exit_node_site_resource_id. Default: `false`. |
| `exit_node_site_resource_id` | String (numeric API ID) | Optional | Gateway private resource in the role's organization that clients use as exit node. |
| `exit_node_takes_precedence` | Bool | Optional | Whether the exit node takes precedence over other routes. |
| `id` | String | Read-only |  |
| `match_domains` | Set of String | Optional | Split DNS: only names matching these domain patterns use the configured DNS servers. 1 to 256 entries of 1 to 255 characters; omit the attribute instead of setting an empty set. Order is not significant. |
| `mtu` | Int | Optional | Tunnel MTU, 576 to 65535. |
| `override_dns` | Bool | Optional | Whether clients use primary_dns and secondary_dns instead of their system resolvers. |
| `prefer_local_routes` | Bool | Optional | Whether local network routes are preferred over tunnel routes. |
| `primary_dns` | String | Optional | Primary DNS server, an IPv4 or IPv6 address. |
| `role_id` | String (numeric API ID) | Required, replacement | Role whose members receive these settings. Retained in state when the API does not return it. |
| `secondary_dns` | String | Optional | Secondary DNS server, an IPv4 or IPv6 address. |
| `tunnel_dns` | Bool | Optional | Whether DNS queries are sent through the tunnel. |

## Import

```shell
terraform import pangolin_role_client_settings.example '1'
```

Import identity: `role_id`. Import recovers readable metadata; one-time secrets and write-only input values cannot be recovered.

## API compatibility and permissions

Not part of the Pangolin 1.24.0 baseline; contract checked against Pangolin 1.27.2 (`1a4296fc2b3681a168f2f96a5774ada2c220951f`). See [known route limitations](https://github.com/chang196700/terraform-provider-pangolin/blob/main/docs/compatibility.md) and [required API-key actions](https://github.com/chang196700/terraform-provider-pangolin/blob/main/docs/permissions.md). Automated acceptance tests use an HTTP fixture server, not a live Pangolin deployment. Edition-specific operations require the corresponding server capabilities.
