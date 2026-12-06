# Architecture 01: Type System & Contract Boundary

> Phase 1 of the BlanketOps Environments architecture series.
>
> Describes the latest codebase, verified against source on 2026-12-06:
> `environments` v1.0.0 (`main` `1dd3e12`), `environments-api` v0.4.6,
> `environments-contract` v0.7.2, and `environments-controller` `d9162b4`.
> Where a README disagrees with the code, the code wins.
>
> One version note matters for everything below: the controller has not yet
> moved to the v1.0.0 engine. It still requires `environments v0.9.6`,
> `environments-api v0.4.4` and `environments-contract v0.6.9` (indirect).
> Statements about "the engine" describe v1.0.0; statements about "the
> controller" describe what it does today.

## Summary

BlanketOps Environments does not model its own resources as Kubernetes API types.
Kubernetes is one materialization target among several. The actual source
of truth for what a resource *means* — a Route, a Build, a Domain — is a
versioned protobuf contract. Everything else in the stack exists to carry
that contract somewhere and eventually act on it.

Four layers carry the contract, in four repos. Other repositories in the
family (install, cli, server, tests, docs, bots) sit around these layers and
are described in `DEVELOPING.md`; they are out of scope here.

```mermaid
flowchart TB
    C["environments-contract\nprotobuf · v1alpha1 → v1beta1 → v1\ncanonical meaning"]
    A["environments-api\nCRD Go types\nSpec.Contract = runtime.RawExtension\nopaque envelope to Kubernetes"]
    E["environments\nresolution/* (contract-typed domain logic)\npkg/apis/*/api/* (k8s/Knative infra adapters)"]
    K["Kubernetes cluster\nCRD instances stored, never parsed"]
    R["environments-controller\nreconcilers + Domain implementations\nno resolution or provider logic"]

    C -->|"defines the schema\ngo_package import"| A
    A -->|"CR watched, Contract\nbytes deserialized"| E
    E -->|"resolved domain intent\nmaterialized as real objects"| K
    R -->|"watches CRDs, builds Command,\ncalls engine.Execute"| E
    R -.->|"reads/writes"| A

    classDef truth fill:#EEEDFE,stroke:#534AB7,color:#26215C,stroke-width:2px
    classDef envelope fill:#FAEEDA,stroke:#854F0B,color:#412402,stroke-width:2px
    classDef engine fill:#E1F5EE,stroke:#0F6E56,color:#04342C,stroke-width:2px
    classDef k8s fill:#FAECE7,stroke:#993C1D,color:#4A1B0C,stroke-width:1px
    classDef ctrl fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A,stroke-width:1px
    class C truth
    class A envelope
    class E engine
    class K k8s
    class R ctrl
```

## Layer 1 — `environments-contract`: the canonical truth

Protobuf schemas under `blanketops/<group>/<version>/*.proto`. This defines
what each resource *is*, independent of how it is transported or stored.

| Group | Kinds | Versions present |
|---|---|---|
| `environments` | Build, Deployment, Environment, Package, ServiceUnit | `v1alpha1`, `v1beta1`, `v1` |
| `events` | GitHubEvent | `v1alpha1`, `v1beta1`, `v1` |
| `networks` | Route | `v1alpha1`, `v1beta1`, `v1` |
| `networks` | Domain | `v1alpha1` only |
| `sources` | GitRepository (file is named `githubrepository.proto`) | `v1alpha1`, `v1beta1`, `v1` |
| `common` | Shared messages (metadata, build trigger, supply chain, and a per-kind common message) | `v1` |
| `supplychain` | ImageBuild, ImageBuildResult, ImageSignature, SupplyChain, SupplyChainPolicy | `v1alpha1` |

Example, `blanketops/networks/v1alpha1/route.proto`:

```proto
message Route {
  // Standard BlanketOps metadata (name, namespace, labels, ownerRef).
  blanketops.common.v1.Metadata metadata = 1;
  // Desired state declared by the operator.
  RouteSpec spec = 2;
  // Observed state set by the controller. Never manually edited.
  RouteStatus status = 3;
}
```

Versioning is append-only once a version stabilizes (`v1alpha1` →
breaking changes allowed, `v1beta1` → feature-complete, `v1` → stable,
additive-only; see `API_VERSIONING_POLICY.md` in the contract repository).
The contract evolves independently of what Kubernetes or the engine currently
support: the contract carries `v1beta1` and `v1` definitions for most kinds,
while the CRDs in `environments-api` are all `v1alpha1`.

## Layer 2 — `environments-api`: opaque Kubernetes envelope

`environments-api` defines four API groups, `environments`, `events`,
`networks` and `sources`, each at `v1alpha1` only. The CRD Go types do **not**
re-declare the contract's fields. They wrap it. From
`api/networks/v1alpha1/route.go`:

```go
// RouteSpec is a Kubernetes-native envelope around the canonical
// BlanketOps Environments Route contract.
//
// IMPORTANT:
// - Kubernetes does NOT understand the contents of `Contract`
// - Kubernetes does NOT validate the contents of `Contract`
// - Kubernetes ONLY stores and round-trips this field
type RouteSpec struct {
    // +kubebuilder:validation:Required
    // +kubebuilder:pruning:PreserveUnknownFields
    Contract runtime.RawExtension `json:"contract"`
}

type RouteStatus struct {
    // +kubebuilder:pruning:PreserveUnknownFields
    Contract   runtime.RawExtension `json:"contract,omitempty"`
    Conditions []metav1.Condition   `json:"conditions,omitempty"`
}
```

Both `spec.contract` and `status.contract` are opaque. The only structured
field in a CRD is `Status.Conditions []metav1.Condition`, kept purely so
`kubectl` and ecosystem tooling get the condition convention they expect. It
carries no BlanketOps semantics. The CRDs also declare printer columns that
read straight into the opaque contract, for example Route's `Host`, `Path`
and `Phase` come from `.spec.contract.host`, `.spec.contract.path` and
`.status.contract.phase`.

This is the whole point of the envelope: **the API server stores bytes it
never parses.** Schema validation, defaulting, and meaning all live in the
contract and in the engine, not in the CRD's OpenAPI schema.

A live Environment shows the envelope from the outside: `spec.contract` is
a free-form object that `kubectl` round-trips untouched, and the only
structured part of `status` is `conditions` (one `<Kind>.<name>.Ready`
condition per child), plus a `contract` block carrying the phase.

## Layer 3 — `environments`: resolution, then providers

This repo is a library: it has no `cmd/` and no manager. It has two
internally distinct sub-layers that get conflated if you just grep for k8s
imports across the whole module. Alongside them sit supporting packages:
`core/` (the engine framework, see doc 02) and, under `pkg/`, `gitops`,
`intent`, `providerconfig`, `runtime`, `secrets`, `serviceaccounts` and
`utils`.

```mermaid
flowchart LR
    subgraph IN["Input"]
        CR["CR from cluster\nSpec.Contract (opaque bytes)"]
    end
    subgraph RES["3a. resolution/* — contract-typed"]
        DEC["deserialize Contract"]
        DOM["typed domain structs\n(pure Go, no k8s imports)"]
        PROJ["one-way projection →\ncontract proto\n(hashing, audit, gRPC)"]
        DEC --> DOM --> PROJ
    end
    subgraph PROV["3b. pkg/apis/*/api/* — k8s-typed"]
        PV["Provider\n(KnativeProvider, IngressProvider, ...)"]
    end
    subgraph OUT["Output"]
        OBJ["real cluster object\n(Knative DomainMapping, Ingress,\ncert-manager Certificate)"]
    end

    CR --> DEC
    DOM -->|"resolved intent"| PV
    PV --> OBJ

    classDef res fill:#EEEDFE,stroke:#534AB7,color:#26215C,stroke-width:2px
    classDef prov fill:#FAECE7,stroke:#993C1D,color:#4A1B0C,stroke-width:2px
    class DEC,DOM,PROJ res
    class PV prov
```

### 3a. Resolution layer (`resolution/*`) — contract-typed, not k8s-typed

Takes the opaque `Contract` bytes off the CR, resolves them into typed
domain structs, and (for some domains) projects the result **one-way**
back into the contract proto for hashing/audit/gRPC responses. Per the
doc comment in `resolution/route/contract/contract_adapter.go`:

> "This projection is NEVER fed back into controllers. It is the canonical
> serialization of a resolved Route intent — output only."

There is one resolution package per kind: `build`, `deployment`, `domain`,
`environment`, `githubevent`, `gitrepository`, `packages`, `route` and
`serviceunit`. The `resolve.go` files inside them import neither `k8s.io/*`
nor `sigs.k8s.io/controller-runtime`. The one exception,
`resolution/contract_resolution.go`, imports
`sigs.k8s.io/controller-runtime/pkg/client` only because it is the entry
point that receives the actual CR from the controller — it is the boundary,
not a leak.

### 3b. Provider / infra-adapter layer (`pkg/apis/*/api/*.go`) — necessarily k8s-typed

This is where resolved domain intent gets materialized into real cluster
objects, so it necessarily speaks native types: `k8s.io/apimachinery`,
`sigs.k8s.io/controller-runtime`, `knative.dev/serving`. Example,
`pkg/apis/route/api/knative.go`'s `KnativeProvider` builds an actual
`serving.knative.dev/v1beta1` `DomainMapping`. This is not BlanketOps
modeling its domain on Kubernetes — it is the last-mile adapter that has no
choice but to speak the target platform's API.

Not every provider talks to the API server. The Deployment kind's manifest
git operations run in-process through `go-git` (`pkg/gitops`, used by
`pkg/apis/deployment/api/kustomization.go`) instead of shelling out to
`git`, so the Deployment provider has no dependency on a `git` binary at
runtime and works in a distroless image. No production code path launches a
subprocess: the only `os/exec` use in the module is `RunGit` and
`RunGitWithEnv` in `pkg/utils/util.go`, and their only callers, in this
repository or the controller, are tests.

**Rule of thumb:** if a file imports `k8s.io/*` because it is building or
reading a real cluster object (Knative, Ingress, cert-manager), that is an
infra adapter and expected. If a file imports it just for `metav1.Time` or
`metav1.Condition` as a status/timestamp convenience, that is incidental,
not architectural. Neither counts as "BlanketOps uses Kubernetes API types"
in the sense that matters for docs — the domain model itself is contract-first.

## Layer 4 — `environments-controller`: orchestration only

Reconcilers watch CRDs (the opaque envelopes), build a `Command`, and call
`engine.Execute`. The engine dispatches to a `core/domain.Domain`
implementation, and the Domain implementations live in the controller. They
call this module's resolution adapters and services, then status is written
back.

"Orchestration only" means the controller holds no resolution or provider
logic: it decides *when* and *in what order* to act, and this module decides
*what* the contract means and *how* it becomes cluster objects. The `core/`
package defines the framework (`Command`, `Domain`, `Registry`, `Engine`)
and implements none of the Domains.

## Reconciled domains

The controller registers nine kinds, one `registry.RegisterDomain(...)` call
each under `internal/controller/`:

```mermaid
flowchart TB
    REG["controller Registry\n(one shared Engine)"]
    B["Build"]
    D["Deployment"]
    GR["GitRepository"]
    GE["GitHubEvent"]
    P["Package"]
    SU["ServiceUnit"]
    EN["Environment"]
    RT["Route"]
    DM["Domain"]

    REG --> B
    REG --> D
    REG --> GR
    REG --> GE
    REG --> P
    REG --> SU
    REG --> EN
    REG --> RT
    REG --> DM

    classDef live fill:#E1F5EE,stroke:#0F6E56,color:#04342C,stroke-width:2px
    classDef net fill:#FAEEDA,stroke:#854F0B,color:#412402,stroke-width:2px
    class B,D,GR,GE,P,SU,EN live
    class RT,DM net
```

Route and Domain are shaded differently because they follow a slightly
different path from the other seven; see the next section.

## Route and Domain wiring

Both are registered and reconciled by the controller:

- `Route`: `RouteReconciler` (`internal/controller/networks/route.go`), started
  from `RegisterControllers` in `internal/bootstrap/register.go`.
- `Domain`: `DomainReconciler` (`internal/controller/networks/domain.go`),
  started by a separate `RegisterDomain` call from `cmd/main.go`. It is
  separate because it needs an ACME configuration (directory URL, account
  email, key secret name) that has no safe default; the account email is
  required for custom-strategy Domains.
- Each has a concrete `Domain` implementation in `internal/domains/{route,domain}/`,
  the `networks` scheme is registered, and `MeaningfulChangePredicate` has a
  case for each.

Three things set them apart from the other seven kinds:

1. **They do not go through `resolution.Adapter`.** The top-level `Adapter`
   in `resolution/contract_resolution.go` covers six kinds; `route` and
   `domain` (and the `networks` import) are commented out, and `environment`
   is not in it either:

   ```go
   type Adapter struct {
       build         *build.Adapter
       deployment    *deployment.Adapter
       gitrepository *gitRepository.Adapter
       githubevent   *gitHubEvent.Adapter
       packages      *packages.Adapter
       serviceunit   *serviceunit.Adapter
       // domain        *domain.Adapter
       // route         *route.Adapter
   }
   ```

   Route's domain instead calls `routeResolution.ResolveRoute` from
   `resolution/route/resolve` directly. `Adapter` is therefore an entry point
   for the kinds that use it, not the list of reconciled kinds; the controller's
   registrations are.

2. **Route is only half-connected to the Environment observer.** The
   `environment` observer lists Route objects and includes them when it
   computes aggregated readiness, but its
   `Watches(&networksv1alpha1.Route{}, ...)` line is commented out, so a change
   to a Route does not enqueue its Environment. The observer has no equivalent
   aggregation for Domain.

3. **They build against the v0.9.6 engine.** The controller pins `environments
   v0.9.6`, not v1.0.0.

Whether the Route/Domain packages ship exported in `pkg/` at v1.0.0 is a
decision about the stability promise: exported types are covered by it, and
here something runs them.

To re-run the Adapter check:

```bash
sed -n '/type Adapter struct/,/^}/p' resolution/contract_resolution.go
```

This document records wiring from source. It is not a statement that either
kind has been proven end to end on a cluster.