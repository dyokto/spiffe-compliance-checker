# Security policy

## Reporting

Report through GitHub private vulnerability reporting: the repository's **Security** tab, then **Report a vulnerability** ([direct link](https://github.com/dyokto/spiffe-compliance-checker/security/advisories/new)). Do not open a public issue, pull request, or discussion.

Include the `scc` version or commit, the command line, a minimal reproduction (the artifact, or how to build one), and what an attacker gains. A report that comes with a failing test gets fixed first.

## What to expect

| Step | Time |
| --- | --- |
| Acknowledgement | 7 days |
| Assessment (accepted, declined, or more information needed) | 14 days |
| Fix released, or advisory published with a workaround | 60 days |

The 60-day limit holds even if a fix is not ready: the advisory goes out with what is known. If we need longer, we say why in the report thread before the deadline.

Fixes ship as a new release with a GitHub Security Advisory and, where it applies, a CVE. The advisory names the reporter unless they ask otherwise.

## Supported versions

Only the latest minor release receives fixes. Before 1.0, that is the only supported line.

## Scope

In scope: an artifact that violates a MUST clause `scc` checks but is reported as passing; a crafted SPIFFE ID, SVID, bundle, bundle map, or bundle endpoint response that crashes `scc` or exhausts memory or CPU; output that lets artifact content inject terminal escape sequences or forge SARIF / JSON results.

Out of scope: findings that need control of the command line or the host; denial of service that needs traffic volume rather than a crafted input; scanner output without a reachable path; runtime behaviour the README marks out of scope, such as signature verification and workload attestation.

There is no bug bounty.
