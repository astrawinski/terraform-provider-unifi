# Releasing

This repository uses deliberate, maintainer-driven releases.

## Release Model

Commits are for development.

`main` is the trusted integration branch.

Tags and GitHub releases are the public consumption signal.

That means:

- consumers should use tagged releases rather than arbitrary `main` commits
- merging to `main` does not automatically create a release
- releases are cut manually when a checkpoint is ready for outside consumption

## Versioning

This repository uses one shared semantic-version stream for both the provider and the SDK.

For now, release tags apply to the repository as a whole rather than to `provider/` and `sdk/` independently.

Version meanings:

- major releases are for intentional breaking changes
- minor releases are for additive capability and meaningful compatibility expansion
- patch releases are for non-breaking fixes and compatibility corrections

## Release Gates

Required before a normal release:

- `./scripts/build-provider.sh`
- `./scripts/test-provider.sh`
- `./scripts/test-sdk.sh`
- release notes that explain what changed and why it matters

The release plumbing lives at the repository root:

- `.goreleaser.yml`
- `.github/workflows/release.yml`
- `terraform-registry-manifest.json`

The GitHub Actions release workflow also requires these repository secrets:

- `GPG_PRIVATE_KEY`
- `PASSPHRASE`

Terraform Registry publication also has one-time maintainer setup outside GitHub:

- add the matching public GPG key to the Terraform Registry account
- publish `astrawinski/terraform-provider-unifi` as the `astrawinski/unifi` provider
- keep the repository public before attempting registry publication

If a change touches riskier controller behavior, additional manual or environment-specific validation may still be appropriate before release.

## Release Discipline

Not every merge to `main` is releasable.

A release should represent a checkpoint that the maintainer is comfortable recommending to an outside user.

That usually means:

- the diff is coherent
- the validation surface is green
- the compatibility impact is understood
- the release notes are honest about migration or upgrade implications

Releases are triggered by pushing a semantic-version tag such as `v1.1.0`.

## Version History Boundary

`v1.0.0` is the imported WSUB-derived baseline snapshot that seeded this repository.

It is a historical anchor release, not the first standalone-maintenance release in the repo's current public shape.

`v1.1.0` is the first recommended standalone public release.

Later releases represent active maintenance in this standalone repository.
