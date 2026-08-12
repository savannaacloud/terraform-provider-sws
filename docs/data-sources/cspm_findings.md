---
page_title: "sws_cspm_findings Data Source - terraform-provider-sws"
description: |-
  Live CSPM (Security Hub) posture findings.
---

# sws_cspm_findings

Live cloud-security-posture findings, evaluated in real time. Each finding carries the
Savannaa-namespaced control id (`SAV-*`) plus the canonical standard control it maps to
(CIS AWS Foundations / AWS FSBP / NIST 800-53) and that standard's ARN.

## Example

```hcl
data "sws_cspm_findings" "failing" {
  status_filter = "FAILED"
}

output "open_findings" {
  value = [for f in data.sws_cspm_findings.failing.findings : "${f.control_id} ${f.resource_arn}"]
}
```

## Argument Reference

### Optional

- `status_filter` (string) — Only return findings with this status: `PASSED`, `FAILED`, `WARNING`, `NOT_AVAILABLE`, `SUPPRESSED`, or `DISABLED`.

## Attribute Reference

- `findings` (list of object) — each with: `control_id`, `namespace`, `name`, `status`, `severity`, `severity_normalized`, `resource`, `resource_arn`, `region`, `benchmark`, `benchmark_control`, `benchmark_arn`, `reason`.
