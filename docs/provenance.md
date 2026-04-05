# Provenance

This repository is a standalone maintenance continuation of UniFi Terraform provider work derived from two upstream projects:

- `filipowm/terraform-provider-unifi`
- `filipowm/go-unifi`

Those projects themselves continue earlier lineage from:

- `paultyng/terraform-provider-unifi`
- `paultyng/go-unifi`

## What This Means

This repository maintains the provider and SDK together in one public codebase so compatibility fixes can land with a clear shared history and a clear ownership model.

It is not presented as the official upstream continuation of either imported project.

## Why This Repository Exists

Real-world UniFi compatibility work increasingly required coordinated changes across both the Terraform provider and the underlying Go client. Maintaining those surfaces together makes it easier to:

- keep the provider and SDK aligned
- review boundary-crossing fixes clearly
- validate behavior against real controllers
- publish that maintenance work as a reusable public artifact

## Attribution And Licensing

This repository preserves upstream attribution and license obligations. The imported provider and SDK code remain subject to the Mozilla Public License 2.0 and any retained notices in the source tree.
