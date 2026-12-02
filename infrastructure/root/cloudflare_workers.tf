resource "cloudflare_worker" "frontend" {
  for_each = toset(var.environments)

  account_id = var.cloudflare_account_id
  name       = "${var.app_name}-${each.key}"

  subdomain = {
    enabled          = true
    previews_enabled = false
  }
}

resource "cloudflare_workers_custom_domain" "frontend" {
  for_each = var.frontend_hostnames

  account_id = var.cloudflare_account_id
  zone_name  = var.cloudflare_zone
  hostname   = each.value
  service    = cloudflare_worker.frontend[each.key].name
}

locals {
  frontend_hosts = {
    for k, worker in cloudflare_worker.frontend :
    k => lookup(var.frontend_hostnames, k, trimsuffix(replace(worker.subdomain.url, "https://", ""), "/"))
  }
}
