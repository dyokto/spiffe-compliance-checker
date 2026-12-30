<!-- site:skip -->
<img src="https://raw.githubusercontent.com/dyokto/.github/main/assets/projects/spiffe-compliance-checker.png" alt="spiffe-compliance-checker" width="150" align="right">
<!-- /site:skip -->

# spiffe-compliance-checker

**English** | [日本語](README.ja.md)

[![ci](https://github.com/dyokto/spiffe-compliance-checker/actions/workflows/ci.yml/badge.svg)](https://github.com/dyokto/spiffe-compliance-checker/actions/workflows/ci.yml)

`scc` is a CLI that checks [SPIFFE](https://spiffe.io) artifacts against the [SPIFFE specifications](https://github.com/spiffe/spiffe/tree/main/standards). It takes a SPIFFE ID, an X.509-SVID, a JWT-SVID or WIT-SVID, a trust bundle or bundle map, a bundle endpoint configuration, a Workload Endpoint or Broker Endpoint socket address, or a credential folder, and prints which MUST and MUST NOT clauses it satisfies or violates. Each line cites the document and section.

`scc` only checks the artifact itself. Workload attestation, key rotation, Workload API behaviour and signature verification against a bundle are out of scope. This is not an official conformance suite; SPIFFE does not have one.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="demo/demo-dark.gif">
  <img alt="scc id on spiffe://Example.com/payments/ fails four SPIFFE-ID.md clauses (uppercase trust domain, trailing slash), each citing its section; scc x509-svid on a leaf with two URI SANs, a non-critical Key Usage and serverAuth only fails three X509-SVID.md clauses; the correctly issued SVID passes all 21 checks" src="demo/demo-light.gif" width="800">
</picture>

> [!IMPORTANT]
> spiffe-compliance-checker is before 1.0: flags and the JSON and SARIF output may change between minor releases.

## Install

```bash
# Homebrew (macOS and Linux)
brew install kanywst/tap/spiffe-compliance-checker

# Go 1.26 or later
go install github.com/dyokto/spiffe-compliance-checker/cmd/scc@latest
```

Prebuilt archives are on the [releases page](https://github.com/dyokto/spiffe-compliance-checker/releases). The [quick start](docs/quickstart.md) goes from install to one failing and one passing SPIFFE ID and JWT-SVID. Docs site: <https://dyokto.github.io/spiffe-compliance-checker/>.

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

Each subcommand prints one line per checked clause and exits 1 if any MUST clause fails. SHOULD violations are shown as `WARN` and do not change the exit code. A usage error exits 2. Output is coloured only when stdout is a TTY and `NO_COLOR` is unset.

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

The exit code is the same for all three formats. [docs/output-formats.md](docs/output-formats.md) has the JSON fields and a SARIF example for GitHub Code Scanning.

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

The clauses are from `spiffe/spiffe` at commit [`03e916d`](https://github.com/spiffe/spiffe/commit/03e916d) (2026-10-29).

`WIT-SVID.md`, `SPIFFE_Broker_Endpoint.md`, `SPIFFE_Filesystem_Delivery.md` and §7 of `SPIFFE_Workload_API.md` are marked Incubating upstream, so their clauses may still change. [docs/coverage.md](docs/coverage.md) has the detail per spec, including the edge cases and what is out of scope.

## Verifying a release

Every release has an SPDX 2.3 SBOM per archive (`<archive>.tar.gz.sbom.json`) and a keyless [cosign](https://github.com/sigstore/cosign) signature over `checksums.txt` (`checksums.txt.sigstore.json`).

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

## Security

Report vulnerabilities privately, as described in [SECURITY.md](SECURITY.md).

## License

Apache-2.0. See `LICENSE`.
