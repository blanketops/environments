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
Package domain defines the pure domain model: Provider, EventType, RepositoryID, WebhookSpec, GitRepository.

See also:
  - ./pkg/apis/gitrepository/application/mapper.go — maps resolved contracts to this domain model
*/
package domain

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// Provider identifies a supported VCS provider.
type Provider string

const (
	ProviderGitHub Provider = "github"
	// Future:
	// ProviderGitLab Provider = "gitlab"
	// ProviderBitbucket Provider = "bitbucket"
)

// EventType represents a VCS event the system can subscribe to.
type EventType string

const (
	EventPush        EventType = "push"
	EventPullRequest EventType = "pull_request"
)

// RepositoryID is the external identity of a repository.
type RepositoryID struct {
	Owner string
	Name  string
}

// IsValid validates the repository identity.
func (r RepositoryID) IsValid() bool {
	return r.Owner != "" && r.Name != ""
}

// WebhookSpec declares which events the repository should emit.
type WebhookSpec struct {
	Events []EventType
}

// IsValid validates the webhook specification.
func (w WebhookSpec) IsValid() bool {
	return len(w.Events) != 0
}

// GitRepository is the domain model representing a registered source repository.
type GitRepository struct {
	Provider   Provider
	Repository RepositoryID
	Webhooks   []WebhookSpec
}

// GitRepositoryStatus is the domain status for a GitRepository registration.
// It is serialised into the GitRepository CR's status.contract field by the
// observer and read by downstream automation.
type GitRepositoryStatus struct {
	// Ready is true when both the Crossplane Repository and RepositoryWebhook
	// are provisioned and active.
	Ready bool `json:"ready"`

	// Success mirrors Ready — true only when registration completed without error.
	Success bool `json:"success,omitempty"`

	// Message is a human-readable summary of the current state.
	Message string `json:"message,omitempty"`

	// Reason is a machine-readable token describing why the resource is in
	// its current state (e.g. "RepositoryReady", "WebhookNotReady").
	Reason string `json:"reason,omitempty"`

	// RepositoryReconciled is true when the domain has successfully applied the
	// Crossplane Repository and RepositoryWebhook resources. Set by the domain
	// reconciler; preserved by the observer across status writes.
	RepositoryReconciled bool `json:"repositoryReconciled,omitempty"`

	// LastUpdated is the timestamp of the most recent status write.
	// +optional
	LastUpdated *metav1.Time `json:"lastUpdated,omitempty"`

	// LastFailureAt is the timestamp of the most recent failure.
	// +optional
	LastFailureAt *metav1.Time `json:"lastFailureAt,omitempty"`
}

// Validate enforces domain invariants.
func (g GitRepository) Validate() error {
	if g.Provider == "" {
		return ErrMissingProvider
	}

	if !g.Repository.IsValid() {
		return ErrInvalidRepository
	}

	for _, wh := range g.Webhooks {
		if !wh.IsValid() {
			return ErrInvalidWebhook
		}
	}

	return nil
}
