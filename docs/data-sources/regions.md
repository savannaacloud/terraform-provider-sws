---
page_title: "sws_regions Data Source - terraform-provider-sws"
subcategory: ""
description: |-
  Every Savannaa region, read from the platform — so a configuration never hard-codes a
  slug that does not exist.
---

# sws_regions (Data Source)

The regions this account can deploy into, straight from the platform. Use it instead of
writing a slug by hand: a hard-coded region is the difference between provisioning where
you meant to and provisioning somewhere else.

## Example Usage

```hcl
data "sws_regions" "all" {}

output "available" { value = data.sws_regions.all.ids }      # ["ng-lagos-1", "ng-abuja-1"]
output "current"   { value = data.sws_regions.all.current }  # the provider's region

# Guard a plan against a typo or a region that is not live yet
locals {
  region = "ng-abuja-1"
}

resource "sws_network" "app" {
  name = "app-net"
  lifecycle {
    precondition {
      condition     = contains(data.sws_regions.all.ids, local.region)
      error_message = "${local.region} is not a live Savannaa region (${join(", ", data.sws_regions.all.ids)})."
    }
  }
}
```

Deploying the same stack into every live region:

```hcl
data "sws_regions" "all" {}

# one provider alias per region…
provider "sws" {
  alias  = "abuja"
  region = "ng-abuja-1"
}
```

(The provider is configured per region; `data.sws_regions.all.ids` tells you which
aliases you need, and `planned` tells you what is coming.)

## Schema

### Optional

- `include_planned` (Boolean) — kept for symmetry; `planned` is always populated.

### Read-Only

- `id` (String) — always `regions`; this data source is a singleton.
- `current` (String) — the region this provider block is configured with.
- `ids` (List of String) — slugs of the **live** regions, in platform order.
- `regions` (Attributes List) — the regions you can deploy into now.
- `planned` (Attributes List) — regions on the roadmap, **not usable yet**.

Each entry of `regions` / `planned`:

- `id` (String) — the slug, e.g. `ng-abuja-1` — what goes in `provider "sws" { region = … }` and in the `X-Region` header.
- `label` (String) — human name, e.g. Abuja.
- `country` (String)
- `status` (String) — `live` or `planned`.
- `eta` (String) — `live`, or when a planned region is expected.
