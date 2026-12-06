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
  <a href="https://blanketops-environments.netlify.app"><img alt="Docs" src="https://img.shields.io/badge/docs-blanketops--environments-informational"></a>
</p>

<p align="center">
  <a href="#getting-started">Getting started</a> ·
  <a href="#install-the-cli">Install the CLI</a> ·
  <a href="#how-the-install-fits-together">How the install fits together</a> ·
  <a href="https://blanketops-environments.netlify.app">Docs</a> ·
  <a href="#community">Community</a>
</p>

---

## What it is

BlanketOps Environments is the core resolution engine behind the BlanketOps platform. It turns structured Kubernetes Custom Resources into stable, governed delivery: it builds, deploys, routes, secures, and keeps your environment exactly as you declared it.

There is no pipeline to babysit and no central orchestrator to fail. Every resource owns one concern and reconciles toward your declared intent on its own.

> **There is no center.** Each primitive is self-sufficient. They compose through narrow, explicit boundaries, never through shared internals.

| | |
|---|---|
| **Deterministic** | The same intent always produces the same outcome. |
| **Observable** | Every phase is a typed condition, not a log line. |
| **Governed** | Domain boundaries are enforced structurally, not by convention. |
| **Composable** | Primitives chain together without tight coupling. |
| **Self-healing** | Break it and it reconverges to what you declared. The cluster is the truth. |

---

## Getting started

Go from an empty cluster to a running Environment with the `bops-env` CLI.

**You'll need:** access to a Kubernetes cluster (a local one is fine) and a kubeconfig pointing at it. The CLI talks to the Kubernetes API directly, so `kubectl` is only needed to inspect results.

### 1. Install the CLI

```bash
# Linux amd64
curl -LO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static
chmod +x bops-env-static
sudo mv bops-env-static /usr/local/bin/bops-env

bops-env version
```

Other platforms and verification are covered in [Install the CLI](#install-the-cli).

### 2. Install the platform stack

```bash
bops-env dependencies install
```

BlanketOps Environments delegates to proven cloud-native tools instead of reinventing them. This one command installs them in dependency order:

| Tool | Used for |
|------|----------|
| Crossplane + GitHub provider | Infrastructure and GitHub resources |
| External Secrets | Secret stores (AWS, Azure, GCP, Vault) |
| Tekton + Shipwright | Image builds, with Kaniko, Buildah and Buildpacks strategies |
| Knative Serving + Kourier | Serving and routing |
| Flux | GitOps reconciliation |
| Argo Events | Webhook-driven triggers |
| Carvel kapp | Packaging |

### 3. Install the Environments operator

```bash
bops-env install
```

This applies the latest `install.yaml` published by [`environments-install`](https://github.com/blanketops/environments-install): the CRDs, RBAC and the controller. Prefer to apply it yourself? See [How the install fits together](#how-the-install-fits-together).

### 4. Bootstrap your secrets

Environments reads Git SSH keys, registry auth and GitHub tokens from an external secret store. Seed the one you use:

```bash
# preview first, no changes made
bops-env secrets bootstrap aws us-east-1 --dry-run

bops-env secrets bootstrap aws us-east-1
```

Providers: `aws`, `azure`, `gcp`, `vault`. Verify with `bops-env secrets verify <provider> ...`. Values come from environment variables or your `~/.ssh` keys; see the [CLI reference](#cli-reference).

### 5. Declare an environment and watch it converge

```bash
kubectl apply -f examples/quickstart/
kubectl get environments -w
```

<!-- TODO: confirm examples/quickstart/ ships in this repo, or link to config/samples in environments-install. -->

An Environment is the root of the delivery chain and is inert on its own. It stays **Pending** until every child resource you declared exists, then becomes **Ready**. If required secrets are missing, its status says so instead of failing silently.

Break something and watch it heal:

```bash
kubectl delete <child-kind> <child-name>
kubectl get environments -w   # Pending, then Ready again, with no action from you
```

<!-- TODO: replace with a short recording at docs/assets/reconverge.gif. -->

---

## Install the CLI

`bops-env` is a single self-contained binary. It embeds the manifests and bootstrap scripts it needs, so it works on minimal systems, in CI, and in air-gapped setups.

**Linux**

```bash
# amd64
curl -LO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static
chmod +x bops-env-static
sudo mv bops-env-static /usr/local/bin/bops-env

# arm64
curl -LO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static-arm64
chmod +x bops-env-static-arm64
sudo mv bops-env-static-arm64 /usr/local/bin/bops-env
```

**macOS and from source**

```bash
git clone https://github.com/blanketops/environments-cli.git
cd environments-cli
mage install   # builds and installs to ~/.local/bin
```

**Verify a download.** Every release is signed with `cosign` (keyless) and carries SLSA provenance:

```bash
curl -LO https://github.com/blanketops/environments-cli/releases/latest/download/bops-env-static.sig
cosign verify-blob --certificate-identity-regexp ".*" \
  --signature bops-env-static.sig bops-env-static
gh attest verify bops-env-static --owner blanketops
```

### CLI reference

| Command | What it does |
|---------|--------------|
| `bops-env version` | Print the installed CLI version |
| `bops-env dependencies install` | Install the platform stack, in dependency order |
| `bops-env dependencies uninstall <name>` | Remove a dependency |
| `bops-env install` | Install the Environments operator from the latest release |
| `bops-env uninstall` | Remove the operator |
| `bops-env secrets bootstrap <provider> [args]` | Seed the canonical secret set into a store (`--dry-run`, `-y`) |
| `bops-env secrets verify <provider> [args]` | List the BlanketOps secrets that exist in a store |
| `bops-env cluster up / down / status [name]` | Cluster management |
| `bops-env self install` | Update the CLI binary |
| `bops-env self uninstall` | Remove the CLI binary |

**Secrets bootstrap providers**

| Provider | Arguments | Example |
|----------|-----------|---------|
| `aws` | `<region> [path-prefix]` | `bops-env secrets bootstrap aws us-east-1` |
| `azure` | `<vault-url>` | `bops-env secrets bootstrap azure https://myvault.vault.azure.net` |
| `gcp` | `<project-id>` | `bops-env secrets bootstrap gcp my-project` |
| `vault` | `<addr> <token> [mount]` | `bops-env secrets bootstrap vault http://vault:8200 <token> secret` |

Secret values are read from the environment, falling back to your SSH keys: `BOPS_SSH_PRIVATE_KEY_FILE`, `BOPS_SSH_PUBLIC_KEY_FILE`, `BOPS_REGISTRY_CONFIG` (or `BOPS_GHCR_USER` + `BOPS_GHCR_TOKEN`), `BOPS_GITHUB_WEBHOOK_SECRET`, `BOPS_GITHUB_API_TOKEN`, `BOPS_CROSSPLANE_GITHUB_TOKEN`. Anything left as a placeholder is skipped, so a dry run never overwrites real values.

---

## How the install fits together

Installing is split across three repositories so each piece can be released and pinned independently.

```mermaid
flowchart LR
    A[environments-install<br/>make build-installer] --> B[dist/install.yaml<br/>CRDs + RBAC + controller]
    B -->|published with each release| C[GitHub release asset]
    C --> D[bops-env install]
    C --> E[kubectl apply / GitOps]
    F[environments-cli] --> D
    F --> G[bops-env dependencies install]
```

| Repository | Role |
|------------|------|
| [`environments`](https://github.com/blanketops/environments) (this repo) | The engine: domain logic, resolution and reconciliation |
| [`environments-install`](https://github.com/blanketops/environments-install) | Declarative install manifests. Renders a single `dist/install.yaml` with the CRDs, RBAC and controller-manager. No code is built there; releases are pure manifest updates that pin CRD versions and controller image tags |
| [`environments-cli`](https://github.com/blanketops/environments-cli) | The `bops-env` binary, which installs the platform stack and applies the latest `install.yaml` |

**Don't want the CLI?** Apply the same bundle directly. This suits GitOps, air-gapped clusters and release pinning:

```bash
# latest
kubectl apply -f https://github.com/blanketops/environments-install/releases/latest/download/install.yaml

# or pin a version
kubectl apply -f https://github.com/blanketops/environments-install/releases/download/<version>/install.yaml
```

**Render it yourself** from `environments-install`. This needs `kubectl` only, since kustomize is fetched locally and no Go toolchain is required:

```bash
git clone https://github.com/blanketops/environments-install
cd environments-install
make build-installer   # writes dist/install.yaml
make deploy            # or apply it straight to your cluster
make validate          # server-side dry run first
```

The CLI and the operator are versioned independently, so upgrading the operator doesn't touch the `bops-env` binary and vice versa.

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

Every input, whether from SDKs, YAML or event systems, is normalized into Custom Resources. Controllers observe changes, the resolver (this repository) normalizes and validates intent, the engine executes deterministically, and status is reconciled back into the resource. The result is consistent behaviour across clients with no hidden side effects.

### The primitives

| Primitive | Responsibility | Docs |
|-----------|----------------|------|
| **Environment** | Root of the delivery chain; identity and composition boundary; ClusterSecretStore authority | [docs](https://blanketops-environments.netlify.app/docs/concepts/environment/) |
| **GitRepository** | Source binding; commit SHA resolution | [docs](https://blanketops-environments.netlify.app/docs/concepts/gitrepository/) |
| **GitHubEvent** | Webhook-driven trigger pipeline | [docs](https://blanketops-environments.netlify.app/docs/concepts/githubevent/) |
| **Build** | Image build lifecycle; BuildRun orchestration | [docs](https://blanketops-environments.netlify.app/docs/concepts/build/) |
| **ServiceUnit** | Single workload declaration (image, port, size) | [docs](https://blanketops-environments.netlify.app/docs/concepts/serviceunit/) |
| **Deployment** | Workload rollout; ServiceUnit lifecycle | [docs](https://blanketops-environments.netlify.app/docs/concepts/deployment/) |
| **Package** | Artifact promotion and supply chain attestation | [docs](https://blanketops-environments.netlify.app/docs/concepts/package/) |
| **Route** | Workload-to-host binding; runtime materialisation | [docs](https://blanketops-environments.netlify.app/docs/concepts/route/) |
| **Domain** | TLS chain ownership; cert-manager and Knative bridge | [docs](https://blanketops-environments.netlify.app/docs/concepts/domain/) |

---

## Design principles

- **Deterministic resolution.** The same spec always produces the same resolved struct.
- **One concern per resource.** Every CR owns exactly one thing. Nothing bleeds.
- **Typed state transitions.** Every phase is typed and every condition is owned.
- **Domain apart from infrastructure.** Resolution is pure Go, and providers are Kubernetes.
- **Convention over coordination.** `ksvc name == ServiceUnit name` removes cross-domain status reads.
- **Cache as the fast path.** A field-level, generation-scoped cache removes redundant API server reads on the hot path.
- **No hidden side effects.** Provider dispatch is idempotent, with `CreateOrUpdate` throughout.

---

## Stability

BlanketOps follows [Semantic Versioning](https://semver.org). `v1.0.0` is a stable public contract.

| | |
|---|---|
| **Current version** | `v1.0.0` |
| **API status** | Stable. Breaking changes now require a major version. |
| **Intended use** | Integration with BlanketOps Environments controllers |

<!-- TODO: confirm per-resource status at 1.0 (Deployment is planned for v2.0.0; Route/Domain?). -->

See the [Roadmap](https://blanketops-environments.netlify.app/docs/Roadmap) for what has shipped and what is planned.

---

## Documentation

Full documentation: **[blanketops-environments.netlify.app](https://blanketops-environments.netlify.app)**

| Reference | Link |
|-----------|------|
| CRD definitions (Build API) | [docs](https://blanketops-environments.netlify.app/docs/api/environments/build/) |
| API overview and state transitions | [docs](https://blanketops-environments.netlify.app/docs/api/overview/) |
| Delivery lifecycle (state machine model) | [docs](https://blanketops-environments.netlify.app/docs/model/state-machine/) |

---

## Community

BlanketOps Environments is developed in the open, and contributions are welcome.

| | |
|---|---|
| [CONTRIBUTING.md](CONTRIBUTING.md) | Report issues, set up a development environment, open pull requests |
| [DEVELOPING.md](docs/DEVELOPING.md) | How the repositories relate, the patterns the code follows, how to add or change a resource type |
| [CODE_OF_CONDUCT.md](.github/CODE_OF_CONDUCT.md) | The CNCF Code of Conduct, which applies in all project spaces |
| [CODEBASES.md](CODEBASES.md) | The repositories that make up the project and what each is for |
| [GOVERNANCE.md](GOVERNANCE.md) | How decisions are made and how the project relates to BlanketOps' commercial products |
| [MAINTAINERS.md](MAINTAINERS.md) | Who maintains the project |
| [ADOPTERS.md](ADOPTERS.md) | Who uses it. Add your organization |
| [SECURITY.md](SECURITY.md) | Supported versions and how to report a vulnerability privately |

---

## License

Apache License 2.0. See [LICENSE](LICENSE).
