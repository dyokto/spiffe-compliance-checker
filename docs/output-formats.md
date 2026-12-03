# Output formats

`--format` selects how results are rendered. The exit code is identical across all three, so `json` and `sarif` are safe to gate CI on:

| Format          | Use case                                                                       |
| --------------- | ------------------------------------------------------------------------------ |
| `text` (default)| Human-readable, optionally colored report.                                     |
| `json`          | Stable object for automation (`jq`, scripts). Carries every assertion + summary.|
| `sarif`         | SARIF 2.1.0 for [GitHub Code Scanning](https://docs.github.com/en/code-security/code-scanning) and other aggregators. Only violations become results. |

Colors render only when stdout is a TTY and `NO_COLOR` is unset, so `text` output in a CI log has no escape sequences.

## JSON

One object per run: `subject` (what was checked), `summary` with `passed`, `failed` and `warnings` counts, and `assertions`, one entry per checked clause with `status` (`pass`, `fail` or `warn`), `spec`, `section`, `severity` (`MUST` or `SHOULD`; a MUST NOT clause is `MUST`), `text`, and `detail` when the check has a value to show.

```bash
scc id --format json 'spiffe://Example.com/payments/web-fe' | jq '.assertions[] | select(.status == "fail")'
```

## SARIF

```bash
# Fail a pipeline and upload findings to GitHub Code Scanning
scc x509-svid --format sarif leaf.pem > scc.sarif
```
