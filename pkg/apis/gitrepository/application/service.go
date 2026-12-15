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

	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	gitrepoResolution "github.com/blanketops/environments/resolution/gitrepository/resolve"
)

// GitRepositoryService orchestrates GitRepository realization: selects backend, executes.
// Status persistence is owned by the domain layer.
type GitRepositoryService struct {
	mapper  *Mapper
	backend *BackendSelector
}

// NewGitRepositoryService constructs a GitRepositoryService from its
// collaborators.
func NewGitRepositoryService(
	mapper *Mapper,
	backend *BackendSelector,
) *GitRepositoryService {
	return &GitRepositoryService{
		mapper:  mapper,
		backend: backend,
	}
}

// Reconcile reconciles a resolved GitRepository declaratively.
// Returns the domain Result and any provider error — the caller (domain)
// is responsible for deriving conditions and persisting status.
func (s *GitRepositoryService) Reconcile(
	ctx context.Context,
	resolved *gitrepoResolution.ResolvedGitRepository,
) (domain.Result, error) {
	domainRepo := s.mapper.MapResolvedToDomain(resolved)
	provider := s.backend.ForRepository(domainRepo)
	return provider.Ensure(ctx, resolved.Repository, domainRepo)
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
