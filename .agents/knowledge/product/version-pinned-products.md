---
name: version-pinned-products
description: Use a version-pinned product folder with legacy_name instead of rewriting API versions in custom_code hooks.
topics: [product]
task_types: [new-resource, promote-to-ga, pr-review]
source: docs/content/reference/product.md + PR #18705 + PR #15198
status: draft
last_verified: 2026-12-03
---

# Version-Pinned Product Folders vs. URL Version Rewriting

**Rule:** When a resource is only served on `/v1/` or `/v2/` while the existing `product.yaml` points `beta` at `/v1beta1/` or `/v2beta1/` (or vice versa), create a version-pinned product folder with `legacy_name` and the parent's `display_name` (omit `beta` in `versions` when it matches `ga`). Do **not** rewrite API versions with `strings.Replace` in `pre_*` or `test_check_destroy` hooks, and do **not** mutate the parent product's `beta` `base_url` if sibling resources rely on it.

**Why:**
- URL version rewriting in `pre_*` hooks has no repo precedent and duplicates version-routing logic across CRUD and `CheckDestroy` templates.
- `product.yaml` stays the single source of truth for API versions while `legacy_name` and `display_name` preserve the public Terraform resource name and docs sidebar grouping.

**Precedent:** `networkconnectivityv1` (`legacy_name: network_connectivity`), `networkmanagementv1` (`legacy_name: network_management`, PR #18705), `networkservices2` (`legacy_name: network_services`). See `docs/content/reference/product.md` for the setup checklist.

**Trade-offs to note in the PR description:** adds a new Go package (`services/<folder>/`), TeamCity service entry, separate `<underscore name>_custom_endpoint`, and (if not using `autogen_async: true`) a custom operation waiter.

**Do NOT use for:**
- Header-based API micro-versions (`X-Goog-Api-Version`) — use resource-level `api_version:`.
- Standard GA/beta products where the beta endpoint is a strict superset of GA — keep in the existing product folder.
- Same-version regional hostname prefixing (for example, `<location>-dialogflow`) — reuse the product's shared `pre_*` endpoint template.
