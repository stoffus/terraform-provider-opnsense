# Registry publication

Prepared provider: **stoffus/opnsense**

Repository: https://github.com/stoffus/terraform-provider-opnsense

Release branch: `feature/ha-youtube-control`

First release: `v0.26.1-ha.1` (explicitly pinned prerelease)

## Signing

The dedicated RSA-4096 release key is in `release-signing-key.asc` (public only).

Fingerprint: `108549FB63748D34B67B07D2075CE5CC895A40D7`

Expiry: November 7, 2028. Rotate the signing key before expiry.

The repository has the encrypted GitHub Actions secrets `GPG_PRIVATE_KEY` and
`PASSPHRASE`. These contain a dedicated release key, not the owner's personal
GPG key. The protected local recovery copy is under
`~/.local/share/terraform-provider-opnsense-signing/` (directory mode 0700;
passphrase file mode 0600). Never commit that directory or print its contents.

## Prepared release artifacts

The draft contains binaries for Linux amd64/arm64, macOS amd64/arm64, and
Windows amd64, plus:

- `terraform-provider-opnsense_0.26.1-ha.1_manifest.json` (protocol 6)
- `terraform-provider-opnsense_0.26.1-ha.1_SHA256SUMS`
- `terraform-provider-opnsense_0.26.1-ha.1_SHA256SUMS.sig` (binary detached signature)

Checksums include every zip and the manifest. The preparation script verifies
checksums and the signature before uploading. Drafts do not register or publish
the provider in the Terraform Registry.

## One-time Registry steps

1. Sign in to https://registry.terraform.io using the account that administers
   the `stoffus` GitHub namespace (or its linked HCP Terraform organization).
2. Open **Settings → Signing Keys**, select namespace `stoffus`, and add the
   entire contents of `release-signing-key.asc`.
3. Review and publish the prepared GitHub release.
4. Open **Publish → Provider**, select `stoffus/terraform-provider-opnsense`,
   and complete Registry registration. This may require accepting Registry terms.
5. Verify `stoffus/opnsense` version `0.26.1-ha.1` appears, and check that the
   release webhook was installed. Use the Registry's resync function if needed.
6. Verify a clean `terraform init` on the consuming workspace using the
   configuration below, then lock Linux amd64 and macOS arm64 hashes.

```hcl
terraform {
  required_providers {
    opnsense = {
      source  = "stoffus/opnsense"
      version = "0.26.1-ha.1"
    }
  }
}
```

No network mirror or development override is needed. Existing modules using
`browningluke/opnsense` remain separate: do not replace their provider source
without a deliberate migration. The new Home Assistant workspace can use the
fork without migrating existing firewall resources.

## Future releases

Push an immutable semantic-version tag from the tested fork branch. The
repository's release workflow uses GoReleaser and creates a **draft** with signed
checksums. Review it, then publish it. Do not replace assets in a published
release; issue a new version instead. The Registry webhook ingests future
published releases automatically once registration is complete.

For local preparation from a clean, committed checkout:

```sh
export GNUPGHOME="$HOME/.local/share/terraform-provider-opnsense-signing/gnupg"
export GPG_FINGERPRINT=108549FB63748D34B67B07D2075CE5CC895A40D7
export GPG_PASSPHRASE_FILE="$HOME/.local/share/terraform-provider-opnsense-signing/passphrase"
scripts/prepare-registry-release.sh 0.26.1-ha.1
```

Reference: https://developer.hashicorp.com/terraform/registry/providers/publishing
