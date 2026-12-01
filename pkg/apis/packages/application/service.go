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
Package application orchestrates Package reconciliation: selects backend, executes intent, writes authoritative status.

See also:
  - ./pkg/apis/packages/api/provider.go — Provider interface implemented here
  - ./pkg/apis/packages/domain/model.go — domain types consumed here
*/
package application

import (
	"context"

	"github.com/blanketops/environments/pkg/apis/packages/domain"
	pkgintent "github.com/blanketops/environments/pkg/intent/package"
	pkgResolution "github.com/blanketops/environments/resolution/packages/resolve"
)

// PackageService orchestrates a Package's reconciliation: select a backend,
// execute the intent, and write the resulting status.
type PackageService struct {
	mapper  *Mapper
	backend *BackendSelector
	status  *StatusWriter
}

// NewPackageService constructs a PackageService from its collaborators.
func NewPackageService(
	mapper *Mapper,
	backend *BackendSelector,
	status *StatusWriter,
) *PackageService {
	return &PackageService{
		mapper:  mapper,
		backend: backend,
		status:  status,
	}
}

// Reconcile executes a PackageIntent and writes authoritative status.
func (s *PackageService) Reconcile(
	ctx context.Context,
	resolved *pkgResolution.ResolvedPackage,
	intent *pkgintent.PackageIntent,
) error {
	if resolved == nil || resolved.Package == nil || intent == nil {
		return domain.InvalidSpecError{
			Msg: "nil ResolvedPackage or PackageIntent passed to PackageService",
		}
	}

	// ------------------------------------------------
	// 1. Select backend (always kapp)
	// ------------------------------------------------
	provider, err := s.backend.ForIntent(intent)
	if err != nil {
		return err
	}

	// ------------------------------------------------
	// 2. Execute package (INTENT → RESULT)
	// ------------------------------------------------
	result, err := provider.Execute(ctx, intent)

	// ------------------------------------------------
	// 3. Write status (AUTHORITATIVE CR)
	// ------------------------------------------------
	return s.status.Write(
		ctx,
		resolved.Package, // ✅ authoritative *envv1.Package
		result,
		err,
	)
}

// Teardown reverses Reconcile: it removes what the provider created for the
// Package. It needs only the Package's identity, so a Package whose contract
// does not resolve can still be deleted. It returns
// domain.ErrTeardownInProgress until what was created is gone; the caller
// keeps the Package's prerequisites until it returns nil.
func (s *PackageService) Teardown(ctx context.Context, id domain.PackageID) error {
	provider, err := s.backend.ForIntent(nil)
	if err != nil {
		return err
	}
	return provider.Teardown(ctx, id)
}
