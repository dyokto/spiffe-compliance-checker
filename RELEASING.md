# Releasing

Releases are cut by pushing a `v*` tag; `.github/workflows/release.yml` runs GoReleaser, generates the SBOMs and signs `checksums.txt` with cosign.

## Module path move

The repository moved from `kanywst/spiffe-compliance-checker` to `dyokto/spiffe-compliance-checker` after v0.8.0, and the module path moved with it. v0.8.1 is the last release on `github.com/kanywst/spiffe-compliance-checker` and carries the deprecation notice in its `go.mod`. Releases from v0.9.0 use `github.com/dyokto/spiffe-compliance-checker`.

The Homebrew formula (`kanywst/tap/spiffe-compliance-checker`) does not move; GoReleaser keeps publishing to the kanywst tap.

## Signing identities

Releases up to v0.8.0 are signed as `https://github.com/kanywst/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>`. Every later release is signed as `https://github.com/dyokto/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>`. The README's "Verifying a release" section shows both.
