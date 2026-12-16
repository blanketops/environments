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
	"errors"
	"testing"

	environmentv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/build/domain"
	bldResolution "github.com/blanketops/environments/resolution/build/resolve"
)

func newValidResolvedBuild(name string) *bldResolution.ResolvedBuild {
	return &bldResolution.ResolvedBuild{
		Build: &environmentv1alpha1.Build{},
		Spec: &bldResolution.ResolvedBuildSpec{
			Source: bldResolution.ResolvedSource{
				URL: "https://github.com/blanketops/environments",
			},
			Strategy: bldResolution.ResolvedStrategy{
				Name:         name,
				StrategyKind: bldResolution.StrategyKindCluster,
			},
			Image: "ghcr.io/blanketops/environments:latest",
		},
	}
}

func TestMapper_MapResolvedToDomain_NilResolvedBuild(t *testing.T) {
	m := NewMapper()
	_, err := m.MapResolvedToDomain(nil)
	if !errors.Is(err, domain.ErrInvalidBuild) {
		t.Fatalf("MapResolvedToDomain(nil) = %v, want ErrInvalidBuild", err)
	}
}

func TestMapper_MapResolvedToDomain_NilBuild(t *testing.T) {
	m := NewMapper()
	_, err := m.MapResolvedToDomain(&bldResolution.ResolvedBuild{Spec: &bldResolution.ResolvedBuildSpec{}})
	if !errors.Is(err, domain.ErrInvalidBuild) {
		t.Fatalf("MapResolvedToDomain(nil build) = %v, want ErrInvalidBuild", err)
	}
}

func TestMapper_MapResolvedToDomain_NilSpec(t *testing.T) {
	m := NewMapper()
	_, err := m.MapResolvedToDomain(&bldResolution.ResolvedBuild{Build: &environmentv1alpha1.Build{}})
	if !errors.Is(err, domain.ErrInvalidBuild) {
		t.Fatalf("MapResolvedToDomain(nil spec) = %v, want ErrInvalidBuild", err)
	}
}

func TestMapper_MapResolvedToDomain_MissingSourceURL(t *testing.T) {
	m := NewMapper()
	rb := newValidResolvedBuild("buildah")
	rb.Spec.Source.URL = ""
	_, err := m.MapResolvedToDomain(rb)
	if !errors.Is(err, domain.ErrInvalidBuild) {
		t.Fatalf("missing source url = %v, want ErrInvalidBuild", err)
	}
}

func TestMapper_MapResolvedToDomain_MissingStrategyName(t *testing.T) {
	m := NewMapper()
	rb := newValidResolvedBuild("")
	_, err := m.MapResolvedToDomain(rb)
	if !errors.Is(err, domain.ErrInvalidBuild) {
		t.Fatalf("missing strategy name = %v, want ErrInvalidBuild", err)
	}
}

func TestMapper_MapResolvedToDomain_UnsupportedStrategyKind(t *testing.T) {
	m := NewMapper()
	rb := newValidResolvedBuild("buildah")
	rb.Spec.Strategy.StrategyKind = "UnknownKind"
	_, err := m.MapResolvedToDomain(rb)
	if !errors.Is(err, domain.ErrInvalidBuild) {
		t.Fatalf("unsupported strategy kind = %v, want ErrInvalidBuild", err)
	}
}

func TestMapper_MapResolvedToDomain_ClusterStrategyKind(t *testing.T) {
	m := NewMapper()
	rb := newValidResolvedBuild("buildah")
	rb.Spec.Strategy.StrategyKind = bldResolution.StrategyKindCluster
	spec, err := m.MapResolvedToDomain(rb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.StrategyKind != "ClusterBuildStrategy" {
		t.Errorf("StrategyKind = %q, want ClusterBuildStrategy", spec.StrategyKind)
	}
}

func TestMapper_MapResolvedToDomain_NamespacedStrategyKind(t *testing.T) {
	m := NewMapper()
	rb := newValidResolvedBuild("buildah")
	rb.Spec.Strategy.StrategyKind = bldResolution.StrategyKindNamespaced
	spec, err := m.MapResolvedToDomain(rb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.StrategyKind != "BuildStrategy" {
		t.Errorf("StrategyKind = %q, want BuildStrategy", spec.StrategyKind)
	}
}

func TestMapper_MapResolvedToDomain_FieldsCarriedVerbatim(t *testing.T) {
	m := NewMapper()
	rb := newValidResolvedBuild("buildah")
	rb.Spec.Source.ContextDir = "services/api"
	rb.Spec.Source.Revision = "main"
	rb.Spec.Source.CloneSecret = "git-creds"
	rb.Spec.Image = "ghcr.io/blanketops/api:v2"

	spec, err := m.MapResolvedToDomain(rb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.SourceURL != rb.Spec.Source.URL {
		t.Errorf("SourceURL = %q, want %q", spec.SourceURL, rb.Spec.Source.URL)
	}
	if spec.ContextDir != "services/api" {
		t.Errorf("ContextDir = %q, want services/api", spec.ContextDir)
	}
	if spec.Revision != "main" {
		t.Errorf("Revision = %q, want main", spec.Revision)
	}
	if spec.CloneSecret != "git-creds" {
		t.Errorf("CloneSecret = %q, want git-creds", spec.CloneSecret)
	}
	if spec.Image != "ghcr.io/blanketops/api:v2" {
		t.Errorf("Image = %q, want ghcr.io/blanketops/api:v2", spec.Image)
	}
}

func TestMapper_MapResolvedToDomain_ServiceAccountOptional(t *testing.T) {
	m := NewMapper()

	t.Run("nil service account", func(t *testing.T) {
		rb := newValidResolvedBuild("buildah")
		rb.Spec.ServiceAccount = nil
		spec, err := m.MapResolvedToDomain(rb)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if spec.ServiceAccountName != "" || spec.ServiceAccountSecret != "" {
			t.Errorf("service account fields should be empty when nil, got name=%q secret=%q",
				spec.ServiceAccountName, spec.ServiceAccountSecret)
		}
	})

	t.Run("set service account", func(t *testing.T) {
		rb := newValidResolvedBuild("buildah")
		rb.Spec.ServiceAccount = &bldResolution.ResolvedServiceAccount{
			Name:   "build-sa",
			Secret: "registry-creds",
		}
		spec, err := m.MapResolvedToDomain(rb)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if spec.ServiceAccountName != "build-sa" {
			t.Errorf("ServiceAccountName = %q, want build-sa", spec.ServiceAccountName)
		}
		if spec.ServiceAccountSecret != "registry-creds" {
			t.Errorf("ServiceAccountSecret = %q, want registry-creds", spec.ServiceAccountSecret)
		}
	})
}
