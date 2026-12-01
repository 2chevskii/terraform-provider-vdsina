# Terraform Provider for VDSina

[![Release](https://img.shields.io/github/v/release/2chevskii/terraform-provider-vdsina)](https://github.com/2chevskii/terraform-provider-vdsina/releases)
[![Tests](https://github.com/2chevskii/terraform-provider-vdsina/actions/workflows/test.yml/badge.svg)](https://github.com/2chevskii/terraform-provider-vdsina/actions/workflows/test.yml)
[![License: MPL 2.0](https://img.shields.io/badge/License-MPL%202.0-brightgreen.svg)](https://opensource.org/licenses/MPL-2.0)

Terraform provider for managing resources in [VDSina](https://vdsina.com) cloud platform.

This fork is based on [nsalab-tmn/terraform-provider-vdsina](https://github.com/nsalab-tmn/terraform-provider-vdsina).
The [API operation reference](docs/api-operations.md) lists inputs and execution semantics for every active public API operation.
The default API endpoint is `https://userapi.vdsina.com/v1`. When migrating a deployment that used the upstream Russian endpoint, set `VDSINA_BASE_URL=https://userapi.vdsina.ru/v1` or configure `base_url` before using this fork.

## Features

- **VPS Servers** - Create, update, delete servers with custom configurations
- **SSH Keys** - Manage SSH keys for server access
- **ISO Images** - Upload and attach custom ISO images
- **Backups** - Create and restore server backups
- **DNS Zones** - Manage DNS zones and records
- **Server Actions** - Reboot, reinstall, password reset, plan changes

## Installation

### Install a master build from GHCR with OpenTofu

CI builds and tests pushed commits, including documentation changes. Each passing
commit introduced into `master` publishes a provider package to
`ghcr.io/2chevskii/terraform-provider-vdsina` with version `1.0.0-<short-sha>`
(for example, `1.0.0-cfc23a3`). After OpenTofu successfully installs and loads
the current master build, the OCI tag `edge` points to the same package digest.
The package includes Linux amd64, arm64 and armv7, macOS amd64 and arm64, and Windows amd64.

Configure the mirror in your OpenTofu CLI configuration:

```hcl
provider_installation {
  oci_mirror {
    include             = ["registry.opentofu.org/2chevskii/vdsina"]
    repository_template = "ghcr.io/2chevskii/terraform-provider-vdsina"
  }
  direct {
    exclude = ["registry.opentofu.org/2chevskii/vdsina"]
  }
}
```

Set `source = "2chevskii/vdsina"` and pin the SHA-based version in
`required_providers`, then run `tofu init`.

### Build from source

Build with `go build -o bin/terraform-provider-vdsina .`. For local development,
configure a Terraform or OpenTofu CLI development override for `2chevskii/vdsina`
pointing to the absolute path of `bin/`. Declare the same source address in
`required_providers`. With a development override, plan/apply uses the local binary.
This fork does not require the upstream 0.3.0 release binary.

## Configuration

### Authentication

The provider requires an API token. Obtain a permanent token from the user view in My Account in your VDSina control panel. [Public API documentation](https://www.vdsina.com/tech/api)

```hcl
provider "vdsina" {
  api_token = var.vdsina_api_token  # or use VDSINA_API_TOKEN env var
}
```

### Environment Variables

```bash
export VDSINA_API_TOKEN="your-api-token"
```

## Quick Start

```hcl
# Get available datacenters
data "vdsina_datacenters" "all" {}

# Get server plans for Standard group (id=1)
data "vdsina_server_plans" "standard" {
  group_id = 1
}

# Get OS templates
data "vdsina_templates" "all" {}

# Create SSH key
resource "vdsina_ssh_key" "main" {
  name = "my-key"
  data = file("~/.ssh/id_rsa.pub")
}

# Create a server
resource "vdsina_server" "web" {
  datacenter  = 4   # Amsterdam
  server_plan = 1   # 2 RAM / 1 CPU / 40 NVMe
  template    = 23  # Ubuntu 24.04
  ssh_key     = vdsina_ssh_key.main.id
  name        = "web-server"
}

output "server_ip" {
  value = vdsina_server.web.ip
}
```

## Resources

| Resource | Description |
|----------|-------------|
| `vdsina_server` | VPS server management |
| [`vdsina_server_local_ip`](docs/resources/server_local_ip.md) | Manage a server’s local IP |
| [`vdsina_ip_ptr`](docs/resources/ip_ptr.md) | Manage a reverse DNS record |
| [`vdsina_backup_schedule`](docs/resources/backup_schedule.md) | Manage one backup schedule per service and interval |
| `vdsina_ssh_key` | SSH key management |
| `vdsina_iso` | ISO image management |
| `vdsina_backup` | Server backup management |
| `vdsina_dns` | DNS zone management |
| `vdsina_dns_record` | DNS record management |
| `vdsina_server_reboot` | Server reboot action |
| `vdsina_server_reinstall` | OS reinstall action |
| `vdsina_server_password` | Password management |
| `vdsina_server_plan_change` | Plan upgrade action |
| `vdsina_server_start_prolong` | Server prolong action |
| `vdsina_server_iso` | ISO attach/detach action |
| `vdsina_backup_restore` | Backup restore action |

## Data Sources

| Data Source | Description |
|-------------|-------------|
| `vdsina_datacenters` | List of datacenters |
| `vdsina_server_groups` | Server plan groups |
| `vdsina_server_plans` | Server plans by group |
| `vdsina_templates` | OS templates |
| `vdsina_servers` | List of servers |
| `vdsina_ssh_keys` | List of SSH keys |
| `vdsina_account` | Account information |
| `vdsina_account_balance` | Account balance |
| `vdsina_account_limits` | Account limits |
| `vdsina_iso_list` | List of ISO images |
| `vdsina_backups` | List of backups |
| `vdsina_dns_zones` | List of DNS zones |
| `vdsina_ips` | List of IP addresses |

## Development

### Requirements

- [Go](https://golang.org/doc/install) 1.21+
- [Terraform](https://www.terraform.io/downloads.html) 1.0+

### Building

```bash
make build
```

### Testing

```bash
make test
```

### Local Installation

```bash
make install
```

## License

This project is licensed under the Mozilla Public License 2.0 - see the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
