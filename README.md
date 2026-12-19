<p align="center">
  <img src="docs/assets/logo.png" alt="BlanketOps Environments — Deterministic Software Delivery" width="200">
</p>

<h1 align="center">BlanketOps Environments</h1>

<p align="center">
  <b>Declare the environment. Let it own itself.</b><br>
  A deterministic software delivery engine for Kubernetes.
</p>

<p align="center">
  <a href="https://github.com/blanketops/environments/releases"><img alt="Release" src="https://img.shields.io/github/v/release/blanketops/environments"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-green"></a>
  <a href="https://blanketops-environments.netlify.app"><img alt="Docs" src="https://img.shields.io/badge/docs-blanketops--environments-informational"></a>
  <a href=".github/CODE_OF_CONDUCT.md"><img alt="Code of Conduct" src="https://img.shields.io/badge/CNCF-Code%20of%20Conduct-lightgrey"></a>
</p>

<p align="center">
  <a href="#quick-start">Quick start</a> ·
  <a href="#install-the-cli">Install the CLI</a> ·
  <a href="#the-environment-as-observer">The Environment as observer</a> ·
  <a href="https://blanketops-environments.netlify.app">Docs</a> ·
  <a href="#community">Community</a>
</p>

---

## What it is

BlanketOps Environments turns structured Kubernetes Custom Resources into stable, governed delivery. You declare what an environment is made of. It builds it, deploys it, routes to it, secures it, and keeps it that way.

There is no pipeline to babysit and no central orchestrator to fail. Every resource owns one concern and reconciles toward your declared intent, on its own.

> **There is no center.** Each primitive is self-sufficient. They compose through narrow, explicit boundaries, never through shared internals.

## Why it exists

Kubernetes delivery is fragile by default. CI doesn't know about deployments, ingress doesn't know about certs, and runners don't know about environments. The result is implicit state, hidden coupling, and entropy that compounds with every release.

BlanketOps Environments replaces that with typed domain primitives:

| | |
|---|---|
| **Deterministic** | The same intent always produces the same outcome. |
| **Observable** | Every phase is a typed condition, not a log line. |
| **Governed** | Domain boundaries are enforced structurally, not by convention. |
| **Composable** | Primitives chain together without tight coupling. |
| **Self-healing** | Each primitive reconciles its own concern. Break infrastructure underneath and the responsible controller converges it back. The Environment observes; the primitives act. |

```bash
# 1. Install the CLI (Linux amd64; other platforms: see the CLI repo)
curl -LO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static
chmod +x bops-env-static && sudo mv bops-env-static /usr/local/bin/bops-env
```

## Quick start

Go from an empty cluster to a running environment in a few minutes.

**You'll need:** `kubectl`, a Kubernetes cluster (a local [kind](https://kind.sigs.k8s.io) cluster is fine), and a GitHub account if you want to try the source and build flow.

### 1. Install the CLI

See [Install the CLI](#install-the-cli) below.

### 2. Bootstrap the cluster

```bash
# Optional: create a local kind cluster if you don't have one
bops-env cluster up

# Install the platform stack Environments delegates to
bops-env dependencies install

# Install the Environments operator (CRDs, RBAC, controller-manager)
bops-env install
```

The dependency stack, in install order: Carvel kapp, Argo Events, Tekton Pipelines and Dashboard, Shipwright Build, Crossplane with the upjet-github provider CRDs, External Secrets, the Shipwright cluster build strategies (Buildpacks, Kaniko, Buildah), Flux, Knative Serving, and Kourier. Re-running any step is safe; `bops-env dependencies status` shows what's already in place.

### 3. Declare an environment

```bash
kubectl apply -k examples/quickstart/
```

The [examples/](examples/) tree ships in this repo: `quickstart/` runs one workload from a public image with no credentials; `builds/` and `git-to-deploy/` cover the source-to-deploy flow against real git and registry credentials.

### 4. Watch it converge

```bash
kubectl get environments -w
```

An Environment is the root of the delivery chain, and it's inert on its own. It stays **Pending** until every child resource you declared exists, then moves to **Ready**. If required secrets are missing, it tells you so in its status instead of failing silently.

That's the model. You declare it, and it converges.

## Install the CLI

`bops-env` is the BlanketOps Environments CLI. It installs and manages Environments on a cluster. It's a single Go binary.

**Linux (prebuilt binaries)**

```bash
# amd64 (static build — arm64: use bops-env-static-arm64)
curl -fsSLO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static

chmod +x bops-env-static
sudo mv bops-env-static /usr/local/bin/bops-env
```

Release binaries are signed — each asset on the [releases page](https://github.com/blanketops/environments-cli/releases) ships with a `.sig` alongside it. There is no prebuilt Windows or macOS binary yet; build from source below.

**Verify**

```bash
bops-env version
```

**From source**

```bash
git clone https://github.com/blanketops/environments-cli
cd environments-cli
mage build
```

| Command | What it does |
|---------|--------------|
| `bops-env install` / `uninstall` | Install or remove the Environments operator (CRDs, RBAC, controller-manager) |
| `bops-env dependencies install [name]` | Install the platform stack, or one named dependency |
| `bops-env dependencies status [name]` | Show install status for all dependencies, or one |
| `bops-env cluster up/down/status [name]` | Manage a local kind cluster |
| `bops-env secrets bootstrap/push/verify <provider>` | Bootstrap BlanketOps Environments secrets into a secret store (aws, azure, gcp, vault) |
| `bops-env self install` | Fetch and install the latest bops-env binary |
| `bops-env version` | Print the CLI version |
| `bops-env` (no args) | List all commands; every subcommand takes `--help` |

---

## The Environment as observer

An Environment CR does not own or manage its children. It watches them and aggregates their state into its own status. That distinction matters.

```bash
# 1. Get an environment to Ready
kubectl get environments

# 2. Delete a child resource
kubectl delete <child-kind> <child-name>

# 3. Watch the Environment reflect it
kubectl get environments -w
```

The Environment moves back to Pending because a child it was watching is now missing. It does **not** recreate the child. Each primitive — ServiceUnit, Deployment, GitRepository, and so on — is managed by its own controller. If that controller reconciles on a deletion event, it brings the resource back. If it doesn't, the resource stays gone until you re-apply it.

The Environment is the view. The primitives are the work.

---

## How it works

```mermaid
flowchart LR
    A[SDK / YAML / Events] --> B[(Custom Resources)]
    B --> C[Controller<br/>observes changes]
    C --> D[Resolver<br/>normalizes and validates intent]
    D --> E[Engine<br/>executes deterministically]
    E --> F[Status<br/>reconciled back into the resource]
    F --> B
```

Every input, whether from SDKs, YAML, or event systems, is normalized into Custom Resources. From there:

1. Controllers observe state changes.
2. The resolver (this repository) normalizes and validates intent.
3. The engine executes deterministically.
4. Status is written back into the resource.

The result is consistent behaviour across every client and no hidden side effects.

### The primitives

| Primitive | Responsibility | Docs |
|-----------|----------------|------|
| **Environment** | Root of the delivery chain; identity and composition boundary; ClusterSecretStore authority | [docs](https://blanketops-environments.netlify.app/docs/concepts/environment/) |
| **GitRepository** | Source binding; commit SHA resolution | [docs](https://blanketops-environments.netlify.app/docs/concepts/gitrepository/) |
| **GitHubEvent** | Webhook-driven trigger pipeline | [docs](https://blanketops-environments.netlify.app/docs/concepts/githubevent/) |
| **Build** | Image build lifecycle; BuildRun orchestration | [docs](https://blanketops-environments.netlify.app/docs/concepts/build/) |
| **ServiceUnit** | Single workload declaration (image, port, size) | [docs](https://blanketops-environments.netlify.app/docs/concepts/serviceunit/) |
| **Deployment** | Workload rollout; ServiceUnit lifecycle | [docs](https://blanketops-environments.netlify.app/docs/concepts/deployment/) |
| **Package** | Point-in-time snapshot of the environment, written to your state repo | [docs](https://blanketops-environments.netlify.app/docs/concepts/package/) |
| **Route** | Workload-to-host binding; runtime materialisation | [docs](https://blanketops-environments.netlify.app/docs/concepts/route/) |
| **Domain** | TLS chain ownership; cert-manager and Knative bridge | [docs](https://blanketops-environments.netlify.app/docs/concepts/domain/) |

BlanketOps Environments doesn't reinvent the tools underneath. It delegates to **Crossplane** for infrastructure, **Shipwright** for builds, **Knative and Kourier** for serving, **Flux** for GitOps, **Argo Events** for webhooks, **External Secrets** for secret stores, **Tekton** for pipelines, and **Carvel kapp** for application deployment. Only the reconciliation layer is ours.

---

## Design principles

- **Deterministic resolution.** The same spec always produces the same resolved struct.
- **One concern per resource.** Every CR owns exactly one thing. Nothing bleeds.
- **Typed state transitions.** Every phase is typed and every condition is owned.
- **Domain apart from infrastructure.** Resolution is pure Go, and providers are Kubernetes.
- **Convention over coordination.** `ksvc name == ServiceUnit name` removes cross-domain status reads.
- **Cache as the fast path.** A field-level, generation-scoped cache removes redundant API server reads on the hot path.
- **No hidden side effects.** Provider dispatch is idempotent, with `CreateOrUpdate` throughout.
- **Each primitive is self-sufficient.** The Environment aggregates child state; it does not create or recreate children. Every child CR is owned by its own controller.

---

## Stability and roadmap

BlanketOps Environments follows [Semantic Versioning](https://semver.org). **v1 is a stable public contract** for the resources listed below.

| | |
|---|---|
| **Current version** | `v1.5.0` |
| **API status** | Stable. Breaking changes now require a major version. |
| **Intended use** | Integration with BlanketOps Environments controllers |

| Area | Status |
|------|--------|
| Environment, GitRepository, GitHubEvent, Build, ServiceUnit, Package | Stable in v1 |
| Deployment, Route, Domain | Stable in v1 |

See the [Roadmap](https://blanketops-environments.netlify.app/docs/Roadmap) for what has shipped and what's next.

---

## Documentation

Full documentation: **[blanketops-environments.netlify.app](https://blanketops-environments.netlify.app)**

| Reference | Link |
|-----------|------|
| CRD definitions (Build API) | [docs](https://blanketops-environments.netlify.app/docs/api/environments/build/) |
| API overview and state transitions | [docs](https://blanketops-environments.netlify.app/docs/api/overview/) |
| Delivery lifecycle (state machine model) | [docs](https://blanketops-environments.netlify.app/docs/model/state-machine/) |

---

BlanketOps Environments is developed in the open, but is not accepting external contributions yet — pull requests will be closed without review for now. Good first steps: try the quick start, open an issue for anything that surprised you, or add your organization to [ADOPTERS.md](ADOPTERS.md).

| | |
|---|---|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Report issues, set up a dev environment — pull requests are not accepted yet |
| [DEVELOPING.md](docs/DEVELOPING.md) | How the repositories relate, the patterns the code follows, how to add or change a resource type |
| [CODE_OF_CONDUCT.md](.github/CODE_OF_CONDUCT.md) | The CNCF Code of Conduct, which applies in all project spaces |
| [CODEBASES.md](CODEBASES.md) | The repositories that make up the project and what each is for |
| [GOVERNANCE.md](GOVERNANCE.md) | How decisions are made and how the project relates to BlanketOps Environments' commercial products |
| [MAINTAINERS.md](MAINTAINERS.md) | Who maintains the project |
| [ADOPTERS.md](ADOPTERS.md) | Who uses it |
| [SECURITY.md](SECURITY.md) | Supported versions and how to report a vulnerability privately |

[Contributing](CONTRIBUTING.md) · [Code of Conduct](.github/CODE_OF_CONDUCT.md) · [Governance](GOVERNANCE.md) · [Maintainers](MAINTAINERS.md) · [Codebases](CODEBASES.md) · [Adopters](ADOPTERS.md) · [Security](SECURITY.md)

## License

Apache License 2.0. See [LICENSE](LICENSE).
