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
	"errors"
	"testing"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	env1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/packages/domain"
)

func newPackageTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := env1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newPackageTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newPackageTestScheme(t)).
		WithStatusSubresource(&env1alpha1.Package{}).
		WithObjects(objs...).
		Build()
}

// --- mergeCondition / removeCondition ---

func TestPackageMergeCondition_ReplacesInPlace(t *testing.T) {
	conds := []metav1.Condition{{Type: "PackageApplied", Status: metav1.ConditionFalse, Reason: "old"}}
	got := mergeCondition(conds, metav1.Condition{Type: "PackageApplied", Status: metav1.ConditionTrue, Reason: "updated"})
	if len(got) != 1 || got[0].Reason != "updated" {
		t.Errorf("mergeCondition did not replace in-place: %+v", got)
	}
}

func TestPackageRemoveCondition_RemovesTargetType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "PackageFailed", Status: metav1.ConditionFalse, Reason: "failed"},
		{Type: "PackageApplied", Status: metav1.ConditionTrue, Reason: "applied"},
	}
	got := removeCondition(conds, "PackageFailed")
	if len(got) != 1 || got[0].Type != "PackageApplied" {
		t.Errorf("removeCondition result unexpected: %+v", got)
	}
}

func TestPackageRemoveCondition_NoOpForAbsent(t *testing.T) {
	conds := []metav1.Condition{{Type: "PackageApplied", Status: metav1.ConditionTrue, Reason: "applied"}}
	got := removeCondition(conds, "PackageFailed")
	if len(got) != 1 {
		t.Errorf("removeCondition should not remove anything, got: %+v", got)
	}
}

// --- buildCondition ---

func TestPackageBuildCondition_RunError_YieldsPackageFailed(t *testing.T) {
	cond, superseded, ok := buildCondition(nil, errors.New("kapp failed"))
	if !ok {
		t.Fatal("ok = false, want true for a run error")
	}
	if cond.Type != "PackageFailed" || cond.Status != metav1.ConditionFalse {
		t.Errorf("unexpected condition: %+v", cond)
	}
	if len(superseded) == 0 {
		t.Error("superseded must not be empty for a failure")
	}
}

func TestPackageBuildCondition_NilResultAndNilError_WritesNothing(t *testing.T) {
	_, _, ok := buildCondition(nil, nil)
	if ok {
		t.Error("ok = true, want false when both result and runErr are nil")
	}
}

func TestPackageBuildCondition_AppliedPhase_YieldsPackageApplied(t *testing.T) {
	result := &domain.PackageResult{Phase: domain.PackagePhaseSucceeded, Message: "applied"}
	cond, _, ok := buildCondition(result, nil)
	if !ok {
		t.Fatal("ok = false for succeeded result")
	}
	if cond.Type != "PackageApplied" || cond.Status != metav1.ConditionTrue {
		t.Errorf("unexpected condition: %+v", cond)
	}
}

// --- StatusWriter.Write ---

func TestPackageStatusWriter_Write_MergesAndPersists(t *testing.T) {
	pkg := &env1alpha1.Package{Name: "my-pkg", Namespace: "default"}
	c := newPackageTestClient(t, pkg)
	w := NewStatusWriter(c, logr.Discard())

	result := &domain.PackageResult{Phase: domain.PackagePhaseSucceeded, Message: "applied"}
	if err := w.Write(context.Background(), pkg, result, nil); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

func TestPackageStatusWriter_Write_NotFound_ReturnsError(t *testing.T) {
	c := newPackageTestClient(t)
	w := NewStatusWriter(c, logr.Discard())
	// Pass a non-nil result so buildCondition returns ok=true and the API call runs.
	result := &domain.PackageResult{Phase: domain.PackagePhaseSucceeded}
	if err := w.Write(
		context.Background(),
		&env1alpha1.Package{Name: "missing", Namespace: "default"},
		result, nil,
	); err == nil {
		t.Fatal("expected error for missing Package, got nil")
	}
}
