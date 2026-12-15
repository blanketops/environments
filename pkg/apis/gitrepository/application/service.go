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
func (s *GitRepositoryService) Reconcile(ctx context.Context, resolved *gitrepoResolution.ResolvedGitRepository) error {
	spec, err := s.mapper.MapResolvedToDomain(resolved)
	if err != nil {
		return err
	}
	provider := s.backend.ForRepository(spec)
	result, err := provider.Ensure(ctx, resolved.Repository, spec)

	// Set conditions/Contract on the GitRepository object, then persist.
	s.setConditionsAndPersist(ctx, resolved, result, err)

	return err
}

// Teardown reverses Reconcile — maps the resolved GitRepository, selects the same
// backend provider strategy would have used, and dispatches Teardown to
// delete the owned Repository and Webhook.
func (s *GitRepositoryService) Teardown(ctx context.Context, resolved *gitrepoResolution.ResolvedGitRepository) error {
	spec, err := s.mapper.MapResolvedToDomain(resolved)
	if err != nil {
		spec = domain.GitRepositorySpec{}
	}
	provider := s.backend.ForRepository(spec)
	return provider.Teardown(ctx, resolved.Repository, spec)
}

// setConditionsAndPersist writes the contract status derived from the provider
// result. Conditions are owned by the domain (stage conditions) and the observer
// (RepositoryReady/WebhookReady). The service writes only the contract — no
// condition writes here — matching the Build service pattern.
func (s *GitRepositoryService) setConditionsAndPersist(
	ctx context.Context,
	resolved *gitrepoResolution.ResolvedGitRepository,
	result domain.GitRepositoryResult,
	gitRepoErr error,
) {
	now := metav1.NewTime(time.Now())
	repo := resolved.Repository

	// Build the contract status from the provider result. The observer merges
	// Ready/Success on top of this once Crossplane resources confirm readiness.
	contractStatus := domain.GitRepositoryStatus{
		Success:               result.Success,
		Message:               result.Message,
		Reason:                "GitRepositoryDispatched",
		LastUpdated:           &now,
		RepositoryReconciled:  result.Success,
		ExternalRepositoryID:  result.ExternalRepositoryID,
		ExternalWebhookIDs:    result.ExternalWebhookIDs,
		ExternalRepositoryURL: result.ExternalRepositoryURL,
	}
	if gitRepoErr != nil {
		contractStatus.Success = false
		contractStatus.RepositoryReconciled = false
		contractStatus.Message = gitRepoErr.Error()
		contractStatus.Reason = "ReconcileFailed"
		contractStatus.LastFailureAt = &now
	}
	raw, err := json.Marshal(contractStatus)
	if err == nil {
		repo.Status.Contract = runtime.RawExtension{Raw: raw}
	}

	// Persist via StatusWriter — contract set above, conditions owned by domain/observer.
	if err := s.status.Write(ctx, repo); err != nil {
		_ = err
	}
}
