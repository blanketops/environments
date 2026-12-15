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
This file owns Result — the unified return type from every GitRepository provider.

Result is provider-agnostic: GitHub, GitLab, Bitbucket all return
the same type. The StatusWriter (pkg/apis/gitrepository/application/status.go)
consumes it to write contract status and conditions to the GitRepository CR.

Triggered=true, Success=false is the normal post-dispatch state — the
realization has been handed off but has not yet completed.
*/
package domain

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Result is the unified return type from every GitRepository provider.
// Result is provider-agnostic: GitHub, GitLab, Bitbucket all return
// the same type. The StatusWriter (pkg/apis/gitrepository/application/status.go)
// consumes it to write contract status and conditions to the GitRepository CR.
//
// Triggered=true, Success=false is the normal post-dispatch state — the
// realization has been handed off but has not yet completed.
type GitRepositoryResult struct {
	// Success is true only when the realization completed successfully.
	// False when Triggered=true — the realization has been dispatched but not confirmed.
	Success bool

	// Triggered is true when a realization was initiated.
	Triggered bool

	// Message is a human-readable summary set by the provider or observer.
	Message string

	// ExternalRepositoryID is the provider's external ID for the repository.
	ExternalRepositoryID string

	// ExternalWebhookIDs maps webhook event types to their provider IDs.
	ExternalWebhookIDs map[EventType]string

	// ExternalRepositoryURL is the provider's URL for the repository.
	ExternalRepositoryURL string

	// OnFailure mirrors the retry policy for observer-layer retry decisions.
	OnFailure bool

	// LastFailureAt is the timestamp of the most recent failure.
	// Populated by the observer for observability only.
	LastFailureAt *metav1.Time
}
