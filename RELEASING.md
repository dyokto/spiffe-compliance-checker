# Releasing

Releases are cut by pushing a `v*` tag; `.github/workflows/release.yml` runs GoReleaser, generates the SBOMs and signs `checksums.txt` with cosign.

## Module path move (next two releases)

The repository moved from `kanywst/spiffe-compliance-checker` to `dyokto/spiffe-compliance-checker`, and the module path changed from `github.com/kanywst/spiffe-compliance-checker` to `github.com/dyokto/spiffe-compliance-checker`. The old path keeps resolving through the Go proxy, so users only learn about the move from a deprecation notice in the old module. To get that notice out, the next two releases go in this order.

1. **Patch release on the old path (v0.8.1).** Branch from `v0.8.0` and bring over this repository's workflow SHA pins and the GoReleaser `release.github.owner: dyokto` change (Actions in the dyokto org reject unpinned actions, so the v0.8.0 workflow would not start). Keep `module github.com/kanywst/spiffe-compliance-checker` in `go.mod`, and add the deprecation comment directly above the module line:

   ```go
   // Deprecated: moved to github.com/dyokto/spiffe-compliance-checker
   module github.com/kanywst/spiffe-compliance-checker
   ```

   Tag that commit `v0.8.1` and push the tag to `dyokto/spiffe-compliance-checker`. The Go proxy serves it under the old path, and `go get` and `go list -m -u` report the notice. The release is signed by the `dyokto/spiffe-compliance-checker` workflow.

2. **First release on the new path (v0.9.0 or the next tag from `main`).** Tag `main`, which already has `module github.com/dyokto/spiffe-compliance-checker`. Put the new install line at the top of the release notes:

   ```bash
   go install github.com/dyokto/spiffe-compliance-checker/cmd/scc@latest
   ```

The Homebrew formula (`kanywst/tap/spiffe-compliance-checker`) does not move; GoReleaser keeps publishing to the kanywst tap.

## Signing identities

Releases up to v0.8.0 are signed as `https://github.com/kanywst/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>`. Every later release is signed as `https://github.com/dyokto/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>`. The README's "Verifying a release" section shows both.
