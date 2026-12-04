# Coverage notes

Per-spec detail behind the coverage table in the [README](../README.md#coverage): what `scc` checks for the newer and less obvious specs, and what it leaves to runtime.

The MUST clauses are pulled directly from the `spiffe/spiffe` main branch at commit [`03e916d`](https://github.com/spiffe/spiffe/commit/03e916d) (2026-10-29).

## WIT-SVID

The [WIT-SVID](https://github.com/spiffe/spiffe/blob/main/standards/WIT-SVID.md) is the third SVID type, added to the spec set in July 2026. It is a SPIFFE sub-profile of the IETF WIMSE Workload Identity Token: a JWS-signed JWT whose `cnf` claim binds the workload's public key to its SPIFFE ID. Unlike a JWT-SVID it is not a bearer token, so several rules invert — most visibly `aud`, which a JWT-SVID must carry and a WIT-SVID must not.

`scc` checks the token's shape only. The proof of possession that a WIT-SVID must always be presented with is a runtime concern and stays out of scope, as does signature verification.

`WIT-SVID.md` is marked **Stability: Incubating** in `spiffe/spiffe`, meaning breaking changes are avoided but may still be made in response to implementation experience. `SPIFFE_Filesystem_Delivery.md`, `SPIFFE_Broker_Endpoint.md` and the WIT-SVID Profile (§7) of `SPIFFE_Workload_API.md` are Incubating too; the other specs in the [README coverage table](../README.md#coverage) are marked Stable. Expect those clauses to move more than the rest.

A trust bundle publishes WIT signing keys as JWK entries with `use` set to `wit-svid` (`WIT-SVID.md` §6.1), so `scc bundle` accepts that value alongside `x509-svid` and `jwt-svid`, requires a `kid` on each such entry, and checks that no two keyed entries share a `kid`.

The bundles a Workload API server returns from `FetchJWTBundles` and `FetchWITBundles` are plain JWK Sets, not SPIFFE bundles (SPIRE leaves out `use`). Check those with `scc workload-bundle --profile jwt|wit`.

## Bundle maps

A [SPIFFE Bundle Map](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Trust_Domain_and_Bundle.md#5-spiffe-bundle-map) (`SPIFFE_Trust_Domain_and_Bundle.md` §5) is a `trust_domains` object holding one bundle per trust domain. `scc bundle-map` runs the full `scc bundle` sweep over every embedded bundle, attributing each assertion to the trust domain it came from, and layers the map's own clauses on top:

- `trust_domains` MUST be set, and MAY be empty.
- Each key MUST be a valid trust domain name. §5.1.1 defers to `SPIFFE-ID.md` §2 for that, so the same clauses that check the authority of a SPIFFE ID are reused verbatim on the keys.
- Trust domain names MUST be unique. This is the one clause a plain JSON unmarshal cannot enforce — most parsers, Go's included, silently keep the last of a duplicated key — so `scc` re-walks the raw bytes at token level. §6.3 explains the stakes: a duplicate name means the wrong trust anchors can end up validating an SVID.
- Bundles inside a map SHOULD omit `spiffe_refresh_hint`, the inverse of the standalone rule, because the hint applies to the map as a whole.

`kid` uniqueness stays scoped to a single bundle, so two trust domains reusing the same `kid` is not a collision.

## Federation

[SPIFFE Federation](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Federation.md) is how one trust domain learns another's trust bundle: the foreign trust domain publishes its bundle at a *bundle endpoint*, and a client fetches it. Almost all of that spec is runtime — TLS handshakes, certificate validation, HTTP GETs, redirect handling — and stays out of scope here. What `scc federation` checks is the part that exists before any connection happens: the **bundle endpoint configuration**, the parameters §5.1 says a client MUST hold before it can retrieve anything.

The spec defines those parameters but no serialization for them, so `scc federation` takes flags rather than a file. Inventing a config format would mean checking a shape the spec never specified:

```bash
# Figure 4's example: a non-self-serving https_spiffe endpoint
scc federation \
  --url 'https://example.com/production/bundle.json' \
  --profile https_spiffe \
  --trust-domain prod.example.com \
  --endpoint-spiffe-id 'spiffe://example.com/spiffe-bundle-server'
```

What it checks:

- All three §5.1 parameters are set. A missing one is a compliance failure in the report, not a usage error — that is the requirement being violated.
- The trust domain name is a valid trust domain name, via the same `SPIFFE-ID.md` §2 clauses a bundle map runs on its keys.
- The profile is one of the two §5.2 defines. Unlike an unrecognized bundle `use`, which §4.2.2 tells consumers to ignore, an unknown profile names a transport and authentication method the client does not have — nothing can connect.
- The endpoint URL uses the `https` scheme and carries no userinfo (§5.2.1.1 and §5.2.2.1 state this identically for both profiles).
- `https_spiffe` sets the endpoint server's SPIFFE ID (§5.2.2.2), which then gets the full `scc id` sweep.
- An `https_web` entry carrying `https_spiffe` parameters warns. §5.2.1.2's MUST NOT binds the profile rather than the operator, so this is not a failure — but an endpoint SPIFFE ID under `https_web` is nearly always a profile set to the wrong value, and the client will silently authenticate with Web PKI instead.
- A **self-serving** endpoint — one whose SPIFFE ID lives in the trust domain whose bundle it serves — is expected to carry a bootstrap bundle for the first retrieval. When one is supplied, it is checked as a full trust bundle. When the endpoint is *not* self-serving, §5.2.2.2 says its trust domain is configured separately, which a single configuration cannot show, so `scc` stays silent rather than emitting a vacuous result.

## Workload Endpoint

The [SPIFFE Workload Endpoint](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Workload_Endpoint.md) is where a workload fetches its SVIDs. The spec is almost entirely runtime — gRPC, the `workload.spiffe.io` metadata header, error codes, server reflection — and all of that stays out of scope. §4 is the exception: the address a workload is handed in `SPIFFE_ENDPOINT_SOCKET` has a fixed URI shape, and a wrong one fails before anything is dialed.

```bash
scc workload-endpoint 'unix:///run/spire/agent/public/api.sock'
scc workload-endpoint 'tcp://127.0.0.1:8000'

# No argument: check the value this workload would actually use. §4 makes
# clients fall back to SPIFFE_ENDPOINT_SOCKET, so scc does too.
scc workload-endpoint
```

What it checks:

- The scheme is `unix` or `tcp`. A bare path such as `/tmp/agent.sock` is a socket location but not a URI, and fails here. So does a raw space or non-ASCII byte, which RFC 3986 requires percent-encoded even though Go's URL parser lets it through.
- `unix`: no authority, and an absolute socket path. `unix://tmp/agent.sock` — one slash short — is the classic typo: `tmp` becomes the authority, and the check says so.
- `tcp`: the host is an IP address (a hostname such as `localhost` is not) and the port is a TCP port number. §4's own counter-example, `tcp://127.0.0.1:8000/foo`, fails because nothing but scheme, host and port may be set.
- A `tcp` host that is neither loopback nor link-local warns. §3 forbids TCP unless the endpoint can strongly authenticate workloads by source IP, but it also allows "other strong network-level assertions" such as an SDN policy, which no address can show — so this is a warning, not a failure. `0.0.0.0` and `::` warn for a sharper reason: they are a listener's wildcard, not an address a client can dial.

## Broker Endpoint

The [SPIFFE Broker Endpoint](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Broker_Endpoint.md) is where a *broker* fetches SVIDs: a component that acts on behalf of several workloads, such as a per-node proxy that replaced the per-workload sidecar. Like the Workload Endpoint, the spec is almost entirely runtime (gRPC, the `broker.spiffe.io` metadata header, mutual TLS, authorization), and all of that stays out of scope. Its §4 restates the Workload Endpoint's address rules for `SPIFFE_BROKER_SOCKET`, and `scc broker-endpoint` checks that value the same way, including the fallback to the environment variable with no argument.

```bash
scc broker-endpoint 'tcp://broker.example.com:8443'
scc broker-endpoint   # reads SPIFFE_BROKER_SOCKET
```

Two things differ from `scc workload-endpoint`, both because the broker may be served over the network and is mutually authenticated:

- A `tcp` host may be a DNS name as well as an IP address. A name must be an RFC 1123 host name; a last label that is all digits, such as `999.0.0.1`, is treated as a mistyped IPv4 address and fails.
- A routable host does not warn. The Workload Endpoint's §3 limit on TCP has no broker counterpart.

`SPIFFE_Broker_Endpoint.md` is marked **Stability: Incubating**.

## Filesystem Delivery

[SPIFFE Filesystem Delivery](https://github.com/spiffe/spiffe/blob/main/standards/SPIFFE_Filesystem_Delivery.md) is the alternative to the Workload API for applications that read their credentials from disk: a provisioning system writes them into a *credential folder*, as Kubernetes Pod Certificates and Cluster Trust Bundles do natively. §2 fixes the folder's shape, which is what `scc credential-folder` checks. How the application loads, refreshes and validates against those files (§3) is runtime and stays out of scope, as do the provisioning system's atomic-update and disk-hygiene SHOULDs.

```bash
scc credential-folder /var/run/secrets/spiffe
```

What it checks:

- The folder holds `credential-bundle.private-key.x509.pem` and at least one `<trust-domain>.spiffe-trust-bundle.x509.pem`. Other files and subdirectories are ignored, as §2 allows, and symlinks are followed, so a Kubernetes projected volume checks the same as a plain directory. When a required file is missing, any near-miss name (such as `example.org.trust-bundle.pem`) is pointed out in the failure; it is not itself a violation, since a file outside the spec's names is just another file.
- An empty file passes as a redaction (§2.3) and its contents are not checked. A *missing* credential bundle fails, with a pointer to §2.3's rule that redaction means leaving the file empty rather than removing it.
- Credential bundle: a PKCS#8 `PRIVATE KEY` block first, then `CERTIFICATE` blocks only, leaf first and chained by issuer → subject. The leaf must match the private key, the chain must stop at the certificate just below an anchor in the leaf's own trust bundle, and it must not carry that anchor itself, whether that anchor is self-signed or is one of the folder's own trust bundle certificates (§2.2 lets an intermediate be an anchor).
- Every file: no other PEM block types, no PEM headers, and nothing but whitespace between blocks. `encoding/pem` silently skips stray text and even a malformed block, so `scc` measures the gaps between blocks itself.
- Each trust bundle holds one or more parseable `CERTIFICATE` blocks, and the `<trust-domain>` in its name passes the same `SPIFFE-ID.md` trust domain clauses as a bundle map key, because §3.2 finds a peer's bundle by that name.
- A trust bundle exists for the leaf's own trust domain.
- The leaf SHOULD be an X.509-SVID. Since that is only a SHOULD, the `X509-SVID.md` sweep is folded into a single warning that names the clauses the leaf breaks. For the full per-clause result, run `scc x509-svid` on the same file: it reads the first `CERTIFICATE` block.

Chain order is checked by names only. Verifying signatures along the chain would be path validation, which belongs to the application.

`SPIFFE_Filesystem_Delivery.md` is marked **Stability: Incubating**, like `WIT-SVID.md`.
