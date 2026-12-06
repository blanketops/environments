<p align="center">
  <img src="docs/assets/logo.png" alt="BlanketOps — Deterministic Software Delivery" width="200">
</p>

<h1 align="center">BlanketOps Environments</h1>

<p align="center">
  <b>Declare the environment. Let it own itself.</b><br>
  A deterministic software delivery engine for Kubernetes.
</p>

<p align="center">
  <a href="https://github.com/blanketops/environments/releases"><img alt="Release" src="https://img.shields.io/badge/release-v1.0.0-blue"></a>
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-green"></a>
  <a href="https://blanketops-environments.netlify.app"><img alt="Docs" src="https://img.shields.io/badge/docs-read-informational"></a>
</p>

---

## What it is

BlanketOps Environments turns Kubernetes Custom Resources into stable, governed delivery. You declare what an environment is made of. It builds, deploys, routes and secures it, and keeps it that way.

There is no pipeline to babysit and no central orchestrator. Every resource owns one concern and reconciles toward your declared intent on its own. **There is no center.**

- **Deterministic:** the same intent always produces the same outcome.
- **Observable:** every phase is a typed condition, not a log line.
- **Self-healing:** break it and it reconverges to what you declared.

---

## Getting started

You need a Kubernetes cluster and a kubeconfig pointing at it.

```bash
# 1. Install the CLI (Linux amd64; other platforms: see the CLI repo)
curl -LO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static
chmod +x bops-env-static && sudo mv bops-env-static /usr/local/bin/bops-env

# 2. Install the platform stack (Crossplane, External Secrets, Shipwright,
#    Knative, Flux, Argo Events, ...) in dependency order
bops-env dependencies install

# 3. Install the Environments operator (CRDs, RBAC, controller)
bops-env install

# 4. Seed your secret store (preview first)
bops-env secrets bootstrap aws us-east-1 --dry-run

# 5. Declare an environment and watch it converge
kubectl apply -f examples/quickstart/
kubectl get environments -w
```

<!-- TODO: confirm examples/quickstart/ exists here, or link to config/samples in environments-install. -->

An Environment stays **Pending** until every child resource you declared exists, then becomes **Ready**. Missing secrets show up in its status. Delete a child and watch it heal.

Full CLI usage, platforms and signature verification: [`environments-cli`](https://github.com/blanketops/environments-cli).

### How the install fits together

| Repository | Role |
|------------|------|
| [`environments`](https://github.com/blanketops/environments) | This repo: the engine |
| [`environments-install`](https://github.com/blanketops/environments-install) | Builds `dist/install.yaml` (CRDs, RBAC, controller) and publishes it with each release |
| [`environments-cli`](https://github.com/blanketops/environments-cli) | `bops-env`: installs the stack, then applies the latest `install.yaml` |

Skip the CLI for GitOps or air-gapped clusters and apply the same bundle directly:

```bash
kubectl apply -f https://github.com/blanketops/environments-install/releases/latest/download/install.yaml
```

---

## The primitives

| Primitive | Responsibility |
|-----------|---------------|
| [Environment](https://blanketops-environments.netlify.app/docs/concepts/environment/) | Root of the delivery chain; composition boundary; secret store authority |
| [GitRepository](https://blanketops-environments.netlify.app/docs/concepts/gitrepository/) | Source binding; commit SHA resolution |
| [GitHubEvent](https://blanketops-environments.netlify.app/docs/concepts/githubevent/) | Webhook-driven triggers |
| [Build](https://blanketops-environments.netlify.app/docs/concepts/build/) | Image build lifecycle |
| [ServiceUnit](https://blanketops-environments.netlify.app/docs/concepts/serviceunit/) | Single workload declaration |
| [Deployment](https://blanketops-environments.netlify.app/docs/concepts/deployment/) | Workload rollout |
| [Package](https://blanketops-environments.netlify.app/docs/concepts/package/) | Environment snapshot and promotion |
| [Route](https://blanketops-environments.netlify.app/docs/concepts/route/) | Workload-to-host binding |
| [Domain](https://blanketops-environments.netlify.app/docs/concepts/domain/) | TLS chain ownership |

---

## Architecture

Every resource is defined once, as a versioned protobuf contract. Kubernetes stores it in an opaque envelope, this repository resolves it into typed intent and acts on it, and the controller runs that logic.

```mermaid
flowchart LR
    C["environments-contract<br/>protobuf contracts"] --> A["environments-api<br/>CRD types"]
    A --> E["environments (this repo)<br/>resolution, domain logic,<br/>providers, engine"]
    R["environments-controller<br/>reconcilers"] -->|"Command"| E
    E -->|"materializes"| K[("Kubernetes")]
    K -->|"watch"| R
```

The Environment is an inert aggregate. Its children reconcile independently and the Environment maps them to itself, so creation order never matters and nothing sits at the center.

Read the full write-ups, with sequence diagrams and verified notes on the code:

- [01 · Type system and contract boundary](docs/architecture/01-type-system-and-contract-boundary.md)
- [02 · The CQRS delegated domain engine](docs/architecture/02-engine-and-repo-boundary.md)

The delivery lifecycle state machine is in the [docs site](https://blanketops-environments.netlify.app/docs/model/state-machine/).

---

## Developing

Contributions are welcome. [DEVELOPING.md](docs/DEVELOPING.md) covers how the repositories relate, the patterns the code follows, and how to add or change a resource type. [CODEBASES.md](CODEBASES.md) maps what each repository is for.

This repository is a Go library with no `cmd/` and no manager. The running controller lives in `environments-controller`.

```bash
git clone https://github.com/blanketops/environments
cd environments
go build ./... && go vet ./...
go test ./...
```

Start with [CONTRIBUTING.md](CONTRIBUTING.md) for issues, branches, sign-off and review.

---

## Stability

`v1.0.0` is a stable public contract under [Semantic Versioning](https://semver.org). See the [Roadmap](https://blanketops-environments.netlify.app/docs/Roadmap) for what's next.

<!-- TODO: confirm per-resource status at 1.0 (Deployment planned for v2.0.0; Route/Domain?). -->

---

## Docs and community

**[Documentation](https://blanketops-environments.netlify.app)** · [API overview](https://blanketops-environments.netlify.app/docs/api/overview/) · [State machine](https://blanketops-environments.netlify.app/docs/model/state-machine/)

[Contributing](CONTRIBUTING.md) · [Code of Conduct](.github/CODE_OF_CONDUCT.md) · [Governance](GOVERNANCE.md) · [Maintainers](MAINTAINERS.md) · [Codebases](CODEBASES.md) · [Adopters](ADOPTERS.md) · [Security](SECURITY.md)

## License

Apache License 2.0. See [LICENSE](LICENSE).
