---
title: "MMv1 product reference"
weight: 5
---

# MMv1 product reference

Each product folder under `mmv1/products/<product>/` has a `product.yaml` file defining product metadata, OAuth `scopes` (typically `https://www.googleapis.com/auth/cloud-platform`), and API version endpoints. For advanced or rarely used fields (`async`, `cai_base_url`, `cai_asset_service`, `operation_retry`), see [product.go ↗](https://github.com/GoogleCloudPlatform/magic-modules/blob/main/mmv1/api/product.go) and [version.go ↗](https://github.com/GoogleCloudPlatform/magic-modules/blob/main/mmv1/api/product/version.go).

## Properties

- **`name`** *(required)*: PascalCase product name. Drives the Go service package (`services/<lowercase name>/`), operation waiter prefix (`<Name>OperationWaitTime`), provider custom endpoint (`<underscore name>_custom_endpoint` / `GOOGLE_<UPPER_UNDERSCORE_NAME>_CUSTOM_ENDPOINT`), and default Terraform resource prefix (`google_<underscore name>_<resource>`).
- **`display_name`**: Human-readable product name used as the `subcategory` in Terraform Registry docs. When splitting a product into multiple folders, match the parent product's `display_name` so resources stay grouped in the sidebar.
- **`legacy_name`**: Overrides the Terraform resource prefix (`google_<underscore legacy_name>_<resource>`) without changing `name`. Use only for existing legacy prefixes or version-pinned/split product folders.
- **`versions`** *(required)*: Stage-ordered (`ga`, `beta`, `nightly`, ...) list of entries with `name`, `base_url`, and optional `rep_url`:
  - Keep the API version segment (such as `/v1/` or `/v2/`) in `product.yaml`'s `base_url`, not hardcoded in resource YAML `base_url` or `self_link`.
  - MMv1 falls back to the closest lower stage (`beta` -> `ga`), so **omit `beta` when it uses the same `base_url` as `ga`**.
  - Do not add `ga` before GA resources exist, point `beta` at an `alpha` endpoint, or add `nightly` without nightly-only behavior.
  - Do not change an existing product's `beta` `base_url` if sibling resources depend on it—split into a version-pinned product folder instead.
  - When adding `rep_url`, include an acceptance test exercising `prefer_regional_endpoints = true`.

## Version-pinned product folders

Every resource in a product folder inherits the same `versions` endpoints. When a resource is only served on `/v1/` or `/v2/` while the parent product's `beta` entry points to `/v1beta1/` or `/v2beta1/` (or when a resource requires a distinct regional/global endpoint shape), create a separate product folder using `legacy_name` and the parent's `display_name`.

Example ([`mmv1/products/networkconnectivityv1/product.yaml` ↗](https://github.com/GoogleCloudPlatform/magic-modules/blob/main/mmv1/products/networkconnectivityv1/product.yaml)):

```yaml
---
name: NetworkConnectivityv1
legacy_name: network_connectivity
display_name: Network Connectivity
scopes:
  - https://www.googleapis.com/auth/cloud-platform
versions:
  - name: ga
    base_url: https://networkconnectivity.googleapis.com/v1/
```

Other examples: `networkmanagementv1`, `networkservices2`, `secretmanagerregional`, `modelarmorglobal`, `vertexaiaad`.

Checklist for a new or split product folder:
1. Create `mmv1/products/<folder>/product.yaml` with `legacy_name` and matching `display_name`.
2. Place resource YAMLs in `mmv1/products/<folder>/` and sample templates in `mmv1/templates/terraform/samples/services/<folder>/`.
3. Register the service in `mmv1/third_party/terraform/.teamcity/components/inputs/services_beta.kt`, and in `services_ga.kt` **only** if the folder has GA resources. *(If adding a brand-new Terraform resource prefix without `legacy_name`, also register it in `tools/issue-labeler/labeler/enrolled_teams.yml`.)*
4. Prefer `autogen_async: true` over handwriting `*_operation.go` unless custom polling or error handling is required.
