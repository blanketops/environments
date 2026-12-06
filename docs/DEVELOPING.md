# Developing BlanketOps Environments

How the code is organised, how the repositories fit together, and how to
make the common kinds of change. For process — issues, branches, commit
format, sign-off, review — see [CONTRIBUTING.md](../CONTRIBUTING.md).

## How the repositories relate

A resource such as a Build or a ServiceUnit is defined once, as a versioned
protobuf contract. Kubernetes stores it inside an opaque envelope. This
module turns that envelope into typed intent and supplies the logic to act
on it. The controller runs that logic.

| Repository | Owns | Relation to this module |
|---|---|---|
| [environments-contract](https://github.com/blanketops/environments-contract) | Protobuf schemas under `blanketops/<group>/<version>/*.proto` and their generated Go | Imported here. The meaning of every field comes from it. |
| [environments-api](https://github.com/blanketops/environments-api) | CRD Go types and generated CRD manifests | Imported here. Every Kind is an envelope: `Spec.Contract runtime.RawExtension` plus `Status.Conditions`. |
| environments | Resolution, per-Kind domain logic, providers, the `core/` engine framework, the cache | This module. A library: no `cmd/`, no manager. |
| [environments-controller](https://github.com/blanketops/environments-controller) | The running manager: reconcilers, `core/domain.Domain` implementations, mediators | Imports this module and calls into it. |
| [environments-server](https://github.com/blanketops/environments-server) | An HTTP API over the cluster's CRs: list, get, create, health | Not a dependency of this module. Pre-0.0.1. Ships signed binaries and a container image. |
| [environments-install](https://github.com/blanketops/environments-install) | Installable manifests: CRDs, RBAC, samples; releases a signed `install.yaml` | Carries copies of the CRDs generated in environments-api. Not a Go dependency. |
| [environments-cli](https://github.com/blanketops/environments-cli) | The `bops` command-line client and Kubernetes bootstrapper | Not a Go dependency. Shipped alongside in releases. |
| [environments-tests](https://github.com/blanketops/environments-tests) | Conformance test suite for the API surface | Not a Go dependency. |
| [environments-docs](https://github.com/blanketops/environments-docs) | The documentation website | Describes the Kinds and their state transitions. |
| [environments-bots](https://github.com/blanketops/environments-bots) | GitHub Apps and CLI bots: releaser, developer, test-helper, cleaner, pr-reviewer | Runs the project's automation: release workflows, PR hygiene, test bookkeeping, PR review. Imports this module for Go types; ships its own binaries. |

Go dependencies point one way:

```
   environments-contract ─┐
                          ├─→ environments ─→ environments-controller
   environments-api ──────┘
```

A change that crosses repositories lands in that order, and each step is a
tagged release that the next one picks up through `go.mod`. Dependabot opens
the bump pull requests here for environments-api and environments-contract.

### Latest releases

A snapshot of the Go modules' newest tags on pkg.go.dev, as of 2026-12-01.
It goes stale; the truth is each repository's tags and, for what this module
builds against, [go.mod](../go.mod). Check go.mod before assuming a contract
field or a CRD Kind is available.

| Repository | Latest tag | Published |
|---|---|---|
| environments-contract | v0.7.2 | 2026-11-29 |
| environments-api | v0.4.6 | 2026-11-29 |
| environments | v0.9.6 | 2026-12-01 |
| environments-controller | v0.6.9 | 2026-11-25 |
| environments-bots | v0.1.1 | 2026-11-12 |

environments-server has no tag yet. environments-install, environments-cli,
environments-tests and environments-docs are not Go libraries and are not
listed there; see their GitHub releases.

## Bots

The `environments-bots` repository holds the GitHub Apps and CLI bots that
automate the BlanketOps family's repositories: release workflows, PR hygiene,
test bookkeeping, and PR review. Each bot is its own Go command under `cmd/`,
released on its own single-digit version scheme (`vX.Y.Z`), and run from
repository workflows through composite actions.

| Bot | What it does | Commands |
|-----|-------------|----------|
| `releaser` | Drives every release through its Release issue: plans the next release when develop has unreleased changes, cuts the release branch and its pull request, and attaches the tag and GitHub release after a person finalizes | `plan`, `cut`, `prepare`, `verify`, `complete` |
| `developer` | PR and `develop` hygiene: syncs `develop` with `main`, opens a pull request and tracking issue on a branch's first push, closes that issue when the pull request merges, commits gofmt/go mod tidy fixes | `sync`, `open`, `resolve`, `tidy` |
| `test-helper` | Keeps one GitHub issue per test file and posts every test run's results to it. CI runs it best-effort: a failure never fails the build | `sync`, `report` |
| `cleaner` | Keeps a repository's Actions footprint small: prunes old workflow runs | `runs` |
| `pr-reviewer` | Reviews pull requests against the repository's pull request template and issue templates, posts review comments and labels | `review` |

Every command takes `-dry-run` (read only) and `-repo <owner/name>`. The token
comes from `GH_TOKEN` (or `GITHUB_TOKEN`); in a workflow, mint one for the
bot's GitHub App with `actions/create-github-app-token`. Commit subjects and
other untrusted text shown in comments are written inside code spans.

### Using a bot from another repository

Every BlanketOps repository runs bots through composite actions in
`blanketops/environments-bots/.github/actions/<bot>@vX.Y.Z`. The action mints
a bot token for the calling repository, downloads the bot binary of that same
environments-bots release, verifies its Sigstore bundle against
`release.yml@refs/tags/vX.Y.Z` of this repository with cosign (a binary that
does not verify is never run), and runs one command.

Pin the action to a release tag, and bump it deliberately: the releaser step
at the end of each repository's `release.yml` and the other bot steps should
use the same environments-bots version.

## Path of a reconcile

1. The controller receives an event for a CR and builds a
   `core/command.Command` (type, GVK, object).
2. It calls `core/engine.Engine.Execute`. The engine looks the GVK up in
   `core/registry.Registry` and calls `Handle` on the registered
   `core/domain.Domain`.
3. The `Domain` implementation lives in the controller. It calls the
   resolution adapter for the Kind.
4. `resolution/<kind>/resolve` decodes `Spec.Contract`, validates it and
   returns a `Resolved<Kind>` struct.
5. The Domain passes that struct to the Kind's service in
   `pkg/apis/<kind>/application`.
6. The service maps it to the domain model, runs any providers from
   `pkg/apis/<kind>/api`, derives conditions from the outcome and writes
   them to the CR's status.

`core/` defines the framework (`Command`, `Domain`, `Registry`, `Engine`)
and implements none of the Domains. Everything else in this module is a
building block a Domain draws on.

The controller also runs observers: reconcilers that watch child resources
and write status only. They do not go through `Command` or the engine.
[docs/architecture](architecture) covers both sides in detail.

## Anatomy of a Kind

Each Kind has the same footprint. ServiceUnit is the smallest complete
example and a good one to copy from.

| Path | Purpose |
|---|---|
| `resolution/<kind>/resolve/` | `Resolve<Kind>(cr)` and the `Resolved<Kind>` structs. Decoding and validation only. |
| `resolution/<kind>/adapter/` | `Adapter` with a `Resolve` method wrapping the function above, so callers can inject it. |
| `resolution/<kind>/contract/` | One-way projection from the resolved struct to the contract proto, for hashing and audit. Never fed back into reconciliation. |
| `resolution/contract_resolution.go` | Top-level `Adapter` that dispatches any supported CR to its Kind's adapter. |
| `pkg/apis/<kind>/domain/` | The model: `model.go`, `state.go` (phases), `result.go`, `errors.go` (sentinel errors). |
| `pkg/apis/<kind>/application/` | `Mapper` (resolved to domain), `StatusWriter`, and the `<Kind>Service` with `Reconcile`. |
| `pkg/apis/<kind>/api/` | Providers that create real cluster objects. Present only when the Kind materialises something. |
| `pkg/intent/<kind>/` | Declared-intent builders, where a Kind needs them. |
| `cache/<kind>/` | Typed cache wrapper with `Set*`/`Get*` helpers and `PublishResolved`. |
| `core/predicates/predicates.go` | The Kind's case in `MeaningfulChangePredicate`. |

Deployment adds `reconcile/`, `strategy/` and `render/` because it dispatches
across runtimes. Add extra layers only when a Kind has that need.

## Patterns

**Contract first.** Field names, enums and semantics come from the
contract. Import its types from
`github.com/blanketops/environments-contract/blanketops/...`. Do not
redeclare a contract enum locally.

**Resolution decodes and nothing else.** A `Resolve<Kind>` function takes
the CR, rejects a nil object or an empty `Spec.Contract`, decodes the raw
JSON, validates required fields and returns a typed struct or an error. The
same spec always yields the same struct. No client calls, no clock, no
randomness.

**Three packages per Kind in `resolution/`.** `resolve`, `adapter` and
`contract` change for different reasons and are kept apart.

**One cohesive `domain` package.** Model, phases, result and errors refer
to each other and stay in one package.

**Service, Mapper, StatusWriter.** The service is constructed with its
collaborators and exposes `Reconcile`. The Mapper converts resolved to
domain types. The StatusWriter is the only thing that writes status.

**Providers behind an interface.** A Kind that materialises objects defines
a `Provider` interface in `api/provider.go` with an operation and a
`Teardown`. Implementations sit beside it (`kaniko.go`, `buildah.go`,
`buildpacks.go` for Build). Selection is explicit: Build uses
`application.BackendSelector`, Deployment uses `api.ProviderRegistry`.

**Idempotent writes.** Providers apply or create-or-update, so a repeated
reconcile converges and does not duplicate.

**Errors are returned.** Resolution and domain code does not panic.
Expected failures are sentinel errors in `domain/errors.go`, wrapped with
`%w` for context.

**Conditions carry the outcome.** Set them with
`core/conditions.SetCondition` at each stage. A service's `Reconcile` often
returns only the result of the status write, so a failed operation can
still return `nil`: read the CR's conditions to know what happened.

**Events for terminal outcomes.** Emit them through
`core/events.EventRecorder`.

**The cache is a fast path.** `cache.ObjectCache` stores fields keyed by
namespace, name and generation. Each Kind's wrapper publishes its resolved
fields so other Kinds can read them without an API call. A miss or a
backend error falls through to the informer cache, so publishing is
best-effort and must not fail a reconcile.

**Labels.** Objects created on behalf of a CR carry the
`environments.blanketops.dev/*` labels.

**Requeue with a delay.** `ctrl.Result{Requeue: true}` is deprecated in
controller-runtime. Return `RequeueAfter` with an explicit delay, or return
an empty result when the write you just made already triggers another
reconcile (adding a finalizer, for example).

## Running and testing

```bash
go build ./... && go vet ./...
golangci-lint fmt
golangci-lint run ./...
go test ./...
```

The linter must be the version CI pins, built with the Go release that
`go.mod` declares. A binary built with an older Go cannot read newer export
data and fails with `could not import sync` and `export data version`
errors on the standard library; this is a toolchain mismatch, not a code
problem. Check with `golangci-lint version` against the version in
`.github/workflows/ci.yml`, and reinstall with
`go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@<version>`
when they differ.

The lint gate is deliberately lean: correctness and security linters only
(govet, staticcheck, errcheck, ineffassign, unused, gosec, bodyclose,
copyloopvar, errorlint, misspell), with gofmt and goimports as formatters.
Style linters (revive, wrapcheck, mnd, gocritic, gocognit, gocyclo, unparam,
prealloc, modernize) are added back one at a time, never as a batch. The
config uses golangci-lint v2 keys (`linters.settings`, `linters.exclusions`,
`formatters.settings`); v1 keys such as `linters-settings` and
`issues.exclude-rules` are ignored silently by v2, so thresholds and
exclusions written that way never apply.

Suppress a finding with `//nolint:<linter> // reason` only with a reason and
a tracking issue. A bare `nolint` fails `nolintlint`.

Tests sit next to the code as `_test.go` files and use controller-runtime's
fake client. Register every type that has a status subresource with
`WithStatusSubresource`, or status updates fail with a misleading "not
found". The fake client runs no controllers, so readiness fields such as
`status.readyReplicas` are never populated.

`go test -race` needs cgo and a C compiler. On a runner with
`CGO_ENABLED=0` or no `gcc` it fails with `-race requires cgo`. CI enables
cgo when `gcc` is present and otherwise runs without the race detector.

New or changed code in `resolution/*` and `core/*` ships with tests that
cover every statement of it.

To see a change work end to end, write a throwaway `main.go` in a scratch
directory inside the module, build the Kind's service as the controller
would, run it against a fake client seeded with a CR, and print the objects
the client ends up holding. Delete the directory afterwards.

## Checks to run after a change

Every change runs the four baseline checks, whatever it touches. They are the
checks the pull request template asks for, and CI re-runs them, so a failure
you skip locally fails the pull request instead.

```bash
go build ./... && go vet ./...
gofmt -l .            # prints nothing when the tree is clean
golangci-lint run
go test ./...
```

On top of that baseline, add what the change calls for. Treat the rows that
apply as required, not optional.

| You changed | Also run | What a pass means |
|---|---|---|
| `resolution/*` or `core/*` | `go test -coverprofile=cover.out ./resolution/... ./core/...` then `go tool cover -func=cover.out` | Every statement you added or changed is covered. Only the `total:` line may be below `100.0%`; look at any other line that is |
| A `Resolve<Kind>` function or its validation | `go test ./resolution/<kind>/resolve -list '^Fuzz'`, then `go test ./resolution/<kind>/resolve -run '^$' -fuzz '^FuzzResolve<Kind>$' -fuzztime 30s` | The resolver never panics and still returns an error for malformed contracts. Run one target at a time: `-fuzz` refuses a pattern that matches several. Targets exist for Build, Deployment, Domain, Environment, GitHubEvent, GitRepository, Package and Route; ServiceUnit has none yet, so add one with any change to its resolver |
| `core/predicates` (a new Kind case, or a changed one) | `go test ./core/predicates/...` | The Kind reconciles on spec or annotation changes and stays quiet on status-only ones |
| Anything concurrent: `cache`, `core/registry`, `core/engine` | `go test -race ./core/... ./cache/...` | No data race. Needs cgo and `gcc`; without them it fails with `-race requires cgo`, so run it on a machine that has both |
| A provider in `pkg/apis/<kind>/api`, a service, or a mapper | `go test ./pkg/apis/<kind>/...`, then the throwaway end-to-end `main.go` described above | The conditions on the CR show the outcome you expect, not only a `nil` error. A repeated reconcile creates nothing twice |
| `go.mod`, a dependency bump, or a new contract or API version | `go mod tidy && git diff --exit-code go.mod go.sum`, then `go build ./... && go test ./...`, then `govulncheck ./...` | `go.mod` and `go.sum` are already tidy, everything still builds and passes against the new version, and no reachable vulnerability is introduced |
| A new Kind or a new contract field | The tests under "Changing an existing Kind" or "Adding a new Kind", plus the rows above for each package you touched | Accepted and rejected forms of every new field are covered |
| Documentation only | Nothing beyond reading it back | CI skips the build, vet, lint, test and coverage jobs for a change that only touches documentation |
| A workflow file | Review it against the [workflow comment standard](#workflow-comment-standard) | There is no local run; CI is the test, so check the header, timeouts, permissions and Summary step by eye |

### After a change that the controller or the cluster will see

This module is a library, so a green `go test ./...` here does not show that
the running controller still works. Before you release a change to the engine,
resolution, providers or the contract:

1. **In environments-controller**, bump this module and run `mage test`. It
   regenerates manifests and code, formats, vets, then runs `go test` over
   `./internal/...` and `./cmd/...` against an envtest API server.
2. **In environments-install**, when a CRD or RBAC role changed, run
   `make build-installer` followed by `make validate`. `validate` renders the
   manifests and applies them with a server-side dry run, so it needs a
   cluster context.
3. **In environments-tests**, run `make test` for the fixtures and the
   conformance tests that need no cluster. The behavioural suites in
   `tests/fake` and `tests/grpc` run in CI against an envtest API server with
   the CRDs from environments-install; run them locally the same way when you
   change a Kind's phases, conditions or status writes.

If a fixture or fake has to change to make a check pass, treat that as a
contract change and say so in the pull request, because the conformance suite
exists to catch exactly that drift.

### What CI runs

| CI job | Runs | When |
|---|---|---|
| Build | `go build ./...` | Every code change |
| Lint, Vet, Test | `go vet`, `golangci-lint` v2 at the version pinned in `.golangci.yml` and `ci.yml`, `go test`, all with `-mod=vendor` against a restored vendor snapshot | Every code change |
| Test and Coverage | `go test -coverprofile=coverage.out -covermode=set ./...`, with a per-package coverage table in the job summary | Every code change |
| Fuzz | One job per `FuzzResolve<Kind>` target, `-fuzztime` 60s by default | Weekly on Tuesday at 09:00 UTC, or on manual dispatch |
| govulncheck | Reachable-vulnerability scan | Weekly on Monday at 08:00 UTC, in the security workflow |

Your local `golangci-lint` must be the pinned version, built with the Go
release `go.mod` declares; see the toolchain note above. A local pass with a
different version is not a pass.

## Changing an existing Kind

Adding or changing a field:

1. Add the field to the Kind's `.proto` in environments-contract and
   release it. Skip this if the field already exists there.
2. Bump environments-contract in [go.mod](../go.mod).
3. Decode and validate the field in `resolution/<kind>/resolve/resolve.go`
   and add it to the `Resolved<Kind>Spec` struct.
4. Add it to the projection in `resolution/<kind>/contract/`.
5. Carry it through the `Mapper` into `pkg/apis/<kind>/domain`, and into
   providers if it affects what gets created.
6. Add `Set*`/`Get*` helpers in `cache/<kind>/` and include it in
   `PublishResolved` if other Kinds need to read it.
7. Add tests for the accepted and rejected forms of the field, then run the
   [checks for this change](#checks-to-run-after-a-change): the baseline,
   coverage of `resolution/*`, and the fuzz target for the Kind.

The CRD does not change: the envelope stores the contract without parsing
it.

## Adding a new Kind

Work through the repositories in dependency order. Steps 1, 2, 4 and 5 are
summaries; follow each repository's own contributor and agent guides for
the exact commands.

1. **environments-contract.** Add
   `blanketops/<group>/v1alpha1/<kind>.proto` with the Kind's message, spec
   and status. Shared enums go under `blanketops/common/v1`. Regenerate
   with `mage gen`, check with `mage verify`, and release.

2. **environments-api.** Copy an existing Kind file in
   `api/<group>/v1alpha1/` and rename it. Keep the envelope shape; do not
   add typed spec fields. Run `mage generate`, `mage manifests` and
   `mage verify`, then release.

3. **environments** (here).
   1. Bump both modules in [go.mod](../go.mod).
   2. Create `resolution/<kind>/resolve`, `adapter` and `contract`, with
      tests.
   3. Wire the adapter into
      [resolution/contract_resolution.go](../resolution/contract_resolution.go):
      a field on `Adapter`, a line in `NewAdapter`, a case in `Resolve`.
   4. Create `pkg/apis/<kind>/domain` and `pkg/apis/<kind>/application`.
      Add `pkg/apis/<kind>/api` with a `Provider` interface if the Kind
      creates cluster objects.
   5. Create `cache/<kind>/` if other Kinds will read its resolved fields.
   6. Add a case for the Kind to `MeaningfulChangePredicate` in
      [core/predicates/predicates.go](../core/predicates/predicates.go). A
      Kind with no case reconciles on every update, including status-only
      ones.
   7. Add the Kind to the primitives table and Project Structure in
      [README.md](../README.md).
   8. Release.

4. **environments-controller.** Bump this module. Add a Domain under
   `internal/domains/<kind>/`, a mediator under
   `internal/mediators/<kind>/`, and a reconciler under
   `internal/controller/<group>/`. Register the scheme and the reconciler
   in `internal/bootstrap/register.go`, add RBAC markers and run
   `mage manifests`.

5. **environments-install.** Add the generated CRD, its RBAC roles and a
   sample manifest.

6. **environments-server.** If the Kind should be listable over HTTP, add
   it to the server's kind handling and check that create, get and list
   behave for it.

7. **environments-docs.** Add the concept page and the API reference.

A Kind whose code exists here but is not wired into
`resolution/contract_resolution.go` and not registered in the controller
is not reconciled. Route and Domain were in that state at the last review;
check `resolution/contract_resolution.go` and the controller's
`internal/bootstrap/register.go` for the current state before relying on
either.

A change to what a contract means, as opposed to adding to it, may need an
amendment to ESP-0001. Open an issue first.

## Releasing

Every repository releases the same way. A person finalizes the release
through its Release issue; `finalize-release.yml` generates and commits
`CHANGELOG.md`, tags `vX.Y.Z` on `main` and syncs `develop`. The tag push
fires `release.yml`, which builds from the tagged commit, signs and attests
the artifacts, publishes the GitHub Release and reports back to the Release
issue through the releaser bot.

`release.yml` only reads `CHANGELOG.md`. Generating it there raced with the
`develop` sync and left `develop` missing the commit.

What a release signs depends on what the repository ships. Signing is
keyless: Sigstore through the workflow's GitHub OIDC identity, with no
long-lived keys to rotate.

| Repository | Signed and attested |
|---|---|
| environments-install | `install.yaml` and `checksums.txt`: SLSA build provenance, Sigstore bundle attached to the release as `install-<tag>.sigstore.json` |
| environments-server | Binaries and `checksums.txt` (SLSA provenance, Sigstore bundle attached), and the container image (cosign signature plus SLSA provenance in GHCR) |
| environments-bots | Bot binaries, each with a Sigstore bundle that the composite actions verify before running anything |
| this module | The docs bundle, attested on demand by `slsa-provenance.yml` |

Verify any of them with the GitHub CLI:

```bash
gh attestation verify <file> -R blanketops/<repository>
gh attestation verify oci://ghcr.io/blanketops/<image>:<tag> -R blanketops/<repository>
```

Before tagging, run the repository's local pipeline. Where a magefile
exists, `mage ci` runs the same checks as CI and `mage prerelease` also
cross-builds and previews the release notes without signing or publishing.
Put every breaking change into a major release before the tag: after `v1.0.0`
a Go module's breaking change needs a `/v2` module path and an import change
in every dependent repository.

## Workflow comment standard

Every workflow file in `.github/workflows/` starts with a box header:

```
# =============================================================================
# <filename>.yml — <one-line purpose>
#
# <description paragraph(s)>
#
# Trigger scope:
#   <what triggers it>
#
# Secrets required:
#   <secret names> — <what they're for>
# =============================================================================
```

Files that merge several former workflows (`ci.yml`, `security.yml`)
additionally use `─────────────` separators with per-job scope notes
(`# Job N: Name (from original.yml)`). Jobs that keep their original
trigger scope use an `if:` gate rather than broadening the top-level trigger.

Beyond the header, every workflow follows the same conventions:

- **Self-hosted runners.** Jobs run on `runs-on: self-hosted`. The one
  exception is anything that needs a GitHub-hosted runner, such as the
  `slsa-github-generator` reusable workflows; avoid those, and use
  `actions/attest-build-provenance` instead.
- **Go from `go.mod`.** Jobs do not use `actions/setup-go`. An
  "Ensure Go installed" step reads the version from `go.mod` and installs it
  once per runner to `/usr/local/go`, so bumping `go.mod` is the only step
  needed to move CI to a new Go release.
- **Pinned tools.** Tools such as golangci-lint and git-cliff are pinned to
  an exact version and installed only when the runner does not already have
  it. For golangci-lint use `version: <pin>` with `install-mode: binary`;
  `install-mode: none` runs whatever binary happens to be on the runner.
- **Timeouts.** Every job and every long step sets `timeout-minutes`.
- **A Summary step.** Each job ends with a `Summary` step, `if: always()`,
  that writes a short report to `$GITHUB_STEP_SUMMARY`: status, Go version,
  commit and the numbers that matter for that job (test counts, lint tool
  version, binary size and checksum, what was signed).
- **Least privilege.** Set `permissions` at the top and add only what a job
  needs. Signing needs `id-token: write` and `attestations: write`; pushing
  to GHCR needs `packages: write`.
- **Check step ids.** A step that reads `steps.<id>.outputs.*` for an id that
  does not exist resolves to an empty string without an error. When a token
  or version arrives empty, check the id first.