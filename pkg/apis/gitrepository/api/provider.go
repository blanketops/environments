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
Package api defines the Provider interface for GitRepository realization backends.

See also:
  - ./pkg/apis/gitrepository/application/service.go — orchestrates reconciliation using this provider
*/
package api

import (
	"context"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
)

// Provider is the orchestration interface for GitRepository backend providers.
// Each implementation is responsible for ensuring the provider-specific
// resources that back a GitRepository CR.
//
// Current implementations:
//   - GitHubProvider (github.go) — upjet-github Crossplane provider
//
// The BackendSelector resolves the correct Provider from spec.contract.provider.
type Provider interface {
	Ensure(ctx context.Context, cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) (domain.GitRepositoryResult, error)
	// Teardown removes the provider-specific resources backing cr (the
	// Crossplane Repository and RepositoryWebhook). Idempotent — a missing
	// resource is not an error.
	Teardown(ctx context.Context, cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) error
}
