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

package application

import (
	"context"
	"testing"

	"github.com/blanketops/environments/pkg/apis/build/api"
	"github.com/blanketops/environments/pkg/apis/build/domain"
	bldResolution "github.com/blanketops/environments/resolution/build/resolve"
)

// stubProvider is a minimal api.Provider that records which method was called.
// Used to prove ForSpec routes to the right backend without touching Kubernetes.
type stubProvider struct{ name string }

func (s *stubProvider) Run(_ context.Context, _ *bldResolution.ResolvedBuild, _ domain.BuildSpec) (domain.BuildResult, error) {
	return domain.BuildResult{}, nil
}
func (s *stubProvider) Teardown(_ context.Context, _ *bldResolution.ResolvedBuild) error {
	return nil
}

var _ api.Provider = (*stubProvider)(nil)

func newTestSelector() (*BackendSelector, *stubProvider, *stubProvider, *stubProvider) {
	buildah := &stubProvider{name: "buildah"}
	kaniko := &stubProvider{name: "kaniko"}
	buildpacks := &stubProvider{name: "buildpacks"}
	return NewBackendSelector(buildah, kaniko, buildpacks), buildah, kaniko, buildpacks
}

func TestBackendSelector_ForSpec_BuildahByName(t *testing.T) {
	sel, buildah, _, _ := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{StrategyName: "buildah"})
	if got != buildah {
		t.Error("ForSpec(buildah) must return the Buildah provider")
	}
}

func TestBackendSelector_ForSpec_BuildahVariantName(t *testing.T) {
	sel, buildah, _, _ := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{StrategyName: "buildah-rootless"})
	if got != buildah {
		t.Error("ForSpec(buildah-rootless) must return the Buildah provider")
	}
}

func TestBackendSelector_ForSpec_KanikoByName(t *testing.T) {
	sel, _, kaniko, _ := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{StrategyName: "kaniko"})
	if got != kaniko {
		t.Error("ForSpec(kaniko) must return the Kaniko provider")
	}
}

func TestBackendSelector_ForSpec_KanikoVariantName(t *testing.T) {
	sel, _, kaniko, _ := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{StrategyName: "kaniko-insecure"})
	if got != kaniko {
		t.Error("ForSpec(kaniko-insecure) must return the Kaniko provider")
	}
}

func TestBackendSelector_ForSpec_BuildpacksByName(t *testing.T) {
	sel, _, _, buildpacks := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{StrategyName: "buildpacks"})
	if got != buildpacks {
		t.Error("ForSpec(buildpacks) must return the Buildpacks provider")
	}
}

func TestBackendSelector_ForSpec_UnknownFallsBackToBuildah(t *testing.T) {
	sel, buildah, _, _ := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{StrategyName: "completely-unknown"})
	if got != buildah {
		t.Error("ForSpec(unknown) must fall back to Buildah")
	}
}

func TestBackendSelector_ForSpec_EmptyFallsBackToBuildah(t *testing.T) {
	sel, buildah, _, _ := newTestSelector()
	got := sel.ForSpec(domain.BuildSpec{})
	if got != buildah {
		t.Error("ForSpec(empty) must fall back to Buildah")
	}
}
