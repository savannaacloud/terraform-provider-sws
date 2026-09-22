---
page_title: "State, credentials and importing existing infrastructure"
subcategory: "Guides"
description: |-
  Where Terraform keeps its state, how to give the provider credentials without
  committing them, and how to adopt resources that were created in the console.
---

# State, credentials and importing

Three things every practitioner needs right after `terraform init` succeeds.

## Credentials

The provider reads its configuration from the environment first, so nothing has to live
in a `.tf` file:

```bash
export SWS_API_KEY="ctk_…"             # Console → API & IaC → API Keys (the full key, shown once)
export SWS_REGION="ng-abuja-1"         # or ng-lagos-1
export SWS_PROJECT_NAME="user-yourname"
# export SWS_API_URL="https://savannaa.com"   # the default; set only for a private deployment
```

```hcl
provider "sws" {}   # everything comes from the environment
```

If you prefer variables, mark them sensitive so the value never appears in plan output,
CI logs or `terraform show`:

```hcl
variable "sws_api_key" {
  type        = string
  sensitive   = true
  description = "Savannaa API key (ctk_…). Supply with TF_VAR_sws_api_key, never a .tfvars in git."
}

provider "sws" {
  api_key = var.sws_api_key
  region  = "ng-abuja-1"
}
```

**Never commit** `terraform.tfvars`, `*.auto.tfvars` or a key inside a `provider` block.
A leaked key is a working credential for your whole project: revoke it in the console
(**API & IaC → API Keys**) and rotate rather than editing the file.

Good hygiene the platform supports directly:

- **Scope the key.** A key holds `{service}:{read|write}` scopes; a plan-only pipeline
  needs read scopes, a deploying pipeline the writes it actually performs.
- **Pin the source address.** A key can carry a CIDR allowlist, so a leaked key is
  useless outside your runners.
- **Rotate without downtime.** *Rotate* issues a second secret and retires the old one
  after an overlap — change the CI secret during the overlap, no failed applies.
- **Prefer a service account** for automation: it is a machine identity with roles, its
  tokens expire and can be rolled, and everything it does shows up in its activity trail.

## State

Terraform's state file holds the real ids of everything it manages, and it holds them in
**plain text** — including any attribute the provider marks sensitive. Treat it like a
credential.

### Local state (the default)

Fine for a single operator experimenting. `terraform.tfstate` and `*.tfstate.backup` must
be **git-ignored**, and there is no locking — two people running `apply` from two laptops
will corrupt each other's view.

```gitignore
terraform.tfstate
terraform.tfstate.backup
.terraform/
*.tfvars
```

### Remote state (anything beyond one person)

Use a backend that offers **locking** so concurrent applies are serialised. The provider
does not care which one you choose — any S3-compatible object store works with the `s3`
backend:

```hcl
terraform {
  backend "s3" {
    bucket                      = "tfstate-prod"
    key                         = "savannaa/network/terraform.tfstate"
    region                      = "us-east-1"        # required by the backend; ignored by most S3-compatible services
    endpoints                   = { s3 = "https://s3.example.com" }
    use_lockfile                = true               # object-lock based locking (OpenTofu 1.8+ / Terraform 1.10+)
    encrypt                     = true
    skip_credentials_validation = true
    skip_region_validation      = true
    skip_requesting_account_id  = true
  }
}
```

OpenTofu also supports **state encryption** on top of any backend, which is worth turning
on given what state contains:

```hcl
terraform {
  encryption {
    key_provider "pbkdf2" "k" { passphrase = var.state_passphrase }
    method "aes_gcm" "m" { keys = key_provider.pbkdf2.k }
    state { method = method.aes_gcm.m }
    plan  { method = method.aes_gcm.m }
  }
}
```

> **Savannaa Object Storage is not a state backend today.** Buckets are managed through
> the console and the API, but there is no public S3 host to point a backend at, so use
> your own S3-compatible store (or an HTTP/Terraform Cloud backend) for state. This page
> will say otherwise the day that endpoint exists.

Whatever you choose: one state per environment (never share prod and staging state),
restrict who can read the bucket, and turn on versioning so a bad apply can be rolled back.

## Importing infrastructure created in the console

Everything you clicked into existence can be adopted without recreating it. **Every
resource in this provider supports import**, and each resource page documents its import
id — the id you can copy from the console or read from the API.

The loop, resource by resource:

```bash
# 1. write the resource block (name and required arguments; leave computed fields out)
cat >> main.tf <<'HCL'
resource "sws_network" "app" {
  name = "app-net"
}
HCL

# 2. adopt it (the id is the network's UUID from Console → Networking, or GET /api/v1/network/networks)
terraform import sws_network.app 8f14e45f-ceea-467a-9e38-0f2a1b3c4d5e

# 3. the proof: a plan straight after an import must be empty
terraform plan          # "No changes. Your infrastructure matches the configuration."
```

If step 3 shows a diff, the configuration does not match reality — fix the HCL (not the
cloud) until the plan is empty, then carry on.

Import ids at a glance (the full list, with arguments and attributes, is on each resource
page):

| Resource | Import id | Example |
|---|---|---|
| `sws_instance` | instance id | `terraform import sws_instance.web 2f1b3a4c-…` |
| `sws_network` | network id | `terraform import sws_network.app 8f14e45f-…` |
| `sws_subnet` | subnet id | `terraform import sws_subnet.app 0a1b2c3d-…` |
| `sws_router` | router id | `terraform import sws_router.edge 4d5e6f70-…` |
| `sws_security_group` | security group id | `terraform import sws_security_group.web 3m4n5o6p-…` |
| `sws_security_group_rule` | rule id | `terraform import sws_security_group_rule.https 6p7q8r9s-…` |
| `sws_volume` | volume id | `terraform import sws_volume.data vol-9x8y7z0` |
| `sws_volume_attachment` | `<instance_id>/<volume_id>` | `terraform import sws_volume_attachment.data 2f1b3a4c-…/vol-9x8y…` |
| `sws_floating_ip` | public IP id | `terraform import sws_floating_ip.edge fip-9s0t1u` |
| `sws_load_balancer` | load balancer id | `terraform import sws_load_balancer.web lb-1a2b3c` |
| `sws_managed_database` | database id | `terraform import sws_managed_database.main db-4d5e6f` |
| `sws_dns_zone` | zone id | `terraform import sws_dns_zone.example 7g8h9i0j-…` |
| `sws_cspm_control` | control id | `terraform import sws_cspm_control.ebs1 SAV-EBS.1` |
| `sws_cspm_suppression` | `<control_id>\|<resource_arn>` | `terraform import sws_cspm_suppression.x "SAV-EBS.1\|arn:…"` |

Adopting a whole estate is easiest with **import blocks** (Terraform 1.5+ / OpenTofu 1.6+),
which let you plan the adoption before touching state and can even generate the HCL:

```hcl
import {
  to = sws_network.app
  id = "8f14e45f-ceea-467a-9e38-0f2a1b3c4d5e"
}
```

```bash
terraform plan -generate-config-out=generated.tf
```

## Getting the ids

- The console shows the id on every resource's detail page.
- The API returns them: `curl -H "Authorization: Bearer $SWS_API_KEY" -H "X-Region: $SWS_REGION" https://savannaa.com/api/v1/network/networks`
- Collections page with `?per_page=` + `?cursor=` if the list is long.
