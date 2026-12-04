resource "pangolin_role_client_settings" "example" {
  match_domains = ["corp.example.com"]
  override_dns  = true
  primary_dns   = "10.0.0.53"
  role_id       = "1"
}
