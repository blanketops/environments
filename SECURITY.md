# Security Policy

This policy covers every repository of BlanketOps Environments, listed in
[CODEBASES.md](CODEBASES.md).

## Supported Versions

Security fixes are only made for the latest released minor version — older
releases do not receive patches.

| Version | Supported          |
| ------- | ------------------ |
| 1.5.x   | :white_check_mark: |
| < 1.5   | :x:                |

The other repositories version independently; for each, only the latest
release is supported.

## Reporting a Vulnerability

Please **do not** open a public GitHub issue for security vulnerabilities.

Report vulnerabilities privately by emailing **ntlaletsi86@gmail.com** with:

- a description of the issue and its impact;
- the affected repository and version (or commit);
- steps to reproduce, and any relevant logs or proof-of-concept code.

## What happens next

- You should receive an acknowledgement within 5 business days.
- We'll follow up with an assessment and, if accepted, a target timeline
  for a fix once the issue is confirmed.
- If declined, we'll explain why (e.g. out of scope, not reproducible, or
  intended behavior).
- We keep you informed while the fix is prepared, and credit you in the
  advisory unless you ask us not to.

## Disclosure

Please give us a reasonable window to ship a fix before any public
disclosure. Once a fixed release is available, we publish a GitHub security
advisory in the affected repository describing the issue, the affected
versions and the fix.

## Security practices

How this repository is secured today.

### Static and dependency scanning

- CodeQL static analysis (Go) runs on pull requests and weekly; findings
  are uploaded to the GitHub Security tab.
- govulncheck scans the vendored dependency tree for reachable
  vulnerabilities, on pull requests and weekly.
- OpenSSF Scorecard checks the supply-chain posture on pull requests and
  weekly.
- Native Go fuzz targets (`testing.F`) cover the parsing of contract data
  taken from Custom Resources; they run in CI on pushes to `main` and on a
  weekly schedule.

### Dependency hygiene

- Dependabot keeps GitHub Actions and Go module dependencies current with
  weekly pull requests.
- The `vendor/` tree is built once and cached as a content-addressed OCI
  snapshot, keyed on the hash of `go.sum`. CI builds offline against
  `vendor/`, so an upstream module being yanked or tampered with cannot
  change what a build compiles.

### Release integrity

- Every release artifact — the Go package docs, the coverage reports and the
  SBOM — is signed with Cosign (keyless OIDC) **before** the release is
  published, so a published release always has signatures.
- SLSA v1 build-provenance attestations are generated for the release
  artifacts.
- An SPDX SBOM of the module (generated with syft) is attached to every
  release.
- The release workflows commit through the GitHub API, so their commits
  carry verified signatures.

### Repository controls

- Branch protection on `main` and `develop` requires CI checks to pass
  before merge (**Vendor Snapshot** and **Lint, Vet, Test** on both, plus
  **Test and Coverage** on `main`).
- Every commit requires a Developer Certificate of Origin sign-off.
- Vulnerability reports are handled privately (see
  [Reporting a Vulnerability](#reporting-a-vulnerability)); public issues
  are not used for security reports.
