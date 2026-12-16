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
	"github.com/blanketops/environments/pkg/apis/deployment/domain"
)

// --- buildCondition ---

func TestBuildCondition_RunError_YieldsDeploymentFailed(t *testing.T) {
	runErr := errors.New("cluster unreachable")
	cond, superseded, ok := buildCondition(nil, runErr, logr.Discard())

	if !ok {
		t.Fatal("ok = false, want true for a run error")
	}
	if cond.Type != "DeploymentFailed" {
		t.Errorf("Type = %q, want DeploymentFailed", cond.Type)
	}
	if cond.Status != metav1.ConditionFalse {
		t.Errorf("Status = %q, want False", cond.Status)
	}
	if cond.Message != runErr.Error() {
		t.Errorf("Message = %q, want %q", cond.Message, runErr.Error())
	}
	wantSuperseded := []string{"DeploymentReady", "DeploymentReconciling", "DeploymentPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildCondition_PhaseReady_YieldsDeploymentReady(t *testing.T) {
	result := &domain.DeploymentResult{Phase: domain.DeploymentPhaseReady, Message: "all units up"}
	cond, superseded, ok := buildCondition(result, nil, logr.Discard())

	if !ok {
		t.Fatal("ok = false, want true for a ready result")
	}
	if cond.Type != "DeploymentReady" {
		t.Errorf("Type = %q, want DeploymentReady", cond.Type)
	}
	if cond.Status != metav1.ConditionTrue {
		t.Errorf("Status = %q, want True", cond.Status)
	}
	wantSuperseded := []string{"DeploymentFailed", "DeploymentReconciling", "DeploymentPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildCondition_PhaseFailed_YieldsDeploymentFailed(t *testing.T) {
	result := &domain.DeploymentResult{Phase: domain.DeploymentPhaseFailed, Message: "strategy error"}
	cond, superseded, ok := buildCondition(result, nil, logr.Discard())

	if !ok {
		t.Fatal("ok = false, want true for a failed phase")
	}
	if cond.Type != "DeploymentFailed" {
		t.Errorf("Type = %q, want DeploymentFailed", cond.Type)
	}
	if cond.Status != metav1.ConditionFalse {
		t.Errorf("Status = %q, want False", cond.Status)
	}
	wantSuperseded := []string{"DeploymentReady", "DeploymentReconciling", "DeploymentPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildCondition_InProgressPhase_YieldsDeploymentReconciling(t *testing.T) {
	result := &domain.DeploymentResult{Phase: domain.DeploymentPhaseDeploying, Message: "rolling out"}
	cond, superseded, ok := buildCondition(result, nil, logr.Discard())

	if !ok {
		t.Fatal("ok = false, want true for an in-progress phase")
	}
	if cond.Type != "DeploymentReconciling" {
		t.Errorf("Type = %q, want DeploymentReconciling", cond.Type)
	}
	if cond.Status != metav1.ConditionUnknown {
		t.Errorf("Status = %q, want Unknown", cond.Status)
	}
	// Reconciling supersedes Failed and Pending but deliberately preserves Ready.
	wantSuperseded := []string{"DeploymentFailed", "DeploymentPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildCondition_NilResultAndNilError_WritesNothing(t *testing.T) {
	_, _, ok := buildCondition(nil, nil, logr.Discard())
	if ok {
		t.Error("ok = true, want false when both result and runErr are nil")
	}
}

// --- mergeCondition and removeCondition ---

func TestDeploymentMergeCondition_ReplacesInPlace(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "DeploymentFailed", Status: metav1.ConditionFalse, Reason: "old"},
		{Type: "Other", Status: metav1.ConditionTrue, Reason: "unrelated"},
	}
	got := mergeCondition(conds, metav1.Condition{
		Type: "DeploymentFailed", Status: metav1.ConditionFalse, Reason: "updated",
	})
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	for _, c := range got {
		if c.Type == "DeploymentFailed" && c.Reason != "updated" {
			t.Errorf("DeploymentFailed not updated in-place: %+v", c)
		}
	}
}

func TestDeploymentRemoveCondition_RemovesTargetType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "DeploymentFailed", Status: metav1.ConditionFalse, Reason: "failed"},
		{Type: "DeploymentReady", Status: metav1.ConditionTrue, Reason: "ready"},
	}
	got := removeCondition(conds, "DeploymentFailed")
	if len(got) != 1 || got[0].Type != "DeploymentReady" {
		t.Errorf("unexpected result after remove: %+v", got)
	}
}

func TestDeploymentRemoveCondition_NoOpForAbsentType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "DeploymentReady", Status: metav1.ConditionTrue, Reason: "ready"},
	}
	got := removeCondition(conds, "DeploymentFailed")
	if len(got) != 1 {
		t.Errorf("removeCondition removed something it should not: %+v", got)
	}
}

// --- WriteDeploymentResult ---

func newDeploymentTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := env1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newDeploymentTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newDeploymentTestScheme(t)).
		WithStatusSubresource(&env1alpha1.Deployment{}).
		WithObjects(objs...).
		Build()
}

func TestWriteDeploymentResult_RunError_WritesDeploymentFailed(t *testing.T) {
	depl := &env1alpha1.Deployment{Name: "web", Namespace: "default"}
	c := newDeploymentTestClient(t, depl)
	w := NewStatusWriter(c, logr.Discard())

	if err := w.WriteDeploymentResult(context.Background(), depl, nil, errors.New("apply failed")); err != nil {
		t.Fatalf("WriteDeploymentResult: %v", err)
	}

	var got env1alpha1.Deployment
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(depl), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "DeploymentFailed" {
		t.Errorf("unexpected conditions: %+v", got.Status.Conditions)
	}
}

func TestWriteDeploymentResult_ReadyPhase_WritesDeploymentReady(t *testing.T) {
	depl := &env1alpha1.Deployment{Name: "web", Namespace: "default"}
	c := newDeploymentTestClient(t, depl)
	w := NewStatusWriter(c, logr.Discard())

	result := &domain.DeploymentResult{Phase: domain.DeploymentPhaseReady, Message: "all units up"}
	if err := w.WriteDeploymentResult(context.Background(), depl, result, nil); err != nil {
		t.Fatalf("WriteDeploymentResult: %v", err)
	}

	var got env1alpha1.Deployment
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(depl), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "DeploymentReady" {
		t.Errorf("unexpected conditions: %+v", got.Status.Conditions)
	}
}

func TestWriteDeploymentResult_NilResultAndNilError_WritesNothing(t *testing.T) {
	depl := &env1alpha1.Deployment{Name: "web", Namespace: "default"}
	c := newDeploymentTestClient(t, depl)
	w := NewStatusWriter(c, logr.Discard())

	if err := w.WriteDeploymentResult(context.Background(), depl, nil, nil); err != nil {
		t.Fatalf("WriteDeploymentResult: %v", err)
	}

	var got env1alpha1.Deployment
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(depl), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 0 {
		t.Errorf("expected no conditions, got: %+v", got.Status.Conditions)
	}
}

func TestWriteDeploymentResult_SupersedesPriorCondition(t *testing.T) {
	depl := &env1alpha1.Deployment{
		Name: "web", Namespace: "default",
		Status: env1alpha1.DeploymentStatus{
			Conditions: []metav1.Condition{
				{Type: "DeploymentFailed", Status: metav1.ConditionFalse, Reason: "DeploymentFailed"},
			},
		},
	}
	c := newDeploymentTestClient(t, depl)
	w := NewStatusWriter(c, logr.Discard())

	result := &domain.DeploymentResult{Phase: domain.DeploymentPhaseReady, Message: "recovered"}
	if err := w.WriteDeploymentResult(context.Background(), depl, result, nil); err != nil {
		t.Fatalf("WriteDeploymentResult: %v", err)
	}

	var got env1alpha1.Deployment
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(depl), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	// DeploymentReady added, DeploymentFailed superseded → 1 condition
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "DeploymentReady" {
		t.Errorf("expected only DeploymentReady, got: %+v", got.Status.Conditions)
	}
}
