# UniFi Terraform Provider

This directory contains the Terraform provider maintained in this repository.

The provider is the primary public product of the repo. It is maintained alongside the SDK under [`../sdk`](../sdk) because controller compatibility work often crosses the boundary between Terraform-facing behavior and the underlying UniFi client.

## Installation

Use the provider from the Terraform Registry:

```hcl
terraform {
  required_providers {
    unifi = {
      source  = "astrawinski/unifi"
      version = "~> 1.1"
    }
  }
}
```

## Authentication

The provider supports:

- username and password authentication
- API key authentication for controller versions that support it

Environment variables remain the easiest way to supply credentials:

```bash
export UNIFI_API="https://unifi.example.com:8443"
export UNIFI_USERNAME="admin"
export UNIFI_PASSWORD="password"
export UNIFI_API_KEY="my-api-key"
export UNIFI_INSECURE=true
```

## Development

From the repository root:

- `./scripts/build-provider.sh`
- `./scripts/test-provider.sh`

The provider uses the local SDK module through the mono-repo layout. See the root [`README.md`](../README.md) and [`CONTRIBUTING.md`](../CONTRIBUTING.md) for project-level workflow.

## Provenance

This provider code derives from `filipowm/terraform-provider-unifi`, which itself continues earlier lineage from `paultyng/terraform-provider-unifi`.

This repository preserves that history while maintaining its own compatibility and release direction.
