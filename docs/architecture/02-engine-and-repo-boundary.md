# Architecture 02: The CQRS Delegated Domain Engine

> Phase 2 of the BlanketOps Environments architecture series.
>
> Describes the latest codebase, verified against source on 2026-12-06:
> `blanketops/environments` v1.0.0 (`main` `1dd3e12`: `core/command`,
> `core/domain`, `core/registry`, `core/engine`, `core/predicates`) and
> `blanketops/environments-controller` `d9162b4` (`internal/runtime`,
> `internal/domains/*`, `internal/mediators/*`,
> `internal/controller/*`, `internal/controller/observers/*`).
>
> The controller still builds against `environments v0.9.6`, so "engine"
> below means v1.0.0 and "controller" means what the controller does today.

## The CQRS core

Four small packages under `core/` form the routing spine every reconcile
passes through:

```mermaid
sequenceDiagram
    participant KR as Kubernetes
    participant CT as environments-controller
    participant EN as core/engine Engine
    participant RG as core/registry Registry
    participant DM as Domain impl

    KR->>CT: reconcile request
    CT->>CT: build command.Command
    CT->>EN: Execute(ctx, cmd)
    opt circuit breaker configured
        EN->>EN: Allow(cmd)?
        Note over EN: if not allowed: return ErrCircuitOpen
    end
    EN->>RG: GetDomain(cmd.GVK)
    RG-->>EN: Domain, or not-found
    alt no Domain registered
        EN-->>CT: error - no domain registered for GVK
    else Domain found
        EN->>DM: Handle(ctx, cmd)
        DM-->>EN: error or nil
        EN-->>CT: propagate result
    end
```

`Engine.Execute` consults an optional `CircuitBreaker` first (set with
`SetCircuitBreaker`); if one is configured and `Allow(cmd)` is false it
returns `ErrCircuitOpen` without touching the registry. It then looks the
Domain up by `cmd.GVK` and calls `Handle` directly. It never calls
`CanCreate`/`CanUpdate`/`CanDelete`; see "Known issues" below. The
`core/domain` package doc says the Engine "evaluates the Domain's
predicates" before dispatch, and that does not match what the code does.

Startup-time wiring, from `internal/runtime/runtime.go` and each
`SetupWithManager`, happens once, before any reconcile runs:

```mermaid
flowchart LR
    M["cmd/main.go\nruntime.New(mgr)"] --> NR["registry.NewRegistry()\nengine.NewEngine(registry, log)\nwrapped in one *Runtime{Cache, Events, Registry, Engine}"]
    NR --> INJ["*Runtime injected into\nevery XxxReconciler.Runtime field"]
    INJ --> REG["each SetupWithManager constructs its own\nconcrete Domain, calls\nr.Runtime.Registry.RegisterDomain(gvk, domainInstance)"]
    REG --> RUN["one shared Engine, fully populated Registry —\nread concurrently by every reconciler's Execute() call"]

    classDef step fill:#EEEDFE,stroke:#534AB7,color:#26215C,stroke-width:1px
    class M,NR,INJ,REG,RUN step
```

```go
func New(mgr ctrl.Manager) *Runtime {
    reg := registry.NewRegistry()
    eng := engine.NewEngine(reg, ctrl.Log.WithName("environments-engine"))
    return &Runtime{Cache: objCache, Registry: reg, Engine: eng, Events: eventRecorder, Log: log}
}
```

One `Runtime` (and therefore one `Registry`, one `Engine`) is constructed at
manager startup and shared by pointer across every reconciler, which makes the
"single Engine instance shared across all controllers" claim in `core/engine`'s
package doc accurate. The constructor configures neither workers nor a
circuit breaker.

- **`command.Command`** — `Type` (`create`/`update`/`delete`), `GVK`, `Obj`
  (always populated), `Old`/`New` (update only, so predicates can diff specs
  without a refetch). Flow is one-directional per the package doc:
  `controller-runtime event → Command → Engine → Domain → reconciliation`.
- **`domain.Domain`** — the interface every resource kind implements:
  `GVK()`, `Handle(ctx, cmd) error`, `CanCreate(obj)`,
  `CanUpdate(oldObj, newObj)` and `CanDelete(obj)`, each returning `bool`.
  The predicates are meant to decide whether a change is significant enough
  to reconcile before `Handle` runs. They do not; see "Known issues".
- **`registry.Registry`** — `map[schema.GroupVersionKind]domain.Domain`,
  populated once at startup via `RegisterDomain`, read concurrently
  (`sync.RWMutex`) by the Engine on every reconcile. Also holds a
  `map[string]any` for pluggable build strategies (`buildpacks-v3`,
  `dockerfile`, ...), retrieved with a caller-side type assertion.
- **`engine.Engine`** — "the only component that bridges the controller
  layer and the domain layer" (package doc). `Execute()` runs the Domain
  synchronously, which is the mode every current deployment uses. An opt-in
  async mode exists (`SetWorkers`, `StartWorkers`, `StopWorkers(timeout)`, a
  buffered channel of capacity 1024 drained by a goroutine pool via
  `Queue()`), and `Queue()` falls through to `Execute()` when no workers are
  configured. Nothing in either repository calls `SetWorkers`,
  `StartWorkers`, `StopWorkers` or `SetCircuitBreaker`.

## Where the Domain implementations live

The concrete `Domain` implementations are in `environments-controller`, not in
`environments`. `EnvironmentDomain`, a real `domain.Domain` with `GVK()`,
`Handle()` and `CanCreate/CanUpdate/CanDelete()`, is defined in
`environments-controller/internal/domains/environment/environment.go`. The same
pattern holds for every other kind. There are nine directories under
`internal/domains/`:
`{build,deployment,domain,environment,githubevent,gitrepository,packages,route,serviceunit}`.
Each is constructed inside its reconciler's `SetupWithManager` and registered
directly against the shared `Runtime.Registry`:

```go
// environments-controller/internal/controller/environments/environment.go
environmentDomain := environmentdomain.New(mgr.GetClient(), mgr.GetScheme(), cache, evts, log)
registry.RegisterDomain(environmentv1alpha1.GroupVersion.WithKind("Environment"), environmentDomain)
```

A `Mediator` layer (`internal/mediators/*`, e.g. `internal/mediators/gitrepository/`)
sits between the Domain and the reusable pieces it pulls in; the
`gitrepository.go` comment calls it "Mediator (prerequisites only)". Domains
construct themselves from Mediators, application services (mappers, status
writers), and API providers. Most of those are defined in `environments`'
`pkg/apis/*` and imported as reusable building blocks, but the top-level type
that satisfies `domain.Domain` and gets registered lives in
`environments-controller`.

## The pattern: CQRS delegated domain engine

`environments` owns the framework and never implements it:

- `core/command.Command` — the message type.
- `core/domain.Domain` — the interface a handler must satisfy.
- `core/registry.Registry` — the lookup table.
- `core/engine.Engine` — the dispatcher.
- Plus reusable business logic any Domain can draw on: `resolution/*`,
  `pkg/apis/*/application`, `pkg/apis/*/api` providers.

Nothing in `environments` runs on its own: there is no `cmd/main.go` and no
manager. It is a library that defines a contract and hands out building
blocks.

`environments-controller` owns every implementation and never defines the
contract:

- `internal/domains/*` — the concrete `Domain` implementations.
- `internal/mediators/*` — prerequisite/orchestration logic each Domain uses.
- `internal/runtime` — constructs the one shared `Registry`+`Engine`.
- `internal/controller/*` — controller-runtime plumbing: builds `Command`s,
  calls `Engine.Execute`, registers each Domain at setup, wires finalizers
  and predicates.

This is dependency inversion. The abstraction (`Domain` interface, `Engine`,
`Registry`) sits in the framework-side repo; concrete implementations are
delegated to whichever repo consumes them and register themselves in. It is
the same shape as `http.Handler` living in `net/http` while every application
defines its own handlers.

```mermaid
flowchart TB
    subgraph REPO2["environments (repo) — framework + building blocks, no runtime"]
        subgraph CORE["core/ — the contract"]
            CMD["command.Command"]
            ENG["engine.Engine"]
            REG["registry.Registry"]
            IFACE["domain.Domain (interface)"]
        end
        subgraph LIB["resolution/*, pkg/apis/*/application, pkg/apis/*/api — building blocks"]
            RESO["business logic building blocks"]
        end
    end
    subgraph REPO1["environments-controller (repo) — every implementation + the running manager"]
        RT["internal/runtime — constructs the one\nshared Registry + Engine at startup"]
        MED["internal/mediators/* — prerequisite logic"]
        DOM["internal/domains/* — concrete Domain impls\n(EnvironmentDomain, BuildDomain, RouteDomain, ...)"]
        CTL["internal/controller/* — builds Command,\ncalls Engine.Execute, registers Domains"]
    end

    RT --> ENG
    RT --> REG
    CTL -->|"uses"| RT
    CTL -->|"constructs & registers"| DOM
    DOM -.->|"implements"| IFACE
    DOM -->|"draws on"| MED
    MED -->|"draws on"| RESO
    CTL -->|"builds"| CMD

    classDef ctrl fill:#F1EFE8,stroke:#5F5E5A,color:#2C2C2A,stroke-width:1px
    classDef core fill:#EEEDFE,stroke:#534AB7,color:#26215C,stroke-width:2px
    classDef impl fill:#E1F5EE,stroke:#0F6E56,color:#04342C,stroke-width:1px
    class RT,MED,DOM,CTL ctrl
    class CMD,ENG,REG,IFACE core
    class RESO impl
```

## The other half: Command side vs. Observer side

Everything above is the "C": Commands mutate `Spec`, routed through one
Engine to one Domain per GVK. The "Q" is a separate, deliberately isolated
class of reconciler that never touches the Command/Engine/Domain path at
all: `environments-controller/internal/controller/observers/*`.

There are seven observers, and the pattern is consistent across them:

| Observer | Watches | Writes | Never touches |
|---|---|---|---|
| `build` | `Build` (self), fans out via `GitHubEvent` watch | `Build.Annotations` (trigger metadata, retry-attempt bump) | `Build.Spec.Contract` |
| `buildrun` | Shipwright `BuildRun` (child resource) | `Build.Status` | `Build.Spec` |
| `deployment` | Flux `Kustomization` (child resource) | `Deployment.Status`; its doc comment: *"MUST NOT mutate domain state beyond status writes"* | `Deployment.Spec` |
| `environment` | Build, GitRepository, Deployment, Package, ServiceUnit (fan-in via `Watches` + `EnqueueRequestsFromMapFunc`). A `Route` watch exists in source but is commented out; Routes are still listed when readiness is computed | `Environment.Status` (aggregated readiness/phase); additively patches its *own* `Spec.Contract` refs only | Specs of the CRs it aggregates from |
| `githubevent` | `GitHubEvent` (self) | `GitHubEvent.Status` rollup: payload receipt (whether the Argo Events Sensor has delivered a webhook) plus a second, independent signal | The `GitHubEvent` spec |
| `gitrepository` | `GitRepository` (self); reads the Crossplane `Repository` its provider creates | `GitRepository.Status`: reflects the Crossplane object's Ready condition, `Pending` when none exists yet | The `GitRepository` spec |
| `packages` | kapp-controller `App` (child resource) | `Package.Status`: the Package domain only *requests* execution, so this is where the outcome is reported | The `Package` spec |

The `environment` observer's own package doc states the boundary outright:

> "CQRS boundary: this reconciler never touches composed CR specs."

```mermaid
flowchart TB
    subgraph CSIDE["Command side — mutates Spec"]
        direction TB
        C1["internal/controller/{environments,sources,events,networks}/*.go"]
        C2["builds Command → Engine.Execute → Registry → Domain.Handle"]
        C1 --> C2
    end
    subgraph QSIDE["Observer side — projects/aggregates Status"]
        direction TB
        Q1["internal/controller/observers/*  (7)"]
        Q2["plain client.Client reconcilers,\nno Command, no Engine, no Registry"]
        Q1 --> Q2
    end

    K["Kubernetes API server"]
    K -->|"primary CR events"| C1
    C2 -->|"materializes infra,\nwrites Spec-adjacent state"| K
    K -->|"child/secondary resource events\n(BuildRun, Kustomization, App, Crossplane Repository,\nfan-in watches)"| Q1
    Q2 -->|"status-only patches"| K

    classDef cmd fill:#EEEDFE,stroke:#534AB7,color:#26215C,stroke-width:2px
    classDef obs fill:#E1F5EE,stroke:#0F6E56,color:#04342C,stroke-width:2px
    class C1,C2 cmd
    class Q1,Q2 obs
```

That is what makes "CQRS" a defensible label: there are two segregated code
paths, enforced by repo convention and (for `environment`) stated outright in
a doc comment, not just two ends of the same reconciler.

The two sides connect through annotations. The build observer's `applyRetry`
bumps `build.blanketops.dev/retry-attempt`, and its `applyTriggers` stamps
`build.blanketops.dev/trigger-sha` when a matching GitHubEvent arrives. The
Build case in `MeaningfulChangePredicate` watches exactly those two
annotations, so observer-driven wake-ups reach the Build domain.

## Event filtering

Two mechanisms answer "should this event trigger reconciliation."

**`core/predicates.MeaningfulChangePredicate()` is the one in use.** It is wired
at the controller-runtime level via `WithEventFilter()` (or
`builder.WithPredicates`) in each reconciler's `SetupWithManager`, not through
the Domain interface. It type-switches on the CR kind:

- **Deletion always passes.** An update that transitions an object into
  deletion (`deletionTimestamp` newly set) returns true before the switch,
  because finalizer-gated teardown would otherwise be dropped: the spec is
  unchanged when deletion starts.
- **Most kinds compare spec.** Deployment, GitHubEvent, GitRepository,
  Environment, Package, ServiceUnit, Route and Domain return
  `!reflect.DeepEqual(old.Spec, newObj.Spec)`, which suppresses status-only
  and metadata-only churn.
- **Build compares two annotations, not spec.** It reconciles when
  `build.blanketops.dev/retry-attempt` or `build.blanketops.dev/trigger-sha`
  changes. The predicate's comment explains why: retry bumps and webhook
  trigger stamps change annotations, never spec, and omitting `trigger-sha`
  would strand webhook-triggered builds until a controller restart re-listed
  them as Creates.
- **Unknown kinds default to true**, so a missing case reconciles rather than
  silently dropping events.

Every reconciler applies this filter, Build included (`WithEventFilter(
predicates.MeaningfulChangePredicate())` in
`internal/controller/environments/build.go`).

**`Domain.CanCreate/CanUpdate/CanDelete` is declared and never called.** See
the first known issue below.

## Known issues

These are recorded as the code currently stands. None are changed here.

1. **The `Domain` predicate methods are dead code.** `core/domain/domain.go`'s
   package doc states that the Engine "evaluates the Domain's predicates to
   determine whether reconciliation should proceed." `Engine.Execute` does
   not. Grepping both repositories for `.CanCreate(`, `.CanUpdate(` and
   `.CanDelete(` returns no call sites outside the interface declaration and
   its implementations. Every Domain implementation (nine of them) must write
   these three methods, and that code path is never reached. Either call them
   from the Engine or remove them from the interface, and correct the package
   doc in the same change.

2. **A Build spec edit does not wake the Build reconciler.** Because Build's
   predicate compares annotations only, a genuine edit to a Build's spec that
   does not also bump `retry-attempt` or `trigger-sha` is dropped on this
   path. The predicate's test,
   `TestMeaningfulChangePredicate_Build_ComparesRetryAttemptAnnotation`,
   asserts that an unchanged `retry-attempt` suppresses reconciliation
   "regardless of spec," and its name covers only one of the two annotations
   now compared. Whether editing a Build in place is meant to take effect, or
   Builds are replaced rather than edited, is a design question this document
   does not settle. If edits are meant to take effect, add a spec diff to the
   Build case alongside the annotations, and extend the test to cover
   `trigger-sha`.

## Open question

The framework-vs-implementation split (`environments` defines the contract,
`environments-controller` implements and runs it) is explained by
dependency inversion. What remains open is *why the contract-holder and the
sole implementer are different repos at all*, given `environments-controller`
is the only thing that ever constructs a `Registry` or calls `Engine.Execute`.
Testability of `core/*` in isolation without a manager is a plausible reason;
so is repo history predating the "migrating to `BlanketOps/environments`"
rename noted in the controller's README. Neither is verified.

## Is this over-engineered? A tradeoffs audit

Command → Engine → Registry → Domain → Mediator → Service → Provider, on
top of a Contract/CRD-envelope split, on top of a separate Observer class,
is a lot of indirection for "watch a CR, do some work, write status." The
verdict, piece by piece rather than as a blanket judgment:

**Earning its keep, verified in use today:**

- **`Engine` as router.** No single caller needs dynamic GVK resolution;
  every Reconciler knows its own kind statically. The value is that one
  shared `Engine` is the single place where dispatch, logging (`"executing
  command", "gvk", ...`), and error propagation happen uniformly across all
  nine registered domains (GitRepository, Environment, Build, Deployment,
  ServiceUnit, Package, GitHubEvent, Route, Domain). Same shape as
  `http.ServeMux`: no individual handler needs the router, but it is still the
  one shared thing serving all of them consistently.
- **`Registry`'s lock.** Real concurrent access to a real shared
  `map[GVK]Domain`, read by many reconcilers' goroutines at once.
- **Command side vs. Observer side.** Not speculative. It solves a loop that
  was observed in practice (status writes re-triggering reconciliation), and
  the Build predicate relies on the split: the observer wakes the command side
  by annotation. Seven observers depend on it, and collapsing the two would
  reintroduce that loop risk platform-wide.
- **Backend strategy selection** (Buildah/Kaniko/Buildpacks via
  `BackendSelector`) — real, currently-exercised polymorphism.

**Built, reached by nothing:**

- **`Engine`'s async worker pool** — `Queue`, `SetWorkers`, `StartWorkers`,
  `StopWorkers`, `workerLoop`, the 1024-capacity channel. No caller invokes
  `SetWorkers`.
- **`Engine`'s circuit breaker** — `SetCircuitBreaker`, `Allow`,
  `ErrCircuitOpen`. The controller configures no `CircuitBreaker`.
- **`Domain.CanCreate`/`CanUpdate`/`CanDelete`** — required of all nine
  implementations, called by nothing. The mechanism that is wired in,
  `core/predicates`, does the same job through a different path.

**Undecided — real today, payoff unverified:**

- **Contract (protobuf) as truth, CRD as opaque envelope.** Disciplined and
  correctly implemented, per doc 01. Its stated justification, evolving the
  contract independently across multiple transports and consumers, has not
  been observed in use inside the repositories reviewed here. Two candidates
  for a second consumer exist in the repository family and were not reviewed:
  `environments-server` (an HTTP API over the cluster's CRs, pre-0.0.1) and
  the SDK work. Correct in principle; whether the future it insures against
  arrives is still the open variable.

**Overall:** not over-engineered as a blanket judgment. The parts doing real
work (Engine-as-router, the Command/Observer split, strategy selection) are
identifiable and load-bearing. The speculative or dead parts (async worker
pool, circuit breaker, the predicate methods on `Domain`) are also
identifiable, and small relative to the whole. The honest read is a system
with a few unused knobs and one dead interface obligation, not one built on
complexity that does not pay for itself. Three unused knobs is a good moment
to decide which to wire, which to delete, and not to add a fourth.