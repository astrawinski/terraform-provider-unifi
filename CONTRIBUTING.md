# Contributing

Thanks for helping improve the UniFi Terraform Provider.

## Repository Model

This repository maintains two related boundaries:

- `provider/` for Terraform-facing behavior
- `sdk/` for the UniFi API client used by the provider

Some fixes touch only one boundary. Others must intentionally cross both. Keep that split clear in code, tests, and review notes.

## Working Style

- Prefer small, reviewable changes.
- Keep provider-only work in `provider/` unless the SDK boundary genuinely needs to move.
- Keep SDK-only work in `sdk/` unless Terraform-facing behavior genuinely needs to change.
- When touching inherited code, inspect relevant history before removing behavior that may reflect compatibility work from earlier maintainers.

## Validation

Use the smallest useful validation surface for the change:

- `./scripts/build-provider.sh`
- `./scripts/test-provider.sh`
- `./scripts/test-sdk.sh`

If a change affects provider acceptance coverage, call out any environment-specific validation limits explicitly.

## Releases

Consumers should use tagged releases rather than arbitrary `main` commits.

- merges to `main` do not automatically create releases
- releases are cut intentionally by the maintainer
- the repository uses one shared version stream for provider and SDK changes

See [`docs/releasing.md`](docs/releasing.md) for the release policy, versioning rules, and release gates.
The release workflow itself is rooted in `.github/workflows/release.yml` and `.goreleaser.yml`.

## Provenance And Licensing

This repository preserves upstream provenance from the `filipowm/*` and earlier `paultyng/*` UniFi Terraform projects.

Keep existing license notices intact and preserve attribution when moving or rewriting inherited code.
