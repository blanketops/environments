## [1.5.0] - 2026-12-16

### 🚀 Features

- *(gitrepository)* Add GitRepositoryStatus, dumb StatusWriter, dedup PatchBuildTrigger (#722)

### 🐛 Bug Fixes

- *(gitrepository)* Use Unstructured for SSA patch to avoid scheme conflict (#724)
- *(gitrepository)* Add gitrepository-name/namespace labels for observer routing (#726)
- *(gitrepository)* Gofmt, add RepositoryReconciled to GitRepositoryStatus (#727)
- *(gitrepository)* Use Unstructured in deleteIfExists to avoid scheme conflict (#728)
- *(pkgs)* Fixes to gitrepository and build apis (#711)
- Resolve merge conflict debris from #711
- *(deployment)* Add Ready phase case to deriveCondition
- *(gitrepository)* Align service.go with mapper's 2-return MapResolvedToDomain on release branch (#740)
- *(gitrepository)* Add JSON tags to GitRepositoryStatus; add EnvironmentStatusContract type
- *(build)* Add JSON tags to BuildStatus
- *(build)* Domain owns contract write; add phase/lastUpdated to BuildStatus
- *(gitrepository)* Align service.go with mapper's 2-return MapResolvedToDomain on release branch (#740)
- *(lint)* Gofmt formatting in pkg/apis build and deployment
- *(lint)* Gofmt import order across all pkg/apis test files
- *(lint)* Goimports import order across all test files; errorlint in errors_test
- *(ci)* Exclude test-only dirs from gomarkdoc in finalize-release (#796)
- *(ci)* Keep ./ prefix in gomarkdoc exclude-dirs

### 📚 Documentation

- Auto-generate code documentation [skip ci] (#801)

### 🚜 Refactor

- *(gitrepository,build)* Move status persistence to domain; strip RetryOnConflict from build (#731)
- *(build)* Remove branch from service.Teardown; policy in mapper contract (#734)
- *(pkg/apis)* Harden CR service layer — 4 conditions, setContract, standard pipeline
- *(build/api)* Export trigger + retry annotation constants
- *(pkg/apis)* Remove RetryOnConflict from domain, route, serviceunit, build status writers

### 🧪 Testing

- *(pkg/apis)* Add co-located tests — build domain + build/deployment application
- *(pkg/apis)* Wave 2 — domain layers, application status, query coverage

### ⚙️ Miscellaneous Tasks

- Add magefile, retire staticcheck, fix README observer model
- *(magefile)* Add Fmt target, helper section, targets-first layout
- Bump test-helper to v0.1.2
- Add .gomarkdoc.yml to exclude test-only packages

### 💼 Other

- Merge release/v1.5.0 into main
- Merge release/v1.5.0 into main
- Merge release/v1.5.0 into main
- Merge release/v1.5.0 into main
## [1.4.0] - 2026-12-15

### 💼 Other

- V1.4.0 (#735)
## [1.3.0] - 2026-12-15

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v1.2.0

### 💼 Other

- *(mod)* Update mod dependencies
- V1.3.0 (#729)
## [1.2.0] - 2026-12-10

### 🚀 Features

- *(githubevent)* Add optional ingressHost for EventSource Ingress
- *(githubevent)* Use contract webhook secret ref in EventSource

### 📚 Documentation

- Auto-generate code documentation [skip ci] (#708)

### 🎨 Styling

- Fix gofmt and staticcheck issues

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v1.2.0 (#709)

### 💼 Other

- Feat/github-event-ingress into develop
- Merge release/v1.2.0 into main
## [1.1.0] - 2026-12-08

### 🚀 Features

- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(deployment)* Add ownerReferences to Deployment and Service for GC safety

### 🐛 Bug Fixes

- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(deployment)* Add ownerReferences to Deployment and Service for GC safety
- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(deployment)* Add ownerReferences to Deployment and Service for GC safety
- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(deployment)* Add ownerReferences to Deployment and Service for GC safety
- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(deployment)* Add ownerReferences to Deployment and Service for GC safety
- *(gitrepository)* Add DeployKey for SSH auth and ownerReferences for GC safety
- *(deployment)* Add ownerReferences to Deployment and Service for GC safety

### 🎨 Styling

- Gofmt fix for types.go
- Gofmt fix for types.go
- Gofmt fix for types.go
- Gofmt fix for types.go
- Gofmt fix for types.go
- Gofmt fix for types.go
- Gofmt fix for types.go

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v1.0.0
- *(docs)* Add examples, update readme
- *(docs)* Add examples, update readme

### 💼 Other

- *(developing)* Update docs
## [1.0.0] - 2026-12-01

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.9
- *(docs)* Update readme
- *(release)* Update changelog for v1.0.0 (#676)

### 💼 Other

- Merge release/v1.0.0 into main
## [0.9.9] - 2026-12-01

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.8
- *(release)* Update changelog for v0.9.9 (#673)

### 💼 Other

- Merge release/v0.9.9 into main
## [0.9.8] - 2026-12-01

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.7
- *(mod)* Update go sum
- *(release)* Update changelog for v0.9.8 (#670)

### 💼 Other

- Merge release/v0.9.8 into main
## [0.9.7] - 2026-12-01

### 🐛 Bug Fixes

- *(docs)* Remove docs for redo
- *(docs)* Remove docs for redo
- *(ci)* Redo local slsa generator

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.6
- *(release)* Update changelog for v0.9.7 (#666)

### 💼 Other

- Merge release/v0.9.7 into main
## [0.9.6] - 2026-12-01

### 🚀 Features

- *(deployment)* Migrate manifests git ops to in-process go-git (distroless)

### 🐛 Bug Fixes

- *(lint)* Update and fix lint issues
- *(lint)* Update and fix lint issues
- *(lint)* Update and fix lint issues
- *(lint)* Update and fix lint issues
- *(lint)* Update and fix lint issues
- *(docs)* Remove docs for redo
- *(docs)* Remove docs for redo

### 📚 Documentation

- Add missing package-level documentation comments
- Auto-generate code documentation [skip ci] (#661)

### ⚙️ Miscellaneous Tasks

- *(ci)* Bump anthropics/claude-code-action
- Sync main into develop after v0.9.5
- Switch personal account ntlaletsi70 -> blanketops org
- Switch self-hosted runners to GitHub-hosted ubuntu-latest
- Install cosign/ko/crane/syft/buf on hosted runners
- Update environments-contract to v0.6.9
- *(test)* Update test ci
- *(test)* Update test ci
- *(update)* Update actions
- *(release)* Update changelog for v0.9.6 (#662)

### ◀️ Revert

- Restore self-hosted runners (billing blocks hosted runners)

### 💼 Other

- Restore replace directive for environments-contract local development
## [0.9.5] - 2026-11-25

### 💼 Other

- V0.9.5 — contract v0.6.8 + dependabot hotfix
## [0.9.4] - 2026-11-25

### 🐛 Bug Fixes

- *(webhook+build)* Wire GitHub push -> SHA-tagged BuildRun end to end
- *(deployment,secrets)* Converge git-ssh ExternalSecrets; default branch main
- *(teardown)* Wire GitHubEvent Sensor teardown; gate GitRepository repo delete
- *(gitrepository)* Use unstructured Get in teardown gating (RepositoryList not in scheme)
- *(deployment)* Manifests repos default to dev branch, never main

### ⚙️ Miscellaneous Tasks

- *(release)* Use setup-go with module cache
- Add step timeouts to prevent hangs
- Add 25-min timeout to validate job
- Reduce validate timeout to 30 min
- Compute vendor tag locally in each job
- Sync develop with main after release/v0.9.3
- *(release)* Use setup-go with module cache
- Run vendor-snapshot on develop pushes

### 💼 Other

- Merge release/v0.9.4 into main
## [0.9.3] - 2026-11-22

### 🐛 Bug Fixes

- Remove leading slashes from all ExternalSecret remoteRef keys

### 🧪 Testing

- Fix 3 previously failing tests

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.2
- Install Go manually to bypass runner tool cache permission issue
- Skip test-helper on develop pushes to avoid GitHub API rate limits
- Skip known failing tests in validate and coverage jobs
- Parallelize coverage with matrix shards + timeout
- Remove coverage jobs, keep tests in validate
- Restore coverage job with proper caching
- *(release)* Update changelog for v0.9.3 (#637)

### 💼 Other

- Merge release/v0.9.3 into main
## [0.9.2] - 2026-11-20

### 🚀 Features

- *(gitrepository)* Expose Provider.Teardown via the service

### 🐛 Bug Fixes

- *(secrets/github)* Set ESO remoteRef.property for upjet token
- *(predicates)* Reconcile on deletion transition
- *(gitrepository)* Point webhook at the per-repo hookurl secret
- *(secrets/git)* Set remoteRef.property and guard empty cloneSecret
- Skip packages without tests in coverage bundle
- Filter empty lines from go list output in coverage bundle
- Use xargs for coverage bundle package list
- Use command substitution for coverage package list
- Run tests without coverage first, then generate coverage on single package
- Use go test ./... for tests, coverage on single package
- Skip known failing tests in release workflow
- Capture gh release view exit code properly
- Use GITHUB_TOKEN for release creation
- Use softprops/action-gh-release for release creation
- Add version extraction step for release workflow

### 📚 Documentation

- Auto-generate code documentation [skip ci] (#610)

### 🧪 Testing

- *(query)* Cover Environment lookup and context resolution

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.1
- *(develop)* Update resolution for environment to map latest secretstore contract changes
- *(release)* Update changelog for v0.9.2 (#611)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#614)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#616)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#618)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#620)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#622)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#624)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#626)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#628)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#630)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#632)
- Sync develop with main after release/v0.9.2
- *(release)* Update changelog for v0.9.2 (#634)

### 💼 Other

- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
- Merge release/v0.9.2 into main
## [0.9.1] - 2026-11-11

### ⚙️ Miscellaneous Tasks

- Make release.yml self-signing and atomic; retire release-assets.yml
- *(release)* Sign with verifiable Sigstore bundles
- Open a tracking issue per test file and post results (test-helper)
- Sync develop with main after release/v0.9.0
- *(release)* Update changelog for v0.9.1 (#574)
## [0.9.0] - 2026-11-10

### 🐛 Bug Fixes

- *(release)* Install Syft to writable RUNNER_TEMP, not /usr/local/bin

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.8.9
- Fix create-github-app-token credential references
- Run bots from the baked toolchain, not internet downloads
- Sign and attest every release asset (SLSA v1)
- Run pr-reviewer from the baked toolchain binary
- Label the release token steps as the Developer App
- Consolidate fuzzing into ci.yml, drop the duplicate workflow
- *(security)* Drop dead push/pull_request conditions
- *(release)* Update changelog for v0.9.0 (#478)

### 💼 Other

- Merge release/v0.9.0 into main
## [0.8.9] - 2026-11-09

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.8.8
- *(release)* Update changelog for v0.8.9 (#464)
## [0.8.8] - 2026-11-09

### 🚀 Features

- *(core/engine)* Add async worker pool and circuit breaker

### 🐛 Bug Fixes

- Remove StoreName from contract adapter after environments-contract v0.5.8

### 📚 Documentation

- Move roadmap to docs site as source of truth
- Sync architecture doc version pins to go.mod
- Standardize workflow header comments
- Document environments-bots and pr-reviewer bot in DEVELOPING.md
- Standardize open-pr.yml header comments
- Auto-generate code documentation [skip ci] (#426)
- Standardize workflow headers
- Update create-github-app-token to use client-id
- Add architecting and developing sections
- Auto-generate code documentation [skip ci] (#460)

### 🎨 Styling

- Gofmt the tree

### 🧪 Testing

- *(engine)* Remove unused benchDomain.handledCount
- Confirm open creates the tracking issue too

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.8.7
- *(finalize)* Continue when the release pull request is already merged
- Run the releaser in the release workflows
- Sync develop with main
- Deploy the developer bot (open + resolve)
- *(hack)* Update build-push
- *(ci)* Bump the github-actions group with 2 updates
- *(ci)* Bump anthropics/claude-code-action
- *(errors)* Eliminate build ci errors
- *(ci)* Update bots versions
- *(errors)* Eliminate build ci errors
- *(developer)* Pin the developer bot to v0.0.8
- *(developer)* Sanitize resolve-issue input
- *(ci)* Bump the github-actions group across 1 directory with 2 updates
- *(ci)* Bump the github-actions group with 2 updates
- *(release)* Update changelog for v0.8.8 (#461)

### 💼 Other

- *(deps)* Bump environments-contract to v0.5.8
- *(deps)* Bump environments-bots releaser to v0.0.7
- *(deps)* Bump developer binary to v0.1.0
- *(deps)* Bump developer binary to v0.1.0
## [0.8.7] - 2026-10-21

### 🐛 Bug Fixes

- Use the verbatim Apache-2.0 license text

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Make the release workflows' commits verified
- *(release)* Update changelog for v0.8.6
- *(slsa)* Pause provenance and stop claiming it
- *(ci)* Bump anthropics/claude-code-action
- Turn off setup-go's cache on the self-hosted runners
- Do not fail a job when the artifact upload is refused
- Drop the private-module setup
- *(ci)* Bump anthropics/claude-code-action
- Sync develop with main
- Sync develop with main
- Land bot writes to main through pull requests
- Sync develop with main
- *(release)* Update changelog for v0.8.7 (#398)

### 💼 Other

- Merge release/v0.8.7 into main
## [0.8.6] - 2026-10-10

### 🚀 Features

- *(serviceunit)* Give a build-type ServiceUnit the image its Build pushed
- *(serviceunit)* Pull a build-type ServiceUnit's image with the Build's secret

### 🐛 Bug Fixes

- *(deployment)* Report a ServiceUnit that could not be applied as a failure
- *(packages)* Report teardown as in progress until the kapp App is gone
- *(deployment)* Tear a Deployment down without its ServiceUnits

### 📚 Documentation

- *(readme)* List the repositories that make up the project
- Move SECURITY.md back to the repository root
- *(readme)* Fix the documentation links
- List the project's codebases in CODEBASES.md
- Auto-generate code documentation [skip ci]
- Bring the security policy move and the repository list to main
- Bring CODEBASES.md and the README link fixes to main

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.8.5
- Sync develop with main after release/v0.8.5
## [0.8.5] - 2026-10-09

### 🚀 Features

- *(packages)* Add Teardown and own the kapp App
- *(packages)* Let the kapp App fetch a private package repository
- *(packages)* Apply the declared ref and path of the package repository
- *(packages)* Give the kapp App a service account
- *(packages)* Bind the Package service account to a deployer ClusterRole

### 🐛 Bug Fixes

- *(build)* Let the status writer drop superseded conditions
- *(build)* Resolve a Build that declares no policy to an empty one
- *(build)* Write only what the Build declares onto Shipwright objects
- *(build)* Require the strategy and stop the mapper panicking
- *(packages)* Read the Package contract with the proto's field names
- *(packages)* Reconcile every Package and stop crashing on optional fields
- *(packages)* Read a failed kapp App as failed, in one place
- *(packages)* Report the App's state from the wired provider
- *(packages)* Report kapp's useful error, not the pointer to it

### 📚 Documentation

- *(readme)* List the Package reconcilers under serviceaccounts
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.8.4
- Sync develop with main after release/v0.8.4

### 💼 Other

- Merge release/v0.8.5 into main
## [0.8.4] - 2026-10-08

### 🚀 Features

- *(build)* Add the pushed image to the Build status

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.8.3
- Sync develop with main after release/v0.8.3

### 💼 Other

- Merge release/v0.8.4 into main
## [0.8.3] - 2026-10-08

### 🐛 Bug Fixes

- Resolve Build.spec.contract.policy.allowedTriggers correctly
- StatusWriter.Write now persists Status.Contract, not just conditions
- *(build)* Build the triggered commit in the Buildah and Buildpacks providers

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Add community and governance files for CNCF Sandbox readiness
- Add logo to README and AGENTS.md
- Remove networking section and correct project structure in README
- Add DEVELOPING.md
- Add sync-docs skill, rewrite verify skill, correct coverage wording
- List DEVELOPING.md in the README
- Add Claude Code project instructions and path-scoped rules
- Move policy files to .github and DEVELOPING.md to docs

### 🧪 Testing

- *(build)* Cover retry scenarios across the build providers

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.8.2
- Switch all workflow jobs to self-hosted runners
- Switch all workflow jobs to self-hosted runners
- Store and restore the vendor snapshot with oras instead of Docker
- Run CodeQL, Scorecard, govulncheck and fuzz jobs on GitHub-hosted runners
- Stop running security and fuzz jobs on push and pull_request
- Use the runner image's tools and the runners' persistent cache
- Stop vendor-snapshot uploading Go's cache to GitHub
- Sync develop with main
- Report Scorecard results when a single check cannot run
- Add sync-docs workflow stub
- Add shared Claude Code settings and ignore personal ones
- Skip build, vendor, test and coverage jobs for docs-only changes

### 💼 Other

- Merge release/v0.8.3 into main
## [0.8.2] - 2026-08-22

### 🐛 Bug Fixes

- Correct SLSA provenance output key mismatch
- Close the release.yml changelog race too

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.9.0
- *(release)* Update changelog for v0.8.1
- Sync develop with main after manual v0.8.1 changelog fix

### 💼 Other

- Merge release/v0.8.2 into main
## [0.8.1] - 2026-08-22

### 🚀 Features

- *(domain)* Add Teardown to Provider and DomainService

### 🐛 Bug Fixes

- Regenerate docs synchronously in Finalize Release

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.8.0
- Sync develop with main after release/v0.8.0
- *(release)* Update changelog for v0.9.0

### 💼 Other

- Merge release/v0.9.0 into main
## [0.8.0] - 2026-08-22

### 🐛 Bug Fixes

- Add Route Teardown -- Provider interface, RouteService

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.7.9
- Sync develop with main after release/v0.7.9

### 💼 Other

- Merge release/v0.8.0 into main
## [0.7.9] - 2026-08-22

### 🐛 Bug Fixes

- GitOps commit/push ran against a repo that was never cloned
- Six correctness bugs from the full-repo review pass
- Replace bogus doc comments attached to exported funcs
- GitHubEvent Ensure() no longer sets owner references
- Complete GitOps Teardown -- clone/auth wiring, detached-HEAD push
- Wire DeploymentService.Teardown through the dispatch chain
- Split Flux CR teardown from manifests-repo file removal
- Git commit calls had no identity, failing outright in CI/prod pods

### 📚 Documentation

- Add missing package doc comments across cache/
- Fix ragged line-wrap in two package doc comments
- Fix last banner-as-doc comment, regenerate docs/code
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.8
- *(release)* Update changelog for v0.7.8
- Sync develop with main (auto-docs + changelog commits from v0.7.8)

### 💼 Other

- Merge release/v0.7.9 into main
## [0.7.8] - 2026-08-20

### 🐛 Bug Fixes

- *(templates)* Move issue templates to the path GitHub actually reads
- *(templates)* Remove Contract Change issue type -- doesn't belong here

### 📚 Documentation

- Refresh generated code docs via gomarkdoc
- Fill in missing GoDoc comments, regenerate docs/code

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.7.7
- Drop unnecessary App-token auth from read-only build/scan/coverage jobs
- *(ci)* Bump the github-actions group across 1 directory with 6 updates (#295)
- Bring issue/PR template fixes into main

### 💼 Other

- Merge release/v0.7.8 into main
## [0.7.7] - 2026-08-20

### 📚 Documentation

- Fix stale self-hosted comment in ci.yml's folded-in fuzz job
- Fix stale README references

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.6
- Run workflows on ubuntu-latest instead of self-hosted runners (redo)
- Sync develop with main (release.yml App token + Teardown stub)
- *(release)* Update changelog for v0.7.6
- Sync develop with main (dependency bump)
## [0.7.6] - 2026-08-19

### 🚀 Features

- *(environment)* Provision Vault ClusterSecretStore/SecretStore; expand fuzz coverage
- *(deployment)* Wire Teardown through strategy/reconcile/application (#290)

### 🐛 Bug Fixes

- *(ci)* Match code-docs.yml GPG committer identity to the signing key (#275)
- *(ci)* Heal stale vendor-snapshot cache and simplify coverage summary (#276)
- *(deployment)* Untangle execution + domain layers, fix strategy bug (#281)
- *(deployment)* Stub out DeploymentService.Teardown pending reconcile support

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Regenerate code documentation (#284)
- Auto-generate code documentation [skip ci]
- Fix stale self-hosted comment in ci.yml's folded-in fuzz job

### 🚜 Refactor

- *(deployment)* Split strategy/reconcile dispatch out of api (#289)

### 🧪 Testing

- *(resolution)* Add native Go fuzz tests for CR contract resolvers (#291)
- Add coverage for pkg/apis/serviceunit and the cache/* layer (#280)
- *(resolution)* Add native Go fuzz tests for CR contract resolvers

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.7.5
- Switch all workflow jobs to self-hosted runners
- Add act config for running GitHub Actions workflows locally (#292)
- Run workflows on ubuntu-latest instead of self-hosted runners
- Move SLSA provenance to its own standalone workflow (#272)
- *(code-docs)* Commit generated docs via the Git Data API, drop GPG (#285)
- Sync develop with main after release/v0.7.5
- Consolidate 10 workflows to 7; close self-hosted-runner gap on develop
- Run workflows on ubuntu-latest instead of self-hosted runners (redo)
- Use GitHub App token for release.yml's changelog push

### 💼 Other

- Bring release/v0.7.5 into develop (resolves PR #282)
- Bring main into develop (main wins on conflict)
- Merge release/v0.7.6 into main
## [0.7.5] - 2026-07-19

### 🚀 Features

- *(serviceunit)* Give ServiceUnit its own resolution + domain floor (#265)

### 🚜 Refactor

- *(deployment)* Split strategy/reconcile dispatch out of api (#283)

### 🧪 Testing

- Add full coverage for resolution/* packages (#262)

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.7.4
- *(release)* Update changelog for v0.7.3 (#263)
- *(release-assets)* Generate SLSA provenance for release assets (#268)
- Sync develop with main after release/v0.7.4
- Move SLSA provenance to its own standalone workflow (#272) (#274)
- Move SLSA provenance to its own standalone workflow (#278)

### 💼 Other

- V0.7.5 (#273)
- Resolve release/v0.7.4 into develop
- Bring main into release/v0.7.5 (resolves PR #286)
- Merge release/v0.7.5 into main
## [0.7.4] - 2026-07-17

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.7.3
- Prune old vendor-snapshot GHCR images on a schedule (#256)
- Sync develop with main after release/v0.7.3

### 💼 Other

- V0.7.4 (#261)
- Resolve main into release/v0.7.4
- Merge release/v0.7.4 into main
## [0.7.3] - 2026-07-17

### 🐛 Bug Fixes

- Delete the underlying Secret, not just the ExternalSecret, on Build teardown (#248)
- Bring pkg/secrets reconcilers up to convention (#250)

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### 🚜 Refactor

- Split core into per-concern subpackages (#252)

### 🧪 Testing

- Split pkg/secrets into per-reconciler subpackages with full coverage (#251)
- Add full coverage for core/{cache,command,conditions,engine,events,predicates,registry} (#254)

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.2
- Authenticate via GitHub App instead of expired GH_PAT (#249)
- Reconcile main with develop history
- Prune old vendor-snapshot GHCR images on a schedule (#257)
- Prune old vendor-snapshot GHCR images on a schedule (#256) (#258)

### 💼 Other

- Merge release/v0.7.3 into main
## [0.7.2] - 2026-07-13

### 🚀 Features

- Add advanced CodeQL workflow with job summary (#240)

### 🐛 Bug Fixes

- Add workflow_dispatch to release-assets.yml, fix GH_PAT typo (#230)
- Pass --repo explicitly to gh release upload calls (#231)
- Resolve environments-api go.mod/import casing mismatch on main (#236)
- Tighten workflow token permissions (#241)
- Run CodeQL on every push, not just main (#242)

### 📚 Documentation

- Add SECURITY.md (#238)

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.1
- *(release)* Update changelog for v0.7.1
- Lowercase github.com/BlanketOps org in imports and go.mod (#233) (#232)
- Add dependabot config for github-actions and gomod (#237)
- *(ci)* Bump the github-actions group with 8 updates (#239)
- Lowercase github.com/BlanketOps org in imports and go.mod (#233)
- Complete environments-api rename, add build.yml summary (#234)

### 💼 Other

- Merge release/v0.7.2 into main
## [0.7.1] - 2026-07-12

### 🚀 Features

- Add minimal per-push build workflow
- Add OpenSSF Scorecard CI workflow

### 🐛 Bug Fixes

- Repair broken import paths from botched module rename
- Correct ghcr.io casing and align release-assets.yml with actual repo layout
- Bundle install manifest and CRDs from environments-install
- Make vulnerability scan report-only, never fail the build
- Clean up CI workflow comments and align inconsistencies across pipelines
- Switch commit signing from SSH to GPG
- Bump ghaction-import-gpg to v7 to fix intermittent signing failures (#228)
- Switch commit signing from SSH to GPG
- Hardcode lowercase GHCR path in coverage.yml
- Pin Scorecard action to exact release tag
- Render govulncheck findings as a markdown table in the job summary

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.7.0
- Add temporary GPG secret diagnostic workflow (#229)
- Remove temporary GPG secret diagnostic workflow

### 💼 Other

- Merge release/v0.7.1 into main
## [0.7.0] - 2026-07-11

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.6.9
- Sync develop with main after release/v0.6.9
## [0.6.9] - 2026-07-05

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.6.8
- Sync develop with main after release/v0.6.8
## [0.6.8] - 2026-07-05

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.7
## [0.6.7] - 2026-07-04

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.6
## [0.6.6] - 2026-07-04

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.6.5
- Sync develop with main after release/v0.6.5
## [0.6.5] - 2026-07-01

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.4
- Sync develop with main after release/v0.6.4
- Sync develop with main after release/v0.6.4

### 💼 Other

- Merge release/v0.6.5 into main
## [0.6.4] - 2026-07-01

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.3
- *(release)* Update changelog for v0.6.3

### 💼 Other

- Merge release/v0.6.4 into main
## [0.6.3] - 2026-07-01

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.2
## [0.6.2] - 2026-07-01

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.1

### 💼 Other

- *(release)* Add deletes and teardowns
## [0.6.1] - 2026-06-29

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.6.0

### 💼 Other

- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
- *(structure)* Update to pkg/apis
## [0.6.0] - 2026-06-28

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.9
- *(release)* Update changelog for v0.5.9

### 💼 Other

- *(release)* Update route and domain cache and resolution
- *(release)* Update route and domain cache and resolution
- *(release)* Update route pkg/api
- *(release)* Update domain pkg/
- *(release)* Update readme
- *(release)* Update vulnerability scan ci
## [0.5.9] - 2026-06-27

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.5.8
- Sync develop with main after release/v0.5.8
## [0.5.8] - 2026-06-27

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.7

### 💼 Other

- *(release)* Apply cache for environment
## [0.5.7] - 2026-06-27

### 🎨 Styling

- Auto-format and tidy [skip ci]
- Auto-format and tidy [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.6
- *(release)* Update changelog for v0.5.6

### 💼 Other

- *(release)* Update fixes for all secrets to storename
- Merge release/v0.5.7 into main
## [0.5.6] - 2026-06-27

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.5

### 💼 Other

- *(route)* Rebase for release, pkg/route, sanitize for build selector
- *(gitrepository)* Align with pattern upstream controller
- *(gitrepository)* Sanitize pkg/secrets reconciler secrets
- *(release)* Update route
- *(release)* Construction of environment, resolution updated
- *(release)* Construction of environment, resolution updated
- Merge release/v0.5.6 into main
## [0.5.5] - 2026-06-26

### 🚀 Features

- *(cache)* Add cache layers init for route and domain types

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.4
## [0.5.4] - 2026-06-25

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### 🎨 Styling

- Auto-format and tidy [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.3
## [0.5.3] - 2026-06-22

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.5.2
- Sync develop with main after release/v0.5.2
## [0.5.2] - 2026-06-22

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.5.1
## [0.5.1] - 2026-06-18

### 🚀 Features

- *(githubevent)* Update to consume and own githubpayload

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.5.0
- Sync develop with main after release/v0.5.0

### 💼 Other

- *(tidy)* Mod tidy, space finalzie release ci, no buildtrigger contract-adapter
- *(buildtrigger)* Remove
- Merge release/v0.5.1 into main
## [0.5.0] - 2026-06-18

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.9
- Sync develop with main after release/v0.4.9

### 💼 Other

- *(debt)* Remove runtime/events
- Merge release/v0.5.0 into main
## [0.4.9] - 2026-06-18

### 🚀 Features

- *(githubpaylod)* Add resolution

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.8
- Sync develop with main after release/v0.4.8

### 💼 Other

- *(githubevent)* Githubpayload construction
- Merge release/v0.4.9 into main
## [0.4.8] - 2026-06-18

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.7
- Sync develop with main after release/v0.4.6
- Sync develop with main after release/v0.4.7

### 💼 Other

- *(githubevent)* Replace datakeys for github index deps
- Merge release/v0.4.8 into main
## [0.4.7] - 2026-06-18

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.6

### 💼 Other

- *(githubevent)* Add repository as required upstream
- Merge release/v0.4.7 into main
## [0.4.6] - 2026-06-18

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.5
- Sync develop with main after release/v0.4.5
- Sync develop with main after release/v0.4.6
- Sync develop with main after release/v0.4.6

### 💼 Other

- Merge release/v0.4.6 into main
- Merge release/v0.4.6 into main
- Merge release/v0.4.6 into main
## [0.4.5] - 2026-06-17

### 🚀 Features

- *(githubevent)* Rewrite to use core argo-events apis,mod tidy,
- *(githubevent)* Minor

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.4
- Sync develop with main after release/v0.4.4

### 💼 Other

- *(githubevent)* Type to be removed, in triage, init no resolution
- *(housekeeping)* Rebase for 0.4.5
- Merge release/v0.4.5 into main
## [0.4.4] - 2026-06-17

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.4.2
- Sync develop with main after release/v0.4.3

### 💼 Other

- Merge release/v0.4.4 into main
## [0.4.3] - 2026-06-17

### 📚 Documentation

- Auto-generate code documentation [skip ci]
- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.2

### 💼 Other

- *(githubevent)* Api broken call payload in payload consumed
## [0.4.2] - 2026-06-17

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.4.1
- Sync develop with main after release/v0.4.1

### 💼 Other

- *(githubevent)* Api broken call payload in payload consumed
- Merge release/v0.4.2 into main
## [0.4.1] - 2026-06-17

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.4.0

### 💼 Other

- *(githubevent)* Api broken call v1 fix
- Merge release/v0.4.1 into main
## [0.4.0] - 2026-06-17

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.9
- Sync develop with main after release/v0.3.9

### 💼 Other

- *(pkg/githubevent)* Eventsensor at cr ns
- Merge release/v0.4.0 into main
## [0.3.9] - 2026-06-17

### 🚀 Features

- *(ci)* Update codedocs

### 📚 Documentation

- Auto-generate code documentation [skip ci]

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.3.8
- *(release)* Update changelog for v0.3.8
- Sync develop with main after release/v0.3.9
- Sync develop with main after release/v0.3.9
- Sync develop with main after release/v0.3.9

### 💼 Other

- Merge release/v0.3.9 into main
- Merge release/v0.3.9 into main
- Merge release/v0.3.9 into main
- *(ci/pkg)* Fix ci release, eventsensor at cr ns
- Merge release/v0.3.9 into main
## [0.3.8] - 2026-06-16

### 🚀 Features

- *(rebase)* Init rebase for v0.3.5, update spelling filename, ci pinned version test only with for now, TODO, support multiple images with differnt golang versions,
- *(rebase)* Init rebase for v0.3.5, update spelling filename, ci pinned version test only with for now, TODO, support multiple images with differnt golang versions, ci do not install
- *(docs)* Udpate comments
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo
- *(vendor)* Vendor mod, update ci to vendor, intent out to roo

### 🎨 Styling

- Auto-format and tidy [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.7
- Sync develop with main after release/v0.3.7

### 💼 Other

- *(rebase)* Add codedocs to ignore, add comments
- *(rebase)* Add comments
- Merge release/v0.3.8 into main
## [0.3.7] - 2026-06-15

### 🚀 Features

- *(resolution)* Update resolution to match latest
- *(ci)* Update go mod

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.3.6
- *(release)* Update changelog for v0.3.6

### 💼 Other

- *(ci)* Update add code docs
- *(mod)* Pin golang version, ci
- *(mod)* Update go mod toolchain
- Merge release/v0.3.7 into main
## [0.3.6] - 2026-06-14

### 🚀 Features

- *(ci)* Add docs,. type issue templates,. update pr template to domain specific

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.3.5
- *(release)* Update changelog for v0.3.5

### 💼 Other

- Merge release/v0.3.6 into main
## [0.3.5] - 2026-06-14

### 🚀 Features

- *(rebase)* Init rebase for v0.3.5
- *(rebase)* Init rebase for v0.3.5, update spelling filename, ci pinned version test only with for now, TODO, support multiple images with differnt golang versions,

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.6

### 💼 Other

- Merge release/v0.3.5 into main
## [0.2.6] - 2026-06-14

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.4
- Sync develop with main after release/v0.3.4

### 💼 Other

- *(docs)* Add roadmap stubs
## [0.3.4] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.3.3
- *(release)* Update changelog for v0.3.3

### 💼 Other

- Merge release/v0.3.4 into main
## [0.3.3] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.2
- Sync develop with main after release/v0.3.2

### 💼 Other

- *(ci)* Format fight on display
- Merge release/v0.3.3 into main
## [0.3.2] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.1
- *(release)* Update changelog for v0.3.1
- Sync develop with main after release/v0.3.1

### 💼 Other

- Merge release/v0.3.2 into main
## [0.3.1] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.3.0
- Sync develop with main after release/v0.3.0

### 💼 Other

- Merge release/v0.3.1 into main
## [0.3.0] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.9
- Sync develop with main after release/v0.2.9

### 💼 Other

- Merge release/v0.3.0 into main
## [0.2.9] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.8
- Sync develop with main after release/v0.2.8

### 💼 Other

- Merge release/v0.2.9 into main
## [0.2.8] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.2.7
- *(release)* Update changelog for v0.2.7

### 💼 Other

- *(ci)* Create release minor
- *(ci)* Update to 1.25.8 as per mod
- Merge release/v0.2.8 into main
## [0.2.7] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.2.5
- *(release)* Update changelog for v0.2.5
- Sync develop with main after release/v0.2.6
- *(release)* Update changelog for v0.2.6

### 💼 Other

- *(cache)* # - cache/provider - housekeeping, sanitize
- Merge release/v0.2.6 into main
- *(ci)* Update workflows, include summary always
- Merge release/v0.2.7 into main
## [0.2.5] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- Sync develop with main after release/v0.2.4
- *(release)* Update changelog for v0.2.4

### 💼 Other

- *(cache)* # cache add published
- Merge release/v0.2.5 into main
## [0.2.4] - 2026-06-11

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.3

### 💼 Other

- *(cache)* Realign, stub as factory
- *(cache)* Realign, stub as factory
- *(cache)* Realign, stub as factory
- Merge release/v0.2.4 into main
## [0.2.3] - 2026-06-11

### 🚀 Features

- *(cache)* Add stubs for cache layer
- *(cache)* Memcached at core
- *(cache)* Enabled across
- *(cache)* Enabled across

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.2
## [0.2.2] - 2026-06-10

### 🚀 Features

- *(environments)* Rebase

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.1

### 💼 Other

- *(housekeeping)* License and package to stubs
- Merge release/v0.2.2 into main
## [0.2.1] - 2026-04-17

### 🚀 Features

- *(gov)* Add license oos to all files

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.2.0

### 💼 Other

- *(docs)* Readme
- *(workflows)* Add for release managment
- *(docs)* Remove license-headers
## [0.2.0] - 2026-04-05

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.9
## [0.1.9] - 2026-03-22

### 🎨 Styling

- Auto-format and tidy [skip ci]
- Auto-format and tidy [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.8

### 💼 Other

- *(v0.1.8)* Merge release/v0.1.8 to develop
- *(staickcheck)* , update static check, add config, add ptr as required, staticheck through
- *(ci)* Resolve staticcheck lint errors and update CI pipeline
## [0.1.8] - 2026-03-22

### 🚀 Features

- *(deployment)* Update to latest

### 🎨 Styling

- Auto-format and tidy [skip ci]

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.7
- *(release)* Update changelog for v0.1.7

### 💼 Other

- *(staic)* Static checks fixes
- *(staic)* Static checks fixes, auto format these files, why won't ci do?,
- *(workflows)* Update ci workflow, auto commit gofmt -l
- *(staic)* Static checks fixes, client apply deprecated
- *(staic)* Static checks fixes, client apply deprecated
- *(staic)* Static checks fixes, client apply deprecated
- *(workflows)* Update ci workflow, auto commit gofmt -l
- *(v0.1.8)* Merge release/v0.1.8 to develop
## [0.1.7] - 2026-03-22

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.6

### 💼 Other

- *(actions)* , update actions, runs-on self-hosted
- *(staic)* Static checks fixes
## [0.1.6] - 2026-03-07

### 🐛 Bug Fixes

- *(core/events)* Add compatibility for new Kubernetes structured event recorder
- *(core/events)* Add compatibility for new Kubernetes structured event recorder

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.5
## [0.1.5] - 2026-03-07

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.4
## [0.1.4] - 2026-03-07

### 🐛 Bug Fixes

- *(core/events)* Add compatibility for new Kubernetes structured event recorder

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.3
## [0.1.3] - 2026-03-07

### 🚀 Features

- *(update)* Update pk deployment, events core normal

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.2

### 💼 Other

- *(eventing)* Fix eventing core to use latest GetRecorder on call in controller
## [0.1.2] - 2026-03-07

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.1
## [0.1.1] - 2026-03-02

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.1.0
## [0.1.0] - 2026-03-02

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.0.9
## [0.0.9] - 2026-03-01

### 🚀 Features

- *(controller)* Enforce thin-controller architecture and clarify engine delegation, update utils

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.0.8
## [0.0.8] - 2026-03-01

### ⚙️ Miscellaneous Tasks

- *(release)* Update changelog for v0.0.7
## [0.0.1] - 2026-03-01
