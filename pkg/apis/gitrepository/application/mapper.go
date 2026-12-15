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
Package application maps resolved GitRepository contracts into pure domain GitRepositorySpec.

See also:
  - ./pkg/apis/gitrepository/api/provider.go — Provider interface implemented here
  - ./pkg/apis/gitrepository/domain/model.go — domain types consumed here
*/
package application

import (
	"fmt"

	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	gitrepoResolution "github.com/blanketops/environments/resolution/gitrepository/resolve"
)

// Mapper converts a fully resolved GitRepository into a pure domain GitRepositorySpec.
type Mapper struct{}

// NewMapper constructs a Mapper.
func NewMapper() *Mapper {
	return &Mapper{}
}

// MapResolvedToDomain converts a fully resolved GitRepository into
// a pure domain GitRepositorySpec.
//
// It returns an error when the resolved GitRepository is missing something
// resolution should have required. All other fields are mapped verbatim.
func (Mapper) MapResolvedToDomain(r *gitrepoResolution.ResolvedGitRepository) (domain.GitRepositorySpec, error) {
	if r == nil || r.Spec == nil {
		return domain.GitRepositorySpec{}, fmt.Errorf("no resolved gitrepository")
	}
	spec := r.Spec

	if spec.Provider == "" {
		return domain.GitRepositorySpec{}, fmt.Errorf(
			"gitrepository has no provider")
	}

	if spec.Repository.Owner == "" {
		return domain.GitRepositorySpec{},
			fmt.Errorf("gitrepository has no repository owner")
	}

	if spec.Repository.Name == "" {
		return domain.GitRepositorySpec{}, fmt.Errorf(
			"gitrepository has no repository name")
	}

	// Webhooks (OPTIONAL – preserved exactly)
	webhooks := make([]domain.Webhook, 0, len(spec.Webhooks))

	for _, wh := range spec.Webhooks {
		events := make([]domain.EventType, 0, len(wh.Events))
		for _, e := range wh.Events {
			events = append(events, domain.EventType(e))
		}

		webhooks = append(webhooks, domain.Webhook{
			Events: events,
		})
	}

	return domain.GitRepositorySpec{
		Provider:   domain.Provider(spec.Provider),
		Repository: domain.RepositoryID{Owner: spec.Repository.Owner, Name: spec.Repository.Name},
		Webhooks:   webhooks,
	}, nil
}
