# Quick start

Check a SPIFFE ID and a JWT-SVID with `scc`: each first in a form that breaks a MUST clause, with the spec section it breaks, then fixed. Every artifact is a string on the command line, so you need no files, no SPIRE and no network.

## Install

<!-- tabs -->

### Homebrew

macOS and Linux, prebuilt binary.

```sh
brew install kanywst/tap/spiffe-compliance-checker
```

### Go

Needs Go 1.26 or later. The latest release, v0.8.0, still declares the module path from before the repository moved, so `go install` needs that path and the version. Releases after v0.8.0 install from `github.com/dyokto/spiffe-compliance-checker/cmd/scc@latest`, as the README shows. Installs to `$(go env GOPATH)/bin`.

```sh
go install github.com/kanywst/spiffe-compliance-checker/cmd/scc@v0.8.0
```

### Linux and macOS binary

Pick the archive for your platform from the [releases page](https://github.com/dyokto/spiffe-compliance-checker/releases): `darwin_amd64`, `darwin_arm64`, `linux_amd64` or `linux_arm64`.

```sh
gh release download -R dyokto/spiffe-compliance-checker -p 'spiffe-compliance-checker_*_linux_amd64.tar.gz'
tar xzf spiffe-compliance-checker_*_linux_amd64.tar.gz scc
sudo install scc /usr/local/bin/
```

<!-- /tabs -->

Check it is on your `PATH`. A Homebrew or release binary prints its version; a `go install` build prints `dev`.

```console
$ scc --version
scc 0.8.0 (commit [..], built [..])
```

## A SPIFFE ID that breaks the spec

`SPIFFE-ID.md` §2.1 requires the trust domain to be lowercase. `scc` prints one line per clause it checked, with the document and section, and the value that broke the clause under the failing line:

<!-- test: exit=1 -->
```console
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
```

The exit status is `1`: a MUST clause failed. A failed SHOULD clause is printed as `WARN` and leaves the exit status at `0`.

## The same ID, lowercase

```console
$ scc id 'spiffe://example.com/payments/web-fe'
...
  PASS       SPIFFE-ID.md §2.1  trust domain MUST be lowercase
  PASS       SPIFFE-ID.md §2.1  trust domain MUST contain only [a-z0-9.-_], no percent-encoding
...
13 passed · 0 failed · 0 warnings
```

## A JWT-SVID signed with a shared secret

`scc jwt-svid` reads the token's header and claims; it does not verify the signature. This token's header is `{"alg":"HS256","typ":"JWT"}`, and its claims are `sub` `spiffe://example.com/payments/web-fe`, `aud` `["billing"]` and `exp` 2100-01-01. `JWT-SVID.md` §2.1 allows only RSA, RSA-PSS and ECDSA algorithms, so an HMAC algorithm fails:

<!-- test: exit=1 -->
```console
$ scc jwt-svid eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJzcGlmZmU6Ly9leGFtcGxlLmNvbS9wYXltZW50cy93ZWItZmUiLCJhdWQiOlsiYmlsbGluZyJdLCJleHAiOjQxMDI0NDQ4MDB9.c2lnbmF0dXJl
...
  FAIL       JWT-SVID.md §2.1   alg MUST be one of RS{256,384,512}, PS{256,384,512}, ES{256,384,512}
         → alg="HS256"
...
21 passed · 1 failed · 0 warnings
```

The same claims with `{"alg":"ES256","typ":"JWT"}` as the header pass:

```console
$ scc jwt-svid eyJhbGciOiJFUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJzcGlmZmU6Ly9leGFtcGxlLmNvbS9wYXltZW50cy93ZWItZmUiLCJhdWQiOlsiYmlsbGluZyJdLCJleHAiOjQxMDI0NDQ4MDB9.c2lnbmF0dXJl
...
  PASS       JWT-SVID.md §2.1   alg MUST be one of RS{256,384,512}, PS{256,384,512}, ES{256,384,512}
         → alg=ES256
...
22 passed · 0 failed · 0 warnings
```

## In a script or CI job

The exit status is the same for every `--format`. `json` lists each clause with its status, so a job can fail and say which clauses broke:

<!-- test: exit=1 -->
```console
$ scc id --format json 'spiffe://Example.com/payments/web-fe' | jq -c '.assertions[] | select(.status == "fail") | [.spec, .section, .text]'
["SPIFFE-ID.md","§2.1","trust domain MUST be lowercase"]
["SPIFFE-ID.md","§2.1","trust domain MUST contain only [a-z0-9.-_], no percent-encoding"]
```

`--format sarif` writes SARIF 2.1.0 for GitHub Code Scanning; see [Output formats](output-formats.md).

## Verify a release

Each release has a `checksums.txt` signed keylessly with cosign (the signature is the Sigstore bundle `checksums.txt.sigstore.json`) and an SPDX SBOM per archive. Releases up to v0.8.0 were signed by the workflow in `kanywst/spiffe-compliance-checker`, later ones by `dyokto/spiffe-compliance-checker`; the identity pattern below accepts both.

<!-- test: skip -->
```console
$ gh release download v0.8.0 -R dyokto/spiffe-compliance-checker \
    -p 'checksums.txt*' -p 'spiffe-compliance-checker_*_linux_amd64.tar.gz'
$ cosign verify-blob \
    --bundle checksums.txt.sigstore.json \
    --certificate-identity-regexp '^https://github.com/(dyokto|kanywst)/spiffe-compliance-checker/\.github/workflows/release\.yml@refs/tags/v' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    checksums.txt
Verified OK
$ sha256sum --ignore-missing -c checksums.txt
spiffe-compliance-checker_0.8.0_linux_amd64.tar.gz: OK
```

On macOS, use `shasum -a 256 --ignore-missing -c checksums.txt`. Releases do not carry GitHub build provenance attestations, so `gh attestation verify` has nothing to check.

## Next

- [Coverage notes](coverage.md): what each subcommand checks per spec, and what stays out of scope
- [Output formats](output-formats.md): the JSON fields and SARIF for GitHub Code Scanning
- [Overview](../README.md#usage): every subcommand and its arguments
