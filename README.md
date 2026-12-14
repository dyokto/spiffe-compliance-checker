<img src="https://raw.githubusercontent.com/dyokto/.github/main/assets/projects/spiffe-compliance-checker.png" width="96" alt="spiffe-compliance-checker">

# spiffe-compliance-checker

**English** | [日本語](README.ja.md)

[![ci](https://github.com/dyokto/spiffe-compliance-checker/actions/workflows/ci.yml/badge.svg)](https://github.com/dyokto/spiffe-compliance-checker/actions/workflows/ci.yml)

A static compliance checker for [SPIFFE](https://spiffe.io) artifacts. Pass `scc` a SPIFFE ID, an X.509-SVID certificate, a JWT-SVID or WIT-SVID token, a trust bundle, a bundle map, a bundle endpoint configuration, a Workload Endpoint or Broker Endpoint socket address, or a credential folder written for filesystem delivery, and it tells you which MUST / MUST NOT clauses from the [SPIFFE spec](https://github.com/spiffe/spiffe/tree/main/standards) the artifact satisfies or violates. Every output line cites the source document and section so a failed check reads as a spec walkthrough.

SPIFFE is the CNCF spec set that defines `spiffe://...` workload identities and the SVIDs that carry them. It backs SPIRE, Istio's mTLS layer, Cilium's mutual auth, and many in-house implementations. The spec lives across twelve markdown files in [spiffe/spiffe](https://github.com/spiffe/spiffe) and ships without an official conformance suite. `scc` covers the slice of compliance that is checkable from outside: the shape of the artifacts themselves. Runtime concerns (workload attestation, key rotation, Workload API endpoint behaviour, signature verification against a specific bundle) are out of scope.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="demo/demo-dark.gif">
  <img alt="scc id on spiffe://Example.com/payments/ fails four SPIFFE-ID.md clauses (uppercase trust domain, trailing slash), each citing its section; scc x509-svid on a leaf with two URI SANs, a non-critical Key Usage and serverAuth only fails three X509-SVID.md clauses; the correctly issued SVID passes all 21 checks" src="demo/demo-light.gif" width="800">
</picture>

> [!IMPORTANT]
> spiffe-compliance-checker is before 1.0: flags and the JSON and SARIF output may change between minor releases.

## Install

The [quick start](docs/quickstart.md) goes from install to one failing and one passing SPIFFE ID and JWT-SVID. Docs site: <https://dyokto.github.io/spiffe-compliance-checker/>.

Pick whichever fits your setup. Each one installs the same `scc` binary on PATH.

```bash
# Homebrew (macOS + Linux, prebuilt binary)
brew install kanywst/tap/spiffe-compliance-checker

# go install (any platform with Go 1.26+)
go install github.com/dyokto/spiffe-compliance-checker/cmd/scc@latest

# Prebuilt archive
# https://github.com/dyokto/spiffe-compliance-checker/releases
```

The CLI depends on [`charm.land/lipgloss/v2`](https://github.com/charmbracelet/lipgloss) for colored terminal output and `golang.org/x/term` for TTY detection. No other runtime dependencies.

### Verifying a release

Every release ships an SPDX 2.3 SBOM per archive (`<archive>.tar.gz.sbom.json`) and a keyless [cosign](https://github.com/sigstore/cosign) signature over `checksums.txt`, as a Sigstore bundle (`checksums.txt.sigstore.json`). Keyless means there is no public key to fetch: the signing identity is the release workflow itself, recorded in the Sigstore transparency log.

The repository moved from `kanywst/spiffe-compliance-checker` to `dyokto/spiffe-compliance-checker` after v0.8.0, so the signing identity depends on the release:

| Releases | Repository for `-R` | Certificate identity |
| --- | --- | --- |
| after v0.8.0 | `dyokto/spiffe-compliance-checker` | `https://github.com/dyokto/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>` |
| up to v0.8.0 | `kanywst/spiffe-compliance-checker` | `https://github.com/kanywst/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>` |

```bash
TAG=v<version>
gh release download "$TAG" -R dyokto/spiffe-compliance-checker -p 'checksums.txt*'

# 1. Verify that checksums.txt was signed by this repo's release workflow
cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity "https://github.com/dyokto/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/${TAG}"

# 2. Then check the archive against the now-trusted checksum list
sha256sum --check --ignore-missing checksums.txt   # macOS: shasum -a 256 -c
```

For v0.8.0 and earlier, download with `-R kanywst/spiffe-compliance-checker` and verify with `--certificate-identity "https://github.com/kanywst/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/${TAG}"`.

## Usage

```text
scc id         [--format text|json|sarif] <spiffe-id-string>
scc x509-svid  [--format text|json|sarif] <cert.pem | cert.der>
scc jwt-svid   [--format text|json|sarif] <token>
scc wit-svid   [--format text|json|sarif] <token>
scc bundle     [--format text|json|sarif] <bundle.json>
scc bundle-map [--format text|json|sarif] <bundle-map.json>
scc workload-bundle [--format text|json|sarif] --profile jwt|wit <jwks.json>
scc federation [--format text|json|sarif] --url <url> --profile <profile> --trust-domain <name>
               [--endpoint-spiffe-id <id>] [--endpoint-bundle <bundle.json>]
scc workload-endpoint [--format text|json|sarif] [<socket-uri>]
scc broker-endpoint   [--format text|json|sarif] [<socket-uri>]
scc credential-folder [--format text|json|sarif] <dir>
```

Each subcommand prints one line per checked clause and exits non-zero if any MUST clause fails. SHOULD violations surface as `WARN` and do not change the exit code. Colors render only when stdout is a TTY and `NO_COLOR` is unset, so the same binary is safe in scripts and CI logs.

```text
$ scc id 'spiffe://Example.com/payments/web-fe'

scc id  spiffe://Example.com/payments/web-fe

  PASS       SPIFFE-ID.md §2    SPIFFE ID MUST NOT include query or fragment
  PASS       SPIFFE-ID.md §2    scheme MUST be "spiffe"
  PASS       SPIFFE-ID.md §2.1  authority MUST NOT contain userinfo
  PASS       SPIFFE-ID.md §2.1  authority MUST NOT contain port
  PASS       SPIFFE-ID.md §2.1  trust domain MUST NOT be empty
  FAIL       SPIFFE-ID.md §2.1  trust domain MUST be lowercase
         → trust_domain="Example.com"
  FAIL       SPIFFE-ID.md §2.1  trust domain MUST contain only [a-z0-9.-_], no percent-encoding
         → trust_domain="Example.com"
  PASS       SPIFFE-ID.md §2.3  trust domain MUST be at most 255 bytes
  PASS       SPIFFE-ID.md §2.2  path MUST NOT include percent-encoded characters
  PASS       SPIFFE-ID.md §2.2  path MUST NOT include a trailing "/"
  PASS       SPIFFE-ID.md §2.2  path MUST NOT include empty segments or "." / ".."
  PASS       SPIFFE-ID.md §2.2  path segments MUST contain only [a-zA-Z0-9.-_]
  PASS       SPIFFE-ID.md §2.3  SPIFFE ID SHOULD NOT exceed 2048 bytes

──────────────────────────────────────────
11 passed · 2 failed · 0 warnings

$ echo $?
1
```

### Output formats

`--format text|json|sarif` changes only the rendering; the exit code is the same for all three. [docs/output-formats.md](docs/output-formats.md) has what each format carries, the JSON fields, and a SARIF example for GitHub Code Scanning.

## Coverage

| Spec                                  | What `scc` checks                                                                                |
| ------------------------------------- | ------------------------------------------------------------------------------------------------ |
| `SPIFFE-ID.md`                        | scheme, trust domain charset / length / case, path segments, total length, query / fragment      |
| `X509-SVID.md`                        | URI SAN count, leaf vs signing Basic Constraints, Key Usage flags, EKU, leaf SPIFFE ID rules     |
| `JWT-SVID.md`                         | `alg` whitelist, JWS Compact Serialization, `sub` / `aud` / `exp` presence, SPIFFE ID in `sub`   |
| `WIT-SVID.md`                         | mandatory `kid` / `typ=wit+jwt` / `alg`, `cnf.jwk` shape and algorithm, forbidden `aud`, `nbf` / `iss` rules |
| `SPIFFE_Trust_Domain_and_Bundle.md`   | JWKS shape, `kty` / `use` per key, `spiffe_sequence` / `spiffe_refresh_hint`, `x5c` for x509, bundle-wide `kid` uniqueness |
| `SPIFFE_Trust_Domain_and_Bundle.md` §5 | bundle map: `trust_domains` presence, trust domain name validity and uniqueness, each embedded bundle, omitted `spiffe_refresh_hint` |
| `SPIFFE_Federation.md` §5             | bundle endpoint configuration: the three required parameters, profile type, endpoint URL scheme and userinfo, per-profile parameters, bootstrap bundle |
| `SPIFFE_Workload_API.md` §6.2.2, §7.1 | JWT / WIT bundles returned by `FetchJWTBundles` / `FetchWITBundles`: RFC 7517 JWK Set shape, only JWT-SVID signing keys (`use` absent, `jwt-svid` or `sig`) in a JWT bundle, a unique `kid` on every WIT key |
| `SPIFFE_Workload_Endpoint.md` §4      | `SPIFFE_ENDPOINT_SOCKET`: `unix` / `tcp` scheme, no authority and an absolute path for `unix`, IP host and port for `tcp`, no other components |
| `SPIFFE_Broker_Endpoint.md` §4        | `SPIFFE_BROKER_SOCKET`: the Workload Endpoint rules, with an IP address or DNS name for the `tcp` host and no locality warning |
| `SPIFFE_Filesystem_Delivery.md` §2   | credential folder: required file names, PEM block types / order / headers / inter-block data, PKCS#8 key matching the leaf, no trust anchor in the chain, trust bundle per trust domain, empty-file redaction |

The MUST clauses are pulled directly from the `spiffe/spiffe` main branch at commit [`03e916d`](https://github.com/spiffe/spiffe/commit/03e916d) (2026-10-29).

[docs/coverage.md](docs/coverage.md) has the per-spec detail: what each check covers, the edge cases it handles, and what stays out of scope.

### WIT-SVID

The third SVID type, a SPIFFE profile of the WIMSE Workload Identity Token. `scc wit-svid` checks the token's shape; proof of possession and signature verification are out of scope. `WIT-SVID.md` is Incubating. [Details](docs/coverage.md#wit-svid).

### Bundle maps

`scc bundle-map` runs the `scc bundle` sweep over every embedded bundle and adds the map's own clauses, including trust domain name uniqueness checked on the raw bytes. [Details](docs/coverage.md#bundle-maps).

### Federation

`scc federation` checks a bundle endpoint configuration given as flags (§5.1 defines the parameters but no file format). Fetching and TLS are out of scope. [Details](docs/coverage.md#federation).

### Workload Endpoint

`scc workload-endpoint` checks the `SPIFFE_ENDPOINT_SOCKET` URI shape from §4, reading the environment variable when no argument is given. [Details](docs/coverage.md#workload-endpoint).

### Broker Endpoint

`scc broker-endpoint` checks `SPIFFE_BROKER_SOCKET` with the Workload Endpoint rules, allowing a DNS name for a `tcp` host. `SPIFFE_Broker_Endpoint.md` is Incubating. [Details](docs/coverage.md#broker-endpoint).

### Filesystem Delivery

`scc credential-folder` checks the §2 shape of a credential folder: file names, PEM blocks, the key matching the leaf, chain order and trust bundles. `SPIFFE_Filesystem_Delivery.md` is Incubating. [Details](docs/coverage.md#filesystem-delivery).

## Related

- [spiffe/spiffe](https://github.com/spiffe/spiffe) — the spec set this tool validates against
- [spiffe/go-spiffe](https://github.com/spiffe/go-spiffe) — the Go library to use when you need to *consume* SVIDs in production code, not just check their shape
- [spiffe/spire](https://github.com/spiffe/spire) — the reference implementation of the Workload API

## License

Apache-2.0. See `LICENSE`.
