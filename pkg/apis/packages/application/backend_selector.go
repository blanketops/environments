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
Package application always selects kapp as the Package execution backend (no strategy selection).

See also:
  - ./pkg/apis/packages/api/provider.go — Provider interface implemented here
  - ./pkg/apis/packages/domain/model.go — domain types consumed here
*/
package application

import (
	"fmt"

	packageapi "github.com/blanketops/environments/pkg/apis/packages/api"
	intent "github.com/blanketops/environments/pkg/intent/package"
)

// BackendSelector is intentionally boring.
// Packages are ALWAYS executed via kapp.
// No strategy selection is allowed.
type BackendSelector struct {
	Kapp packageapi.Provider
}

// NewBackendSelector constructs a fixed kapp executor.
func NewBackendSelector(
	kapp packageapi.Provider,
) *BackendSelector {
	return &BackendSelector{
		Kapp: kapp,
	}
}

// ForIntent always returns kapp.
// Intent does NOT influence execution backend.
// It returns an error when no kapp provider was configured.
func (b *BackendSelector) ForIntent(
	_ *intent.PackageIntent,
) (packageapi.Provider, error) {
	if b == nil || b.Kapp == nil {
		return nil, fmt.Errorf("kapp provider must be configured for PackageService")
	}

	return b.Kapp, nil
}
