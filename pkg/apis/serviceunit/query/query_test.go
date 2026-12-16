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

package query

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	environmentsv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	commoncontractv1 "github.com/blanketops/environments-contract/blanketops/common/v1"
	builddomain "github.com/blanketops/environments/pkg/apis/build/domain"
	buildresolution "github.com/blanketops/environments/resolution/build/resolve"
	serviceunitresolution "github.com/blanketops/environments/resolution/serviceunit/resolve"
)

func newQueryTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := environmentsv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newQueryTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newQueryTestScheme(t)).
		WithObjects(objs...).
		Build()
}

func newBuildSU(suName, namespace string, buildRef *serviceunitresolution.ResolvedBuildRef) *serviceunitresolution.ResolvedServiceUnit {
	su := &environmentsv1alpha1.ServiceUnit{Name: suName, Namespace: namespace}
	spec := &serviceunitresolution.ResolvedServiceUnitSpec{
		Type: commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_BUILD,
	}
	if buildRef != nil {
		spec.BuildRef = buildRef
	}
	return &serviceunitresolution.ResolvedServiceUnit{ServiceUnit: su, Spec: spec}
}

// --- BuildKey ---

func TestBuildKey_NilReturnsNotOK(t *testing.T) {
	_, ok := BuildKey(nil)
	if ok {
		t.Error("BuildKey(nil) = ok, want false")
	}
}

func TestBuildKey_NonBuildType_NotOK(t *testing.T) {
	su := &serviceunitresolution.ResolvedServiceUnit{
		ServiceUnit: &environmentsv1alpha1.ServiceUnit{Name: "api", Namespace: "default"},
		Spec: &serviceunitresolution.ResolvedServiceUnitSpec{
			Type: commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
		},
	}
	_, ok := BuildKey(su)
	if ok {
		t.Error("BuildKey(static type) = ok, want false")
	}
}

func TestBuildKey_BuildTypeWithRef_ReturnsKey(t *testing.T) {
	su := newBuildSU("api", "default", &serviceunitresolution.ResolvedBuildRef{Name: "my-build"})
	key, ok := BuildKey(su)
	if !ok {
		t.Fatal("BuildKey = false, want true for BUILD type with ref")
	}
	if key.Name != "my-build" {
		t.Errorf("key.Name = %q, want my-build", key.Name)
	}
	if key.Namespace != "default" {
		t.Errorf("key.Namespace = %q, want default (falls back to ServiceUnit namespace)", key.Namespace)
	}
}

func TestBuildKey_BuildRefWithExplicitNamespace(t *testing.T) {
	su := newBuildSU("api", "default", &serviceunitresolution.ResolvedBuildRef{
		Name: "my-build", Namespace: "builds",
	})
	key, ok := BuildKey(su)
	if !ok || key.Namespace != "builds" {
		t.Errorf("BuildKey = (%v, %v), want (builds/my-build, true)", key, ok)
	}
}

// --- BuildImage ---

func TestBuildImage_NilBuild(t *testing.T) {
	img, err := BuildImage(nil)
	if err != nil || img != "" {
		t.Errorf("BuildImage(nil) = (%q, %v), want (\"\", nil)", img, err)
	}
}

func TestBuildImage_EmptyContract(t *testing.T) {
	build := &environmentsv1alpha1.Build{Name: "b", Namespace: "default"}
	img, err := BuildImage(build)
	if err != nil || img != "" {
		t.Errorf("BuildImage(empty contract) = (%q, %v), want (\"\", nil)", img, err)
	}
}

func TestBuildImage_ReturnsImageFromContract(t *testing.T) {
	status := builddomain.BuildStatus{Image: "registry/api:v1@sha256:abc"}
	raw, _ := json.Marshal(status)
	build := &environmentsv1alpha1.Build{Name: "b", Namespace: "default"}
	build.Status.Contract.Raw = raw

	img, err := BuildImage(build)
	if err != nil {
		t.Fatalf("BuildImage: %v", err)
	}
	if img != "registry/api:v1@sha256:abc" {
		t.Errorf("BuildImage = %q, want registry/api:v1@sha256:abc", img)
	}
}

// --- BuildPullSecret ---

func TestBuildPullSecret_NoServiceAccount(t *testing.T) {
	build := &environmentsv1alpha1.Build{Name: "b", Namespace: "default"}
	raw, _ := json.Marshal(map[string]any{
		"image":    "foo:latest",
		"source":   map[string]any{"url": "https://github.com/x/y"},
		"strategy": map[string]any{"name": "buildah", "kind": buildresolution.StrategyKindCluster},
	})
	build.Spec.Contract.Raw = raw

	secret, err := BuildPullSecret(build)
	if err != nil {
		t.Fatalf("BuildPullSecret: %v", err)
	}
	if secret != "" {
		t.Errorf("secret = %q, want empty when no serviceAccount", secret)
	}
}

// --- ErrBuildInOtherNamespace ---

func TestErrBuildInOtherNamespace_IsNonNil(t *testing.T) {
	if ErrBuildInOtherNamespace == nil {
		t.Fatal("ErrBuildInOtherNamespace must not be nil")
	}
}

// --- InjectBuildImage ---

func TestInjectBuildImage_NonBuildType_NoOp(t *testing.T) {
	c := newQueryTestClient(t)
	su := &serviceunitresolution.ResolvedServiceUnit{
		ServiceUnit: &environmentsv1alpha1.ServiceUnit{Name: "api", Namespace: "default"},
		Spec: &serviceunitresolution.ResolvedServiceUnitSpec{
			Type: commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
		},
	}
	if err := InjectBuildImage(context.Background(), c, su); err != nil {
		t.Errorf("InjectBuildImage(static) unexpected error: %v", err)
	}
}

func TestInjectBuildImage_BuildInOtherNamespace_Errors(t *testing.T) {
	c := newQueryTestClient(t)
	su := newBuildSU("api", "default", &serviceunitresolution.ResolvedBuildRef{
		Name: "my-build", Namespace: "other-ns",
	})
	err := InjectBuildImage(context.Background(), c, su)
	if err == nil {
		t.Fatal("expected ErrBuildInOtherNamespace, got nil")
	}
	if !isErr(err, ErrBuildInOtherNamespace) {
		t.Errorf("error = %v, want to wrap ErrBuildInOtherNamespace", err)
	}
}

func TestInjectBuildImage_BuildNotFound_Errors(t *testing.T) {
	c := newQueryTestClient(t)
	su := newBuildSU("api", "default", &serviceunitresolution.ResolvedBuildRef{Name: "missing"})
	if err := InjectBuildImage(context.Background(), c, su); err == nil {
		t.Error("expected error for missing Build, got nil")
	}
}

func TestInjectBuildImage_InjectsBuildImage(t *testing.T) {
	status := builddomain.BuildStatus{Image: "registry/api:v1@sha256:abc"}
	statusRaw, _ := json.Marshal(status)

	// Build needs a valid spec contract for BuildPullSecret → ResolveBuild.
	specRaw, _ := json.Marshal(map[string]any{
		"image":    "registry/api:v1",
		"source":   map[string]any{"url": "https://github.com/x/y"},
		"strategy": map[string]any{"name": "buildah", "kind": buildresolution.StrategyKindCluster},
	})

	build := &environmentsv1alpha1.Build{Name: "my-build", Namespace: "default"}
	build.Spec.Contract.Raw = specRaw
	build.Status.Contract.Raw = statusRaw

	c := newQueryTestClient(t, build)
	su := newBuildSU("api", "default", &serviceunitresolution.ResolvedBuildRef{Name: "my-build"})

	if err := InjectBuildImage(context.Background(), c, su); err != nil {
		t.Fatalf("InjectBuildImage: %v", err)
	}
	if su.Spec.Image != "registry/api:v1@sha256:abc" {
		t.Errorf("Image = %q, want registry/api:v1@sha256:abc", su.Spec.Image)
	}
}

func isErr(err, target error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, target) {
		return true
	}
	type unwrapper interface{ Unwrap() error }
	if u, ok := err.(unwrapper); ok {
		return isErr(u.Unwrap(), target)
	}
	return false
}
