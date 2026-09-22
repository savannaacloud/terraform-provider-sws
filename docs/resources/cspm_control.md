---
page_title: "sws_cspm_control Resource - terraform-provider-sws"
description: |-
  Disable an entire CSPM control.
---

# sws_cspm_control

Disable an entire CSPM control (for example, when it is irrelevant to your environment)
with a required reason. A disabled control stops generating per-resource findings and is
excluded from the score. Destroying the resource re-enables it.

## Example

```hcl
resource "sws_cspm_control" "no_ebs" {
  control_id = "SAV-EBS.1"
  reason     = "No encrypted-volume requirement in this environment; approved 2026-07-15 by CISO"
}
```

## Argument Reference

### Required

- `control_id` (string) — Savannaa control id, e.g. `SAV-EBS.1`. Changing this forces a new resource.
- `reason` (string) — Why the control is disabled.

## Attribute Reference

- `id` (string) — the control id.

## Import

The import id is the **control id**. Terraform reads the reason back from the API, so a plan straight after the import is empty.

```shell
terraform import sws_cspm_control.<local_name> "SAV-EBS.1"
```
