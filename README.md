# UniFi Terraform Provider

A maintained Terraform provider for UniFi, focused on real-world controller compatibility and coordinated provider and SDK maintenance.

## Scope

This repository maintains two closely related surfaces:

- `provider/` holds the Terraform provider, provider-facing docs, examples, and tests.
- `sdk/` holds the Go SDK used by the provider and available for standalone client integrations.

The current practical focus is UniFi Network controller compatibility and provider behavior, but the repository name stays broader intentionally so the project can evolve without another rename.

## Repository Layout

- `provider/`
  Terraform provider code, registry-facing docs, examples, and tests.
- `sdk/`
  Go SDK code, generated models, client behavior, and SDK-specific tests.
- `docs/`
  Project-level provenance and maintenance notes.
- `scripts/`
  Small build and test entrypoints for the repo as a whole.

The provider and SDK are maintained together because compatibility work often crosses the boundary between Terraform-facing behavior and the underlying UniFi client. They still remain separate code boundaries with distinct responsibilities.

## Provenance

This repository is a standalone maintenance continuation of work derived from:

- `filipowm/terraform-provider-unifi`
- `filipowm/go-unifi`

Those projects themselves continue earlier lineage from the `paultyng/*` UniFi Terraform ecosystem.

This repository is not presented as the official upstream continuation of those projects. It preserves their provenance and licensing while maintaining its own coordinated provider and SDK boundary, compatibility policy, and release direction.

## Maintenance Intent

This project exists to keep a useful UniFi Terraform provider working against real controllers.

Current maintenance priorities are:

- controller compatibility proven against live systems
- narrowly scoped, reviewable fixes
- coordinated provider and SDK changes when the boundary requires it
- practical behavior over stale assumptions
- clear provenance and license hygiene

## Development

Repository-level helpers live under `scripts/`.

Primary entrypoints:

- `./scripts/build-provider.sh`
- `./scripts/test-provider.sh`
- `./scripts/test-sdk.sh`

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for contributor workflow, [`docs/provenance.md`](docs/provenance.md) for lineage details, and [`docs/releasing.md`](docs/releasing.md) for the release policy.

## License

This repository is distributed under the Mozilla Public License 2.0. It preserves the licensing obligations and attribution of the upstream code it derives from.
