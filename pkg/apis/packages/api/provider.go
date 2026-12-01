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
Package api defines the Provider interface for Package execution (Execute + Teardown).

See also:
  - ./pkg/apis/packages/application/service.go — orchestrates reconciliation using this provider
*/
package api

import (
	"context"

	"github.com/blanketops/environments/pkg/apis/packages/domain"
	intent "github.com/blanketops/environments/pkg/intent/package"
)

// Provider executes a PackageIntent against a concrete backend (e.g. kapp).
type Provider interface {
	Execute(ctx context.Context, intent *intent.PackageIntent) (*domain.PackageResult, error)

	// Teardown removes what Execute created for the Package. It takes the
	// identity only, not an intent, so a Package whose contract no longer
	// resolves can still be removed. Idempotent — nothing to delete is not
	// an error. While what was created is still being removed it returns
	// domain.ErrTeardownInProgress; nil means it is gone.
	Teardown(ctx context.Context, id domain.PackageID) error
}
