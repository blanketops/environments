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
	"testing"

	environmentv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/deployment/domain"
	deploymentResolution "github.com/blanketops/environments/resolution/deployment/resolve"
)

func newTestDeployment(name string) *environmentv1alpha1.Deployment {
	return &environmentv1alpha1.Deployment{Name: name, Namespace: "default"}
}

func newTestResolvedDeployment(name string, units ...string) *deploymentResolution.ResolvedDeployment {
	if len(units) == 0 {
		units = []string{"api"}
	}
	return &deploymentResolution.ResolvedDeployment{
		Deployment: newTestDeployment(name),
		Spec: &deploymentResolution.ResolvedDeploymentSpec{
			ServiceUnits:           units,
			Runtime:                deploymentResolution.RuntimeKubernetes,
			Strategy:               deploymentResolution.StrategyRolling,
			ReconciliationStrategy: deploymentResolution.ReconciliationImperative,
		},
	}
}

func TestMapper_MapResolvedToDomain_MapsFieldsVerbatim(t *testing.T) {
	m := NewMapper()
	resolved := newTestResolvedDeployment("web", "api", "worker")

	spec := m.MapResolvedToDomain(resolved)

	if spec.Name != "web" {
		t.Errorf("Name = %q, want web", spec.Name)
	}
	if len(spec.ServiceUnits) != 2 || spec.ServiceUnits[0] != "api" || spec.ServiceUnits[1] != "worker" {
		t.Errorf("ServiceUnits = %v, want [api worker]", spec.ServiceUnits)
	}
	if spec.Runtime != domain.Runtime(deploymentResolution.RuntimeKubernetes) {
		t.Errorf("Runtime = %q, want %q", spec.Runtime, deploymentResolution.RuntimeKubernetes)
	}
	if spec.ReconciliationStrategy != domain.ReconciliationStrategy(deploymentResolution.ReconciliationImperative) {
		t.Errorf("ReconciliationStrategy = %v, want %v",
			spec.ReconciliationStrategy, deploymentResolution.ReconciliationImperative)
	}
}

func TestMapper_MapResolvedToDomain_ManifestsRepoNil_YieldsNilInSpec(t *testing.T) {
	m := NewMapper()
	resolved := newTestResolvedDeployment("web")
	resolved.Spec.ManifestsRepo = nil

	spec := m.MapResolvedToDomain(resolved)

	if spec.ManifestsRepo != nil {
		t.Errorf("ManifestsRepo = %+v, want nil when not set in resolved spec", spec.ManifestsRepo)
	}
}

func TestMapper_MapResolvedToDomain_ManifestsRepoFieldsCarriedVerbatim(t *testing.T) {
	m := NewMapper()
	resolved := newTestResolvedDeployment("web")
	resolved.Spec.ManifestsRepo = &deploymentResolution.ResolvedManifestsRepo{
		URL:         "https://github.com/blanketops/manifests",
		Ref:         "main",
		CloneSecret: "git-secret",
		Strategy:    "reconcile",
		Path:        "environments/prod",
	}

	spec := m.MapResolvedToDomain(resolved)

	if spec.ManifestsRepo == nil {
		t.Fatal("ManifestsRepo = nil, want non-nil")
	}
	if spec.ManifestsRepo.URL != "https://github.com/blanketops/manifests" {
		t.Errorf("URL = %q, want the original value", spec.ManifestsRepo.URL)
	}
	if spec.ManifestsRepo.Ref != "main" {
		t.Errorf("Ref = %q, want main", spec.ManifestsRepo.Ref)
	}
	if spec.ManifestsRepo.CloneSecret != "git-secret" {
		t.Errorf("CloneSecret = %q, want git-secret", spec.ManifestsRepo.CloneSecret)
	}
	if spec.ManifestsRepo.Path != "environments/prod" {
		t.Errorf("Path = %q, want environments/prod", spec.ManifestsRepo.Path)
	}
}
