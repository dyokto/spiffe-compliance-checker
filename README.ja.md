<!-- site:skip -->
<img src="https://raw.githubusercontent.com/dyokto/.github/main/assets/projects/spiffe-compliance-checker.png" alt="spiffe-compliance-checker" width="150" align="right">
<!-- /site:skip -->

# spiffe-compliance-checker

[English](README.md) | **日本語**

[![ci](https://github.com/dyokto/spiffe-compliance-checker/actions/workflows/ci.yml/badge.svg)](https://github.com/dyokto/spiffe-compliance-checker/actions/workflows/ci.yml)

`scc` は、[SPIFFE](https://spiffe.io) の artifact が [SPIFFE 仕様](https://github.com/spiffe/spiffe/tree/main/standards) に合っているかを調べる CLI。SPIFFE ID、X.509-SVID、JWT-SVID / WIT-SVID、trust bundle、bundle map、bundle endpoint 設定、Workload Endpoint / Broker Endpoint のソケットアドレス、credential folder のどれかを渡すと、どの MUST / MUST NOT 句を満たし、どれに違反しているかを表示する。各行に仕様書名とセクション番号が付く。

`scc` が調べるのは artifact だけで、workload attestation、鍵のローテーション、Workload API の動作、bundle に対する署名検証は対象外。公式の conformance suite ではない (SPIFFE に公式のものはない)。

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="demo/demo-dark.gif">
  <img alt="scc id に spiffe://Example.com/payments/ を渡すと、大文字の trust domain と末尾の / で SPIFFE-ID.md の 4 句が FAIL し、各行が節番号を示す。URI SAN が 2 つ、Key Usage が非 critical、EKU が serverAuth だけの leaf 証明書は scc x509-svid で X509-SVID.md の 3 句が FAIL し、正しく発行した SVID は 21 項目すべて PASS する" src="demo/demo-light.gif" width="800">
</picture>

> [!IMPORTANT]
> spiffe-compliance-checker は 1.0 前で、フラグと JSON / SARIF の出力はマイナーリリースの間で変わることがある。

## インストール

```bash
# Homebrew (macOS と Linux)
brew install kanywst/tap/spiffe-compliance-checker

# Go 1.26 以降
go install github.com/dyokto/spiffe-compliance-checker/cmd/scc@latest
```

ビルド済みの archive は [releases ページ](https://github.com/dyokto/spiffe-compliance-checker/releases) にある。[quick start](docs/quickstart.md) (英語) では、インストールから、失敗する SPIFFE ID・JWT-SVID と通るものを 1 つずつ試すところまでを説明している。ドキュメントサイトは <https://dyokto.github.io/spiffe-compliance-checker/>。

## 使い方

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

各サブコマンドは、調べた句ごとに 1 行を出力する。MUST 句に 1 つでも違反があれば exit code は 1 になる。SHOULD 違反は `WARN` と表示され、exit code は変わらない。使い方の誤りは 2 になる。色が付くのは、stdout が TTY で `NO_COLOR` が未設定のときだけ。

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

exit code は 3 つの形式で同じ。JSON のフィールドと、GitHub Code Scanning に上げる SARIF の例は [docs/output-formats.md](docs/output-formats.md) (英語) にある。

## カバレッジ

| 仕様                                  | `scc` がチェックするもの                                                                            |
| ------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `SPIFFE-ID.md`                        | scheme、trust domain の charset / 長さ / case、path segment、URI 全長、query / fragment 不在        |
| `X509-SVID.md`                        | URI SAN 個数、leaf / signing の Basic Constraints、Key Usage 各 flag、EKU、leaf SPIFFE ID 規約      |
| `JWT-SVID.md`                         | `alg` whitelist、JWS Compact Serialization、`sub` / `aud` / `exp` の存在、`sub` の SPIFFE ID 妥当性 |
| `WIT-SVID.md`                         | 必須の `kid` / `typ=wit+jwt` / `alg`、`cnf.jwk` の構造とアルゴリズム、禁止された `aud`、`nbf` / `iss` の規約 |
| `SPIFFE_Trust_Domain_and_Bundle.md`   | JWKS shape、key ごとの `kty` / `use`、`spiffe_sequence` / `spiffe_refresh_hint`、x509 の `x5c`、bundle 全体での `kid` 一意性 |
| `SPIFFE_Trust_Domain_and_Bundle.md` §5 | bundle map: `trust_domains` の存在、trust domain 名の妥当性と一意性、内包する各 bundle、`spiffe_refresh_hint` の省略 |
| `SPIFFE_Federation.md` §5             | bundle endpoint 設定: 必須 3 パラメータ、profile 種別、endpoint URL の scheme と userinfo、profile 固有パラメータ、bootstrap bundle |
| `SPIFFE_Workload_API.md` §6.2.2, §7.1 | `FetchJWTBundles` / `FetchWITBundles` が返す JWT / WIT bundle: RFC 7517 の JWK Set の形、JWT bundle には JWT-SVID の署名鍵だけ (`use` なし、`jwt-svid`、`sig` のどれか)、WIT の全鍵に一意の `kid` |
| `SPIFFE_Workload_Endpoint.md` §4      | `SPIFFE_ENDPOINT_SOCKET`: `unix` / `tcp` scheme、`unix` は authority なし + 絶対パス、`tcp` は IP の host と port、それ以外の component なし |
| `SPIFFE_Broker_Endpoint.md` §4        | `SPIFFE_BROKER_SOCKET`: Workload Endpoint と同じ規則。ただし `tcp` の host は IP アドレスか DNS 名で、locality の WARN なし |
| `SPIFFE_Filesystem_Delivery.md` §2   | credential folder: 必須のファイル名、PEM ブロックの種別 / 順序 / ヘッダ / ブロック間データ、leaf と対応する PKCS#8 鍵、chain に trust anchor を含めない、trust domain ごとの trust bundle、空ファイルによる redaction |

句の出典は `spiffe/spiffe` の commit [`03e916d`](https://github.com/spiffe/spiffe/commit/03e916d) (2026-10-29)。

`WIT-SVID.md`、`SPIFFE_Broker_Endpoint.md`、`SPIFFE_Filesystem_Delivery.md` と `SPIFFE_Workload_API.md` の §7 は、本家で Incubating とされていて、句が変わることがある。仕様ごとの詳細、細かい条件、対象外の範囲は [docs/coverage.ja.md](docs/coverage.ja.md) にある。

## リリースの検証

各リリースには、archive ごとの SPDX 2.3 SBOM (`<archive>.tar.gz.sbom.json`) と、`checksums.txt` に対する keyless の [cosign](https://github.com/sigstore/cosign) 署名 (`checksums.txt.sigstore.json`) が付く。

リポジトリは v0.8.0 の後に `kanywst/spiffe-compliance-checker` から `dyokto/spiffe-compliance-checker` へ移った。署名者の identity はリリースによって違う。

| リリース | `-R` に渡すリポジトリ | 証明書の identity |
| --- | --- | --- |
| v0.8.0 より後 | `dyokto/spiffe-compliance-checker` | `https://github.com/dyokto/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>` |
| v0.8.0 まで | `kanywst/spiffe-compliance-checker` | `https://github.com/kanywst/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/<tag>` |

```bash
TAG=v<version>
gh release download "$TAG" -R dyokto/spiffe-compliance-checker -p 'checksums.txt*'

# 1. checksums.txt がこのリポジトリの release workflow で署名されたことを検証する
cosign verify-blob checksums.txt \
  --bundle checksums.txt.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity "https://github.com/dyokto/spiffe-compliance-checker/.github/workflows/release.yml@refs/tags/${TAG}"

# 2. 信頼できるようになった checksum リストと archive を突き合わせる
sha256sum --check --ignore-missing checksums.txt   # macOS は shasum -a 256 -c
```

## セキュリティ

脆弱性は公開の issue ではなく、[SECURITY.md](SECURITY.md) の手順で非公開に報告する。

## ライセンス

Apache-2.0。詳細は `LICENSE`。
