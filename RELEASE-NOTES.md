Adds three resources for Home Assistant control of per-device DNS policies:

- `opnsense_auth_user`: dedicated local API service accounts with explicit privileges.
- `opnsense_auth_api_key`: creation, drift detection, import and deletion; creation-only secrets remain sensitive in Terraform state.
- `opnsense_unbound_blocklist`: individual source-scoped policies on OPNsense 25.7.8+.

The API client's request/response-body logging is disabled to prevent credential disclosure. Unmanaged user credentials and group memberships are preserved on account updates. Blocklist changes apply through the DNSBL service; HA-owned toggles can use `ignore_changes = [enabled]`.

Validation: live create/read/update/import/delete tests for the service account and key, live policy lifecycle tests scoped to a documentation-only address, non-acceptance Go tests, and generated resource documentation.

This is a Stoffus-maintained fork, separate from `browningluke/opnsense`. Consumers must use `source = "stoffus/opnsense"` and explicitly pin the prerelease version. The release is prepared as a draft; Registry registration and publication are separate steps.
