---
page_title: "sws_instance Resource - terraform-provider-sws"
description: |-
  A compute instance (VM). Supports Linux and Windows images via OS-aware computed attributes.
---

# sws_instance

A Savannaa compute instance (VM). Equivalent to AWS EC2 or OpenStack Nova
server. Works against any image in either region (Lagos / Abuja),
Linux or Windows.

## Example — Linux

```hcl
resource "sws_instance" "web" {
  name       = "web-01"
  plan       = data.sws_plan.small.name
  image      = data.sws_image.ubuntu.id
  network_id = sws_network.app.id
  keypair    = sws_keypair.admin.name
  public_ip  = true
}
```

## Example — OS-agnostic (Linux **or** Windows)

When you don't know up front whether the image is Linux or Windows,
use the computed `os_family` and `default_login_user` attributes to
write a single config that works for both. The backend opens RDP
(3389) automatically for Windows images and SSH (22) for everything
else.

```hcl
resource "sws_instance" "vm" {
  name      = "any-os"
  plan      = "m1.small"
  image     = data.sws_image.selected.id   # could be Ubuntu or Windows
  public_ip = true
}

# Wires SSH for Linux/BSD, WinRM for Windows.
resource "null_resource" "configure" {
  connection {
    type     = sws_instance.vm.os_family == "windows" ? "winrm" : "ssh"
    user     = sws_instance.vm.default_login_user
    host     = sws_instance.vm.ip_address
    password = var.admin_password
  }

  provisioner "remote-exec" {
    inline = [
      sws_instance.vm.os_family == "windows"
        ? "powershell.exe -Command \"Write-Output 'hello from windows'\""
        : "echo hello from linux as $(whoami)"
    ]
  }
}
```

The provider releases include binaries for `linux_amd64`, `linux_arm64`,
`linux_arm`, `linux_386`, `darwin_amd64`, `darwin_arm64`, `windows_amd64`,
`windows_arm64`, `windows_386`, and `freebsd_*` — install on whichever OS
you run Terraform from.

## Argument Reference

### Required

- `name` (string) — Display name.
- `plan` (string) — Flavor name (e.g. `m1.small`) or UUID. The provider resolves names to UUIDs automatically.
- `image` (string) — Image UUID. Use `data.sws_image.<name>.id`.

### Optional

- `network_id` (string) — Network UUID. Defaults to the project's default network.
- `keypair` (string) — Keypair name to inject for SSH access. (Windows images use password-only auth — keypair is ignored.)
- `public_ip` (bool) — Allocate + associate a public IP after ACTIVE. Default `true`.
- `region` (string) — *(added in v0.4.8)* Region to place the instance: `ng-abuja-1` or `ng-lagos-1`. Set this to confirm placement in `terraform plan` output without chasing the value through the network's region attribute. **Precedence** (highest wins): `region` on this resource → `region` on the chosen `sws_network` → `SWS_REGION` env var → `region` on the provider block → default `ng-abuja-1`.

## Attribute Reference

In addition to the arguments above, the following attributes are exported:

- `id` (string) — Instance UUID.
- `ip_address` (string) — Public IP if allocated, else fixed IP.
- `status` (string) — `BUILD` / `ACTIVE` / `ERROR` / etc.
- `os_family` (string) — *(added in v0.4.6)* `linux`, `windows`, or `bsd`. Derived from the image's name and `os_distro` property. Use this to branch your `provisioner` / `connection` block by OS.
- `availability_zone` (string) — *(added in v0.4.8)* AZ the scheduler picked (e.g. `nova`, `compute01`). Surfaced after the instance reaches ACTIVE.
- `default_login_user` (string) — *(added in v0.4.6)* Cloud-init's default login user for the chosen image. Examples: `ubuntu`, `ec2-user`, `cloud-user`, `rocky`, `sws-user` (Savannaa Linux), `Administrator` (Windows). Wire this directly into `connection { user = ... }` so the same HCL works against every supported image.

## Import

```
terraform import sws_instance.<local_name> <id>
```
