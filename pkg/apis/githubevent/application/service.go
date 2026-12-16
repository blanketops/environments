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
Package application orchestrates GitHubEvent realization: selects backend,
executes, writes contract and conditions, persists.

Follows the same pipeline as the build and gitrepository services:

	map → run → setContract → buildCondition → WriteReplacing

The service provisions Argo Events infrastructure (EventBus, EventSource,
Sensor). Payload receipt and sensor health are observed by the githubevent
observer, which owns the Accepted/PayloadReceived contract fields and writes
GitHubEventReady conditions independently.

See also:
  - ./pkg/apis/githubevent/api/provider.go — Provider interface
  - ./pkg/apis/githubevent/domain/model.go — domain types
*/
package application

import (
	"context"
	"encoding/json"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/blanketops/environments/pkg/apis/githubevent/domain"
	githubeventResolution "github.com/blanketops/environments/resolution/githubevent/resolve"
)

// GitHubEventService orchestrates GitHubEvent reconciliation.
// Stateless and safe for concurrent use.
type GitHubEventService struct {
	mapper  *Mapper
	status  *StatusWriter
	backend *BackendSelector
}

// NewGitHubEventService constructs a GitHubEventService with the required
// collaborators.
func NewGitHubEventService(mapper *Mapper, status *StatusWriter, backend *BackendSelector) *GitHubEventService {
	return &GitHubEventService{mapper: mapper, status: status, backend: backend}
}

// Reconcile provisions GitHubEvent infrastructure declaratively.
func (s *GitHubEventService) Reconcile(ctx context.Context, resolved *githubeventResolution.ResolvedGitHubEvent) error {
	event, err := s.mapper.MapResolvedToDomain(resolved)
	if err != nil {
		return err
	}
	result, runErr := s.backend.Default().Ensure(ctx, resolved, event)
	s.setContract(resolved, result, runErr)
	cond, superseded := s.buildCondition(result, runErr)
	return s.status.WriteReplacing(ctx, resolved.Event, superseded, cond)
}

// Teardown removes the per-CR Argo Events infrastructure the provider created
// for this GitHubEvent (the Sensor). Shared infrastructure (EventBus,
// EventSource, SA, RBAC) is intentionally left intact. Idempotent.
func (s *GitHubEventService) Teardown(ctx context.Context, resolved *githubeventResolution.ResolvedGitHubEvent) error {
	return s.backend.Default().Teardown(ctx, resolved)
}

// setContract marshals a GitHubEventStatus derived from the provider result
// into resolved.Event.Status.Contract. The githubevent observer merges
// Accepted/PayloadReceived on top once the Argo Sensor delivers a webhook.
//
// Reads the existing contract first so observer-owned fields (Accepted,
// PayloadReceived, TriggeredRef) are preserved — the service must not
// clobber them on every reconcile pass.
func (s *GitHubEventService) setContract(
	resolved *githubeventResolution.ResolvedGitHubEvent,
	result domain.GitHubEventResult,
	runErr error,
) {
	gh := resolved.Event

	// Preserve observer-owned fields by reading the existing contract first.
	var current domain.GitHubEventStatus
	if len(gh.Status.Contract.Raw) > 0 {
		_ = json.Unmarshal(gh.Status.Contract.Raw, &current)
	}

	phase := "GITHUBEVENT_PHASE_PENDING"
	if runErr != nil {
		phase = "GITHUBEVENT_PHASE_FAILED"
	} else if result.Success {
		phase = "GITHUBEVENT_PHASE_READY"
	} else if result.Triggered {
		phase = "GITHUBEVENT_PHASE_TRIGGERED"
	}

	contractStatus := domain.GitHubEventStatus{
		Phase:     phase,
		Triggered: result.Triggered,
		Success:   result.Success,
		Message:   result.Message,
		// Preserve observer-owned fields — the service does not write these.
		Accepted:        current.Accepted,
		PayloadReceived: current.PayloadReceived,
		TriggeredRef:    current.TriggeredRef,
	}
	if runErr != nil {
		contractStatus.Success = false
		contractStatus.Triggered = false
		contractStatus.Message = runErr.Error()
	}
	raw, err := json.Marshal(contractStatus)
	if err == nil {
		gh.Status.Contract = runtime.RawExtension{Raw: raw}
	}
}

// buildCondition derives the single condition for this reconcile pass and the
// condition types it supersedes. Mirrors build's buildCondition pattern exactly.
//
// Superseded semantics:
//   - failure clears all positive states (Ready, Triggered, Pending)
//   - ready/triggered clear failure and pending; they coexist intentionally
//     (GitHubEventTriggered marks infrastructure dispatch, GitHubEventReady
//     marks successful provisioning)
//   - pending clears failure only
//
// The githubevent observer writes GitHubEventReady for payload receipt
// independently and is not superseded here.
func (s *GitHubEventService) buildCondition(result domain.GitHubEventResult, runErr error) (metav1.Condition, []string) {
	now := metav1.NewTime(time.Now())
	switch {
	case runErr != nil:
		return metav1.Condition{
			Type:               "GitHubEventFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "ReconcileFailed",
			Message:            runErr.Error(),
			LastTransitionTime: now,
		}, []string{"GitHubEventReady", "GitHubEventTriggered", "GitHubEventPending"}
	case result.Success:
		return metav1.Condition{
			Type:               "GitHubEventReady",
			Status:             metav1.ConditionTrue,
			Reason:             "GitHubEventReady",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"GitHubEventFailed", "GitHubEventPending"}
	case result.Triggered:
		return metav1.Condition{
			Type:               "GitHubEventTriggered",
			Status:             metav1.ConditionTrue,
			Reason:             "GitHubEventTriggered",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"GitHubEventFailed", "GitHubEventPending"}
	default:
		return metav1.Condition{
			Type:               "GitHubEventPending",
			Status:             metav1.ConditionFalse,
			Reason:             "GitHubEventPending",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"GitHubEventFailed"}
	}
}
