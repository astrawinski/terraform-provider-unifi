# UniFi Go SDK

This directory contains the Go SDK maintained alongside the Terraform provider in this repository.

The SDK remains a distinct boundary rather than an internal code dump. It exists to keep UniFi API client behavior reviewable and reusable while still allowing coordinated provider and SDK fixes when the controller boundary requires both to move together.

## Scope

The SDK provides:

- a UniFi API client
- generated and hand-maintained API models
- client configuration, authentication, and validation behavior

It is used primarily by the Terraform provider under [`../provider`](../provider), but it remains a real Go client surface in its own right.

## Development

From the repository root:

- `./scripts/test-sdk.sh`

For package-level details, start with [`docs/readme.md`](docs/readme.md) and [`docs/migrating_from_upstream.md`](docs/migrating_from_upstream.md).

## Module Path

The canonical module path is:

```text
github.com/astrawinski/unifi-terraform-provider/sdk
```

## Provenance

This SDK code derives from `filipowm/go-unifi`, which itself continues earlier lineage from `paultyng/go-unifi`.

This repository preserves that history while maintaining its own compatibility and release direction.
