// Project-specific settings for the docs site. The rest of website/ is the shared
// template from dyokto/.github docs-site/; see site.config.example.mjs there.
export default {
  owner: 'dyokto',
  name: 'spiffe-compliance-checker',
  license: 'Apache-2.0',
  description:
    "Checks SPIFFE IDs, SVIDs and bundles against the SPIFFE spec's MUST clauses, citing the section for every result.",
  tagline: ['Is this SVID spec-compliant?', 'scc cites the clause.'],
  pitch:
    'Give scc a SPIFFE ID, an X.509-SVID, a JWT-SVID or WIT-SVID, a trust bundle or bundle map, a bundle endpoint configuration, a Workload or Broker Endpoint address, or a credential folder. It prints every MUST and SHOULD clause it checked as PASS, FAIL or WARN with the spec document and section, and exits 1 when a MUST clause fails. It checks the shape of artifacts only: no signature verification, attestation or Workload API calls.',
  facts: ['Go', 'one static binary', 'text, JSON, SARIF', 'Apache-2.0'],
  status: {
    label: 'Pre-1.0 (v0.9.0).',
    text: 'Checks follow spiffe/spiffe at commit 03e916d. Subcommands and output may change before 1.0.',
  },
  primaryDoc: { slug: 'coverage', label: 'Coverage' },
  verify:
    'Each release has a cosign-signed checksums.txt and an SPDX SBOM per archive.',
  failClosed:
    'Input scc cannot read or parse is an error with a non-zero exit, never a pass. It checks shape only and says so: no signature verification, no attestation.',
  pages: [
    { src: 'docs/quickstart.md', slug: 'quickstart' },
    { src: 'README.md', slug: 'overview', title: 'Overview' },
    { src: 'docs/coverage.md', slug: 'coverage', title: 'Coverage notes', group: 'Reference' },
    { src: 'docs/output-formats.md', slug: 'output-formats', group: 'Reference' },
    { src: 'SECURITY.md', slug: 'security', title: 'Security policy', group: 'Project' },
    { src: 'RELEASING.md', slug: 'releasing', title: 'Releasing', group: 'Project' },
  ],
  quickstart: {
    setup: 'CGO_ENABLED=0 go build -o bin/ ./cmd/scc',
    path: ['bin'],
    replace: [[/\bv?\d+\.\d+\.\d+\S*|\bdev\b/g, 'VERSION']],
  },
};
