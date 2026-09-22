---
page_title: "sws_cspm_suppression Resource - terraform-provider-sws"
description: |-
  Suppress a specific CSPM finding (accepted risk).
---

# sws_cspm_suppression

Suppress a specific CSPM finding (AWS Security Hub `Workflow.Status = SUPPRESSED`) with a
required reason. A suppressed finding is excluded from the score and persists across
evaluation cycles. Destroying the resource restores the finding.

## Example

```hcl
resource "sws_cspm_suppression" "legacy_sg" {
  control_id   = "SAV-SG.1"
  resource_arn = "arn:savanna:ec2:ng-lagos-1::security-group/3997c7ab-..."
  reason       = "Legacy system with documented compensating controls; approved by CISO; ticket SEC-1234"
}
```

## Argument Reference

### Required

- `control_id` (string) — Savannaa control id, e.g. `SAV-SG.1`. Changing this forces a new resource.
- `resource_arn` (string) — The finding's resource ARN. Changing this forces a new resource.
- `reason` (string) — Why the finding is accepted.

## Attribute Reference

- `id` (string) — `<control_id>|<resource_arn>`.

## Import

The import id is `<control_id>|<resource_arn>` — the pair that identifies a suppression. The reason is read back, so the plan after the import is empty.

```shell
terraform import sws_cspm_suppression.<local_name> "SAV-EBS.1|arn:savannaa:compute:ng-abuja-1:proj-…:instance/2f1b3a4c"
```
