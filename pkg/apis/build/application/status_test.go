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

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	buildv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
)

func newBuildTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := buildv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newBuildTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newBuildTestScheme(t)).
		WithStatusSubresource(&buildv1alpha1.Build{}).
		WithObjects(objs...).
		Build()
}

// --- mergeCondition ---

func TestMergeCondition_ReplacesExistingType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "BuildPending", Status: metav1.ConditionFalse, Reason: "original"},
		{Type: "Other", Status: metav1.ConditionTrue, Reason: "unrelated"},
	}
	got := mergeCondition(conds, metav1.Condition{
		Type: "BuildPending", Status: metav1.ConditionTrue, Reason: "updated",
	})
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	for _, c := range got {
		if c.Type == "BuildPending" && (c.Status != metav1.ConditionTrue || c.Reason != "updated") {
			t.Errorf("BuildPending not replaced in-place: %+v", c)
		}
	}
}

func TestMergeCondition_AppendsNewType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "BuildPending", Status: metav1.ConditionFalse, Reason: "pending"},
	}
	got := mergeCondition(conds, metav1.Condition{
		Type: "BuildReady", Status: metav1.ConditionTrue, Reason: "dispatched",
	})
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	found := false
	for _, c := range got {
		if c.Type == "BuildReady" {
			found = true
		}
	}
	if !found {
		t.Error("BuildReady not appended")
	}
}

// --- removeCondition ---

func TestRemoveCondition_RemovesTargetType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "BuildFailed", Status: metav1.ConditionFalse, Reason: "failed"},
		{Type: "BuildReady", Status: metav1.ConditionTrue, Reason: "ready"},
	}
	got := removeCondition(conds, "BuildFailed")
	if len(got) != 1 || got[0].Type != "BuildReady" {
		t.Errorf("removeCondition did not remove BuildFailed: %+v", got)
	}
}

func TestRemoveCondition_NoOpForAbsentType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "BuildReady", Status: metav1.ConditionTrue, Reason: "ready"},
	}
	got := removeCondition(conds, "BuildFailed")
	if len(got) != 1 {
		t.Errorf("removeCondition removed something it should not have: %+v", got)
	}
}

func TestRemoveCondition_EmptySlice(t *testing.T) {
	got := removeCondition(nil, "BuildFailed")
	if len(got) != 0 {
		t.Errorf("removeCondition on nil slice returned non-empty: %+v", got)
	}
}

// --- Write ---

func TestStatusWriter_Write_MergesConditionAndPersists(t *testing.T) {
	build := &buildv1alpha1.Build{Name: "api", Namespace: "default"}
	c := newBuildTestClient(t, build)
	w := NewStatusWriter(c, logr.Discard())

	cond := metav1.Condition{
		Type:   "BuildPending",
		Status: metav1.ConditionFalse,
		Reason: "BuildPending",
	}
	if err := w.Write(context.Background(), build, cond); err != nil {
		t.Fatalf("Write: %v", err)
	}

	var got buildv1alpha1.Build
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(build), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "BuildPending" {
		t.Errorf("unexpected conditions: %+v", got.Status.Conditions)
	}
}

func TestStatusWriter_Write_ObjectNotFound_ReturnsError(t *testing.T) {
	c := newBuildTestClient(t)
	w := NewStatusWriter(c, logr.Discard())

	err := w.Write(
		context.Background(),
		&buildv1alpha1.Build{Name: "missing", Namespace: "default"},
		metav1.Condition{Type: "X", Status: metav1.ConditionTrue, Reason: "X"},
	)
	if err == nil {
		t.Fatal("expected error for missing Build, got nil")
	}
}

// --- WriteReplacing ---

func TestStatusWriter_WriteReplacing_RemovesSupersededAndAddsNew(t *testing.T) {
	build := &buildv1alpha1.Build{
		Name: "api", Namespace: "default",
		Status: buildv1alpha1.BuildStatus{
			Conditions: []metav1.Condition{
				{Type: "BuildFailed", Status: metav1.ConditionFalse, Reason: "BuildFailed"},
				{Type: "BuildPending", Status: metav1.ConditionFalse, Reason: "BuildPending"},
			},
		},
	}
	c := newBuildTestClient(t, build)
	w := NewStatusWriter(c, logr.Discard())

	// WriteReplacing: supersede BuildFailed and BuildPending, write BuildSuccess.
	err := w.WriteReplacing(
		context.Background(),
		build,
		[]string{"BuildFailed", "BuildPending"},
		metav1.Condition{Type: "BuildSuccess", Status: metav1.ConditionTrue, Reason: "BuildSucceeded"},
	)
	if err != nil {
		t.Fatalf("WriteReplacing: %v", err)
	}

	var got buildv1alpha1.Build
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(build), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 {
		t.Fatalf("want 1 condition after superseding 2 and adding 1, got %d: %+v",
			len(got.Status.Conditions), got.Status.Conditions)
	}
	if got.Status.Conditions[0].Type != "BuildSuccess" {
		t.Errorf("condition type = %q, want BuildSuccess", got.Status.Conditions[0].Type)
	}
}

func TestStatusWriter_WriteReplacing_PreservesUnrelatedConditions(t *testing.T) {
	build := &buildv1alpha1.Build{
		Name: "api", Namespace: "default",
		Status: buildv1alpha1.BuildStatus{
			Conditions: []metav1.Condition{
				{Type: "BuildReady", Status: metav1.ConditionTrue, Reason: "dispatched"},
				{Type: "ExternallyOwned", Status: metav1.ConditionTrue, Reason: "external"},
			},
		},
	}
	c := newBuildTestClient(t, build)
	w := NewStatusWriter(c, logr.Discard())

	err := w.WriteReplacing(
		context.Background(),
		build,
		[]string{"BuildFailed"}, // BuildReady is not superseded
		metav1.Condition{Type: "BuildSuccess", Status: metav1.ConditionTrue, Reason: "BuildSucceeded"},
	)
	if err != nil {
		t.Fatalf("WriteReplacing: %v", err)
	}

	var got buildv1alpha1.Build
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(build), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	// ExternallyOwned + BuildReady preserved, BuildSuccess added = 3
	if len(got.Status.Conditions) != 3 {
		t.Fatalf("want 3 conditions, got %d: %+v", len(got.Status.Conditions), got.Status.Conditions)
	}
}
