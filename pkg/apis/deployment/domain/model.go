/*
Copyright 2026 The BlanketOps Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

/*
Package domain holds the pure Deployment domain model: DeploymentSpec (the
desired state), DeploymentResult/ServiceUnitResult (the outcome of a
reconciliation), and the Runtime/Strategy/ReconciliationStrategy/Phase enums
shared across pkg/apis/deployment's other layers.

# DOMAIN PRINCIPLES

- No Kubernetes imports
- No controller-runtime
- No side effects
- No persistence concerns

This package represents the *intent* and *result* of a Deployment, not how
it is reconciled — dispatch and execution live in
pkg/apis/deployment/{reconcile,strategy,api}.
*/
package domain

import "time"

// DeploymentSpec represents the desired state of a Deployment.
// This is the canonical domain input used by application logic.
type DeploymentSpec struct {
	Name string

	ServiceUnits []string

	Runtime Runtime

	// Rollout strategy (Rolling / Canary / BlueGreen)
	Strategy Strategy

	ImageAutomation bool

	ManifestsRepo *ManifestsRepo

	GitOwner string

	ReconciliationStrategy ReconciliationStrategy
}

// ManifestsRepo is the Git repository a Deployment's manifests are rendered
// from or applied against.
type ManifestsRepo struct {
	URL         string
	Ref         string
	CloneSecret string
	Strategy    string
	Path        string
}

// ReconciliationStrategy selects how a Deployment's manifests are applied
// (imperative apply, Kustomize, or Helm).
type ReconciliationStrategy string

const (
	ReconciliationImperative ReconciliationStrategy = "Imperative"
	ReconciliationKustomize  ReconciliationStrategy = "Kustomize"
	ReconciliationHelm       ReconciliationStrategy = "Helm"
)

// Runtime identifies which execution platform a ServiceUnit deploys to.
type Runtime string

const (
	RuntimeKubernetes Runtime = "kubernetes.io/container-runtime"
	RuntimeKnative    Runtime = "knative.dev/service-runtime"
	RuntimeWasm       Runtime = "blanketops.dev/wasm-runtime"
	RuntimeECS        Runtime = "blanketops.dev/aws-ecs"
	RuntimeAzure      Runtime = "blanketops.dev/azure-container"
)

// Strategy selects the rollout strategy used when deploying a ServiceUnit.
type Strategy string

const (
	StrategyRolling   Strategy = "Rolling"
	StrategyBlueGreen Strategy = "BlueGreen"
	StrategyCanary    Strategy = "Canary"
)

// DeploymentPhase is the high-level reconciliation phase of a Deployment.
type DeploymentPhase string

const (
	DeploymentPhaseReady       DeploymentPhase = "Ready"
	DeploymentPhaseFailed      DeploymentPhase = "Failed"
	DeploymentPhaseReconciling DeploymentPhase = "Reconciling"
	DeploymentPhasePending     DeploymentPhase = "Pending"
	DeploymentPhaseDeploying   DeploymentPhase = "Deploying"
)

// ServiceUnitPhase is the reconciliation phase of a single ServiceUnit
// within a Deployment.
type ServiceUnitPhase string

const (
	ServiceUnitPhaseReady     ServiceUnitPhase = "Ready"
	ServiceUnitPhaseFailed    ServiceUnitPhase = "Failed"
	ServiceUnitPhaseDeploying ServiceUnitPhase = "Deploying"
)

//
// ---- Deployment Result ----
//

// DeploymentResult represents the outcome of executing a DeploymentIntent
type DeploymentResult struct {
	Phase DeploymentPhase

	Message string

	Runtime  Runtime
	Strategy Strategy

	ServiceUnits []ServiceUnitResult

	LastUpdateTime time.Time
}

// ServiceUnitResult is the observed outcome of reconciling a single
// ServiceUnit within a Deployment.
type ServiceUnitResult struct {
	Name string

	Phase ServiceUnitPhase

	Image string

	Runtime Runtime

	Message string
	Error   string

	LastTransitionTime time.Time
}

//
// ---- Errors ----
//
