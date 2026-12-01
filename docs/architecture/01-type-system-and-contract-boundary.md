# Architecture 01: Type System & Contract Boundary

> Phase 1 of the BlanketOps Environments architecture series.
> Verified against source as of 2026-11-02 (`environments-api v0.4.4`,
> `environments-contract v0.7.0`, pinned in `environments/go.mod`), not
> inferred from READMEs. Where a README disagrees with the code, the code
> wins and the discrepancy is called out explicitly.
>
> **Revised 2026-12-01** against the `environments v0.9.6` release notes,
> which list `environments-contract v0.6.9` as the pinned contract. Items
> marked **[confirm]** were not re-checked against source in this revision;
> check them against `go.mod` and the code before relying on them.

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

Protobuf schemas under `blanketops/{environments,events,networks,sources}/{v1alpha1,v1beta1,v1}/*.proto`.
This defines what each resource *is*, independent of how it's transported
or stored. Example, `blanketops/networks/v1alpha1/route.proto`:

```proto
message Route {
  blanketops.common.v1.Metadata metadata = 1;
  RouteSpec spec = 2;
  RouteStatus status = 3;
}
```

Versioning is append-only once a version stabilizes (`v1alpha1` →
breaking changes allowed, `v1beta1` → feature-complete, `v1` → stable,
additive-only). `route.proto` already has `v1`, `v1beta1`, and `v1alpha1`
variants side by side — the contract evolves independently of what
Kubernetes or the engine currently support. **[confirm]** the set of
version directories and groups still matches the list above at contract
v0.6.9.

## Layer 2 — `environments-api`: opaque Kubernetes envelope

The CRD Go types do **not** re-declare the contract's fields. They wrap it.
From `environments-api/api/networks/v1alpha1/route.go`:

```go
// RouteSpec is a Kubernetes-native envelope around the canonical
// BlanketOps Route contract.
//
// IMPORTANT:
// - Kubernetes does NOT understand the contents of `Contract`
// - Kubernetes does NOT validate the contents of `Contract`
// - Kubernetes ONLY stores and round-trips this field
type RouteSpec struct {
    Contract runtime.RawExtension `json:"contract"`
}
```

The only genuinely "Kubernetes" field in the whole CRD is
`Status.Conditions []metav1.Condition` — kept purely so `kubectl` and
ecosystem tooling get the condition convention they expect. It carries no
BlanketOps semantics.

This is the whole point of the envelope: **the API server stores bytes it
never parses.** Schema validation, defaulting, and meaning all live in the
contract and in the engine, not in the CRD's OpenAPI schema.

A live Environment shows the envelope from the outside: `spec.contract` is
a free-form object that `kubectl` round-trips untouched, and the only
structured part of `status` is `conditions` (one `<Kind>.<name>.Ready`
condition per child), plus a `contract` block carrying the phase.

## Layer 3 — `environments`: resolution, then providers

This repo has two internally distinct sub-layers that get conflated if you
just grep for k8s imports across the whole module:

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

`resolution/route/resolve/resolve.go` and the other domain `resolve.go`
files import neither `k8s.io/*` nor `sigs.k8s.io/controller-runtime`. The
one exception, `resolution/contract_resolution.go`, imports
`sigs.k8s.io/controller-runtime/pkg/client` only because it's the entry
point that receives the actual CR from the controller — it's the boundary,
not a leak.

### 3b. Provider / infra-adapter layer (`pkg/apis/*/api/*.go`) — necessarily k8s-typed

This is where resolved domain intent gets materialized into real cluster
objects, so it necessarily speaks native types: `k8s.io/apimachinery`,
`sigs.k8s.io/controller-runtime`, `knative.dev/serving`. Example,
`pkg/apis/route/api/knative.go`'s `KnativeProvider` builds an actual
`serving.knative.dev/v1beta1` `DomainMapping`. This is not BlanketOps
modeling its domain on Kubernetes — it's the last-mile adapter that has no
choice but to speak the target platform's API.

Not every provider talks to the API server. As of v0.9.6, the Deployment
kind's manifest git operations run in-process through a Go git library
instead of shelling out to `git`, so the Deployment provider has no
dependency on a `git` binary at runtime and works in a distroless image.
**[confirm]** which helpers in `pkg/utils` still launch subprocesses.

**Rule of thumb going forward:** if a file imports `k8s.io/*` because it's
building/reading a real cluster object (Knative, Ingress, cert-manager), that's
an infra adapter and expected. If a file imports it just for `metav1.Time`
or `metav1.Condition` as a status/timestamp convenience, that's incidental,
not architectural. Neither counts as "BlanketOps uses Kubernetes API types"
in the sense that matters for docs — the domain model itself is contract-first.

## Layer 4 — `environments-controller`: orchestration only

Reconcilers watch CRDs (the opaque envelopes), build a `Command`, and call
`engine.Execute`. The engine dispatches to a `core/domain.Domain`
implementation, and the Domain implementations live in the controller. They
call this module's resolution adapters and services, then status is written
back.

"Orchestration only" therefore means the controller holds no resolution or
provider logic: it decides *when* and *in what order* to act, and this
module decides *what* the contract means and *how* it becomes cluster
objects. The `core/` package defines the framework (`Command`, `Domain`,
`Registry`, `Engine`) and implements none of the Domains.

## Verified discrepancy: Route/Domain wiring status

`environments-controller`'s README states Route and Domain reconcilers are
"written, not yet registered — deferred to v0.7.0." The `environments`
README used to claim v0.6.0 "ships the first-class networking domain —
Route and Domain — completing the delivery chain." These contradicted each
other, and the code confirms which one is right.

As of the 2026-11-02 check, in `resolution/contract_resolution.go`, the
top-level `Adapter` — the one actually wired into the engine's entry point —
has `route` and `domain` commented out, along with the `networksv1alpha1`
CRD import:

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

Route/Domain resolution and provider code exists elsewhere in the tree
(`resolution/route/*`, `resolution/domain/*`, `pkg/apis/route/*`,
`pkg/apis/domain/*`) — it's built, just not connected. **The controller
README is accurate. The `environments` README's v0.6.0 claim was not**,
and its Networking Layer section has been removed.

**Status at v0.9.6 [confirm].** The v0.9.6 release notes do not mention
wiring Route or Domain, and the status of an Environment reconciled on a
v0.9.6-era cluster lists conditions only for Build, GitRepository,
Deployment, Package and ServiceUnit — none for Route or Domain. That is
consistent with them still being unwired, but it is an observation, not a
check of `resolution/contract_resolution.go`. Re-run the check below before
changing this section.

```bash
sed -n '/type Adapter struct/,/^}/p' resolution/contract_resolution.go
```

Because the packages are built but unwired, whether they ship exported in
`pkg/` at v1.0.0 is a decision about the stability promise, not just about
wiring: exported types are covered by it even if nothing runs them.

## Currently reconciled domains

Per the live `Adapter` wiring above **[confirm]**:

```mermaid
flowchart TB
    ADAPTER["resolution.Adapter\n(contract_resolution.go)"]
    B["Build"]
    D["Deployment"]
    GR["GitRepository"]
    GE["GitHubEvent"]
    P["Package"]
    SU["ServiceUnit"]
    RT["Route"]
    DM["Domain"]

    ADAPTER --> B
    ADAPTER --> D
    ADAPTER --> GR
    ADAPTER --> GE
    ADAPTER --> P
    ADAPTER --> SU
    ADAPTER -.->|"commented out\nnot registered"| RT
    ADAPTER -.->|"commented out\nnot registered"| DM

    classDef live fill:#E1F5EE,stroke:#0F6E56,color:#04342C,stroke-width:2px
    classDef dead stroke-dasharray: 5 5,fill:#F1EFE8,stroke:#993C1D,color:#4A1B0C,stroke-width:1px
    class B,D,GR,GE,P,SU live
    class RT,DM dead
```
