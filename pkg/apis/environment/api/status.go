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
This file owns EnvironmentStatusContract — the rich status written into
status.contract on every Environment reconcile.

It is serialised as raw JSON by the environment-observer and read by
kubectl print columns, the UI, and downstream automation. The fields
mirror what an operator needs at a glance without kubectl describe:
phase, readiness summary, component breakdown, and timestamps.
*/
package api

import "time"

// EnvironmentPhase is the aggregate phase of the delivery chain.
type EnvironmentPhase string

const (
	EnvironmentPhaseReady   EnvironmentPhase = "ENVIRONMENT_PHASE_READY"
	EnvironmentPhasePending EnvironmentPhase = "ENVIRONMENT_PHASE_PENDING"
	EnvironmentPhaseFailed  EnvironmentPhase = "ENVIRONMENT_PHASE_FAILED"
)

// ComponentStatus is the readiness summary for a single composed CR
// (Build, GitRepository, Deployment, ServiceUnit, Package, Route).
type ComponentStatus struct {
	// Name is the CR name.
	Name string `json:"name"`
	// Kind is the CR kind (Build, GitRepository, Deployment, etc.).
	Kind string `json:"kind"`
	// Ready is true when the component has reached its terminal ready state.
	Ready bool `json:"ready"`
	// Message is the human-readable reason for the current state.
	// Empty when Ready is true.
	Message string `json:"message,omitempty"`
}

// EnvironmentStatusContract is the rich status payload written into
// status.contract on every Environment reconcile. It is serialised as
// raw JSON — kubectl print columns, the UI, and downstream automation
// all read directly from these fields.
type EnvironmentStatusContract struct {
	// Phase is the aggregate phase of the delivery chain.
	// ENVIRONMENT_PHASE_READY when all components are ready.
	// ENVIRONMENT_PHASE_PENDING when any component is not yet ready.
	// ENVIRONMENT_PHASE_FAILED when any component has failed permanently.
	Phase EnvironmentPhase `json:"phase"`

	// Ready is true when phase is ENVIRONMENT_PHASE_READY.
	Ready bool `json:"ready"`

	// Message is a human-readable summary of the first non-ready component.
	// Empty when all components are ready.
	// +optional
	Message string `json:"message,omitempty"`

	// Reason is a machine-readable single-word reason for the current phase.
	// +optional
	Reason string `json:"reason,omitempty"`

	// Components is the per-CR readiness breakdown of the delivery chain.
	// +optional
	Components []ComponentStatus `json:"components,omitempty"`

	// ReadyCount is the number of components that are currently ready.
	ReadyCount int `json:"readyCount"`

	// TotalCount is the total number of composed components discovered.
	TotalCount int `json:"totalCount"`

	// LastUpdated is the timestamp of the most recent status write (RFC3339).
	// +optional
	LastUpdated *time.Time `json:"lastUpdated,omitempty"`
}
