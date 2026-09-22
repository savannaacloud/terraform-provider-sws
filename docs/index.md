---
page_title: "Savannaa Provider"
description: |-
  Terraform provider for Savannaa Cloud — manage compute, networking, storage,
  load balancers, DNS, Kubernetes, managed databases, object storage, and
  long-tail managed services via the Savannaa API.
---

# Savannaa Provider

Provision and manage [Savannaa Cloud](https://savannaa.com) infrastructure
with Terraform / OpenTofu. The provider talks to the Savannaa public API
(`https://savannaa.com/api/...`) using your account's API key.

## Quick start

```hcl
terraform {
  required_providers {
    sws = {
      source  = "savannaacloud/sws"
      version = "~> 0.5"
    }
  }
}

provider "sws" {
  # Reads SWS_API_URL / SWS_API_KEY / SWS_PROJECT_NAME / SWS_REGION
  # from the environment by default. Or set them explicitly:
  api_url      = "https://savannaa.com"   # the default
  api_key      = var.sws_api_key          # better: leave it out and export SWS_API_KEY
  project_name = "user-yourname"
  region       = "ng-abuja-1"
}

data "sws_image" "ubuntu" { name = "Ubuntu 22.04 LTS" }
data "sws_plan"  "small"  { name = "m1.small" }

resource "sws_keypair" "admin" {
  name       = "admin"
  public_key = file("~/.ssh/id_rsa.pub")
}

resource "sws_network" "app" {
  name = "app-net"
  # An inline /24 subnet is created automatically. Override with `cidr`,
  # or set `cidr = ""` to skip and add subnets explicitly via sws_subnet.
}

resource "sws_instance" "web" {
  name       = "web-01"
  plan       = data.sws_plan.small.name
  image      = data.sws_image.ubuntu.id
  network_id = sws_network.app.id
  keypair    = sws_keypair.admin.name
  public_ip  = true   # allocates + associates a floating IP after ACTIVE
}

output "ip" { value = sws_instance.web.ip_address }
```

## Regions

Everything is scoped to a region. The live ones today:

| Slug | Location |
|------|----------|
| `ng-lagos-1` | Lagos, Nigeria |
| `ng-abuja-1` | Abuja, Nigeria |

Planned regions (`gh-accra-1`, `ke-nairobi-1`, `za-capetown-1`, `tz-daressalaam-1`,
`ma-casablanca-1`) are listed by the data source but cannot be deployed into yet.

Rather than copying a slug out of a document that can age, read them from the platform:

```hcl
data "sws_regions" "all" {}

output "available" { value = data.sws_regions.all.ids }     # ["ng-lagos-1", "ng-abuja-1"]
output "current"   { value = data.sws_regions.all.current } # this provider's region
```

⚠ A resource is created in the region its provider block names — **check it matches the
one you are looking at in the console** before the first apply. Use provider aliases to
manage more than one region from a single configuration.

## Authentication

Generate an API key in the console at **Account → API Keys** (`ctk_…`).
Then either set environment variables:

```bash
export SWS_API_URL="https://savannaa.com"
export SWS_API_KEY="ctk_…"            # full key, not just prefix
export SWS_PROJECT_NAME="user-yourname"
export SWS_REGION="ng-abuja-1"        # or ng-lagos-1
```

Or pass them in the `provider` block (never commit the key to git — mark the variable
`sensitive = true` and supply it as `TF_VAR_sws_api_key`).

See the [state, credentials and importing guide](guides/state-and-credentials.md) for
remote-state backends, what to git-ignore, and how to adopt infrastructure that already
exists.

## Importing what the console created

Every resource in this provider supports `terraform import`, and each resource page
documents its import id. The rule that matters: **a `terraform plan` straight after an
import must report no changes** — that is verified end to end (create through the API →
import → plan) before each release, so an adopted resource is never planned for
replacement.

```bash
terraform import sws_network.app 8f14e45f-ceea-467a-9e38-0f2a1b3c4d5e
terraform plan          # No changes. Your infrastructure matches the configuration.
```

## Schema

### Optional

- `api_url` (String) — Savannaa API base URL. Default `https://savannaa.com` or env `SWS_API_URL`.
- `api_key` (String, Sensitive) — API key from **Account → API Keys**. Default env `SWS_API_KEY`.
- `project_name` (String) — Project name. Default env `SWS_PROJECT_NAME`.
- `region` (String) — the region slug to work in. Default `ng-abuja-1`, or env `SWS_REGION`.

## What's in v0.5

37 resources + 4 data sources covering most of the Savannaa platform.

**Core IaaS:** `sws_instance`, `sws_keypair`, `sws_network`, `sws_subnet`,
`sws_router`, `sws_router_interface`, `sws_floating_ip`, `sws_security_group`,
`sws_security_group_rule`, `sws_volume`, `sws_volume_attachment`,
`sws_volume_snapshot`.

**Load balancing (Octavia):** `sws_load_balancer`, `sws_lb_listener`,
`sws_lb_pool`, `sws_lb_member`, `sws_lb_health_monitor`.

**DNS (Designate):** `sws_dns_zone`, `sws_dns_record`, `sws_private_dns_zone`.

**Managed services:** `sws_object_bucket`, `sws_kubernetes_template`,
`sws_kubernetes_cluster`, `sws_managed_database`, `sws_serverless_container`,
`sws_file_storage`, `sws_cache`, `sws_queue`, `sws_kafka`, `sws_logging`,
`sws_cdn`, `sws_notification`, `sws_pipeline`, `sws_registry`,
`sws_backup_policy`, `sws_bastion`, `sws_vpc_peering`, `sws_vault_secret`,
`sws_alarm`, `sws_tag`.

**Data sources:** `sws_image`, `sws_plan`, `sws_network`, `sws_security_group`
(lookup by name), `sws_cspm_findings`, and **`sws_regions`** — every region with its
slug, so a configuration never hard-codes one.

See the sidebar for each resource's full schema and examples.
