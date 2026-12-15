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
Package application orchestrates GitRepository realization: selects backend, executes, writes status.

See also:
  - ./pkg/apis/gitrepository/api/provider.go — Provider interface implemented here
  - ./pkg/apis/gitrepository/domain/model.go — domain types consumed here
*/
package application

import (
	"context"
	"encoding/json"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	gitrepoResolution "github.com/blanketops/environments/resolution/gitrepository/resolve"
)

// GitRepositoryService orchestrates GitRepository reconciliation.
type GitRepositoryService struct {
	mapper  *Mapper
	status  *StatusWriter
	backend *BackendSelector
}

// NewGitRepositoryService constructs a GitRepositoryService from its
// collaborators.
func NewGitRepositoryService(
	mapper *Mapper,
	status *StatusWriter,
	backend *BackendSelector,
) *GitRepositoryService {
	return &GitRepositoryService{
		mapper:  mapper,
		status:  status,
		backend: backend,
	}
}

// Reconcile reconciles a resolved GitRepository declaratively.
func (s *GitRepositoryService) Reconcile(
	ctx context.Context,
	resolved *gitrepoResolution.ResolvedGitRepository,
) error {
	// ------------------------------------------------
	// 1. Map resolved → domain
	// ------------------------------------------------
	domainRepo := s.mapper.MapResolvedToDomain(resolved)

	// ------------------------------------------------
	// 2. Select backend (github, gitlab, etc)
	// ------------------------------------------------
	provider := s.backend.ForRepository(domainRepo)

	// ------------------------------------------------
	// 3. Ensure external state
	// ------------------------------------------------
	result, err := provider.Ensure(ctx, resolved.Repository, domainRepo)

	// ------------------------------------------------
	// 4. Derive Ready condition in-memory, then persist.
	// ------------------------------------------------
	writeReadyCondition(&resolved.Repository.Status.Conditions, result, err)

	// Mark RepositoryReconciled on the contract when Ensure succeeded —
	// the observer reads and preserves this field across its own writes.
	if err == nil {
		var current domain.GitRepositoryStatus
		if len(resolved.Repository.Status.Contract.Raw) > 0 {
			_ = json.Unmarshal(resolved.Repository.Status.Contract.Raw, &current)
		}
		current.RepositoryReconciled = true
		if raw, merr := json.Marshal(current); merr == nil {
			resolved.Repository.Status.Contract = runtime.RawExtension{Raw: raw}
		}
	}

	return s.status.Write(ctx, resolved.Repository)
}

// writeReadyCondition is called by Reconcile to mutate cr.Status.Conditions
// before delegation to StatusWriter.
func writeReadyCondition(
	conditions *[]metav1.Condition,
	result domain.Result,
	runErr error,
) {
	now := metav1.NewTime(time.Now())
	cond := metav1.Condition{
		Type:               "Ready",
		LastTransitionTime: now,
	}
	switch {
	case runErr != nil:
		cond.Status = metav1.ConditionFalse
		cond.Reason = "Error"
		cond.Message = runErr.Error()
	case result.State == domain.StateReady:
		cond.Status = metav1.ConditionTrue
		cond.Reason = "Ready"
		cond.Message = result.Reason
	case result.State == domain.StatePending:
		cond.Status = metav1.ConditionFalse
		cond.Reason = "Pending"
		cond.Message = result.Reason
	default:
		cond.Status = metav1.ConditionFalse
		cond.Reason = "Error"
		cond.Message = result.Reason
	}
	meta.SetStatusCondition(conditions, cond)
}

// Teardown removes the external resources backing a resolved GitRepository.
// Selects the backend and delegates to the provider's Teardown. Idempotent —
// a missing Repository or webhook is not an error. Invoked from the domain's
// CmdDelete branch, finalizer-gated at the controller level.
func (s *GitRepositoryService) Teardown(
	ctx context.Context,
	resolved *gitrepoResolution.ResolvedGitRepository,
) error {
	domainRepo := s.mapper.MapResolvedToDomain(resolved)
	provider := s.backend.ForRepository(domainRepo)
	return provider.Teardown(ctx, resolved.Repository, domainRepo)
}
