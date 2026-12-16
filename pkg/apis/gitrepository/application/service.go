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
Package application orchestrates GitRepository realization: selects backend,
executes, writes contract and conditions, persists.

Follows the same pipeline as the build service:

	map → run → setContract → buildCondition → WriteReplacing

See also:
  - ./pkg/apis/gitrepository/api/provider.go — Provider interface
  - ./pkg/apis/gitrepository/domain/model.go — domain types
*/
package application

import (
	"context"
	"encoding/json"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	gitrepoResolution "github.com/blanketops/environments/resolution/gitrepository/resolve"
)

// GitRepositoryService orchestrates GitRepository realization.
type GitRepositoryService struct {
	mapper  *Mapper
	status  *StatusWriter
	backend *BackendSelector
}

// NewGitRepositoryService constructs a GitRepositoryService from its
// collaborators.
func NewGitRepositoryService(mapper *Mapper, status *StatusWriter, backend *BackendSelector) *GitRepositoryService {
	return &GitRepositoryService{
		mapper:  mapper,
		status:  status,
		backend: backend,
	}
}

// Reconcile reconciles a resolved GitRepository declaratively.
func (s *GitRepositoryService) Reconcile(ctx context.Context, resolved *gitrepoResolution.ResolvedGitRepository) error {
	spec, err := s.mapper.MapResolvedToDomain(resolved)
	if err != nil {
		return err
	}
	result, runErr := s.backend.ForRepository(spec).Ensure(ctx, resolved.Repository, spec)
	s.setContract(resolved, result, runErr)
	cond, superseded := s.gitRepositoryCondition(result, runErr)
	return s.status.WriteReplacing(ctx, resolved.Repository, superseded, cond)
}

// Teardown reverses Reconcile — maps the resolved GitRepository, selects the
// same backend, and dispatches Teardown to delete the owned Crossplane resources.
func (s *GitRepositoryService) Teardown(ctx context.Context, resolved *gitrepoResolution.ResolvedGitRepository) error {
	spec, err := s.mapper.MapResolvedToDomain(resolved)
	if err != nil {
		spec = domain.GitRepositorySpec{}
	}
	return s.backend.ForRepository(spec).Teardown(ctx, resolved.Repository, spec)
}

// setContract marshals a GitRepositoryStatus derived from the provider result
// into resolved.Repository.Status.Contract. The gitrepository observer merges
// Ready/Success on top once Crossplane resources confirm readiness.
//
// Reads the existing contract first so observer-owned fields (ExternalRepositoryID,
// ExternalRepositoryURL, ExternalWebhookIDs, Ready, GitRepositoryReady) are
// preserved — the service must not clobber them on every reconcile pass.
func (s *GitRepositoryService) setContract(resolved *gitrepoResolution.ResolvedGitRepository, result domain.GitRepositoryResult, runErr error) {
	now := metav1.NewTime(time.Now())
	repo := resolved.Repository

	// Preserve observer-owned fields by reading the existing contract first.
	var current domain.GitRepositoryStatus
	if len(repo.Status.Contract.Raw) > 0 {
		_ = json.Unmarshal(repo.Status.Contract.Raw, &current)
	}

	phase := "GITREPOSITORY_PHASE_PENDING"
	if runErr != nil {
		phase = "GITREPOSITORY_PHASE_FAILED"
	} else if result.Success {
		phase = "GITREPOSITORY_PHASE_READY"
	} else if result.Triggered {
		phase = "GITREPOSITORY_PHASE_DISPATCHED"
	}

	contractStatus := domain.GitRepositoryStatus{
		Phase:                phase,
		Success:              result.Success,
		Message:              result.Message,
		Reason:               "GitRepositoryDispatched",
		LastUpdated:          &now,
		RepositoryReconciled: result.Triggered || result.Success,
		// Preserve observer-owned fields — the service does not write these.
		Ready:                 current.Ready,
		GitRepositoryReady:    current.GitRepositoryReady,
		ExternalRepositoryID:  current.ExternalRepositoryID,
		ExternalWebhookIDs:    current.ExternalWebhookIDs,
		ExternalRepositoryURL: current.ExternalRepositoryURL,
	}
	if runErr != nil {
		contractStatus.Success = false
		contractStatus.RepositoryReconciled = false
		contractStatus.Message = runErr.Error()
		contractStatus.Reason = "ReconcileFailed"
		contractStatus.LastFailureAt = &now
	}
	raw, err := json.Marshal(contractStatus)
	if err == nil {
		repo.Status.Contract = runtime.RawExtension{Raw: raw}
	}
}

// buildCondition derives the single condition for this reconcile pass and the
// condition types it supersedes. Mirrors build's buildCondition pattern exactly.
//
// Superseded semantics:
//   - failure clears all positive states (Ready, Dispatched, Pending)
//   - ready/dispatched clear failure and pending; they coexist intentionally
//     (GitRepositoryDispatched marks dispatch, GitRepositoryReady marks completion)
//   - pending clears failure only
//
// The gitrepository observer writes RepositoryReady/WebhookReady independently
// and is never superseded here.
func (s *GitRepositoryService) gitRepositoryCondition(result domain.GitRepositoryResult, runErr error) (metav1.Condition, []string) {
	now := metav1.NewTime(time.Now())
	switch {
	case runErr != nil:
		return metav1.Condition{
			Type:               "GitRepositoryFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "ReconcileFailed",
			Message:            runErr.Error(),
			LastTransitionTime: now,
		}, []string{"GitRepositoryReady", "GitRepositoryDispatched", "GitRepositoryPending"}
	case result.Success:
		return metav1.Condition{
			Type:               "GitRepositoryReady",
			Status:             metav1.ConditionTrue,
			Reason:             "GitRepositoryReady",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"GitRepositoryFailed", "GitRepositoryPending"}
	case result.Triggered:
		return metav1.Condition{
			Type:               "GitRepositoryDispatched",
			Status:             metav1.ConditionTrue,
			Reason:             "GitRepositoryDispatched",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"GitRepositoryFailed", "GitRepositoryPending"}
	default:
		return metav1.Condition{
			Type:               "GitRepositoryPending",
			Status:             metav1.ConditionFalse,
			Reason:             "GitRepositoryPending",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"GitRepositoryFailed"}
	}
}
