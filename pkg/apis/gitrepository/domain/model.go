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
Package domain defines the pure domain model for the GitRepository domain:
Provider, EventType, RepositoryID, WebhookSpec, GitRepository,
GitRepositoryStatus, Result, State.

These types are the canonical semantic input and output of GitRepository
realization. They are NOT the CRD shape. The Mapper
(pkg/apis/gitrepository/application/mapper.go) translates the resolved
GitRepository contract into a domain GitRepository; the StatusWriter
serialises GitRepositoryStatus back into the CR.

All types are fully resolved and immutable at runtime — no defaults are
applied after construction. Validation happens at resolution time.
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

// Webhook declares which events the repository should emit.
type Webhook struct {
	Events []EventType
}

// GitRepository is the domain model representing a registered source repository.
// It is the canonical semantic input to GitRepository realization.
// Matches Build pattern: fields directly on the struct.
type GitRepositorySpec struct {
	Provider   Provider
	Repository RepositoryID
	Webhooks   []Webhook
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

// RepositoryIDString returns the full "owner/name" string for the repository.
func (r RepositoryID) String() string {
	if r.Owner == "" || r.Name == "" {
		return ""
	}
	return r.Owner + "/" + r.Name
}

// WebhookString returns a comma-separated string of event types.
func (w Webhook) String() string {
	var events []string
	for _, e := range w.Events {
		events = append(events, string(e))
	}
	return strings.Join(events, ",")
}

// ExternalRepositoryURLFromID constructs the provider URL from the repository ID.
// Currently only supports GitHub.
func ExternalRepositoryURLFromID(provider Provider, repoID string) string {
	switch provider {
	case ProviderGitHub:
		return "https://github.com/" + repoID
	default:
		return ""
	}
}
