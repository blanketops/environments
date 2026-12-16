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

	networksv1alpha1 "github.com/blanketops/environments-api/api/networks/v1alpha1"
)

func newDomainTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := networksv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newDomainTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newDomainTestScheme(t)).
		WithStatusSubresource(&networksv1alpha1.Domain{}).
		WithObjects(objs...).
		Build()
}

func TestDomainMergeCondition_ReplacesInPlace(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "DomainReady", Status: metav1.ConditionFalse, Reason: "old"},
	}
	got := mergeCondition(conds, metav1.Condition{Type: "DomainReady", Status: metav1.ConditionTrue, Reason: "updated"})
	if len(got) != 1 || got[0].Reason != "updated" {
		t.Errorf("mergeCondition did not replace in-place: %+v", got)
	}
}

func TestDomainMergeCondition_AppendsNew(t *testing.T) {
	conds := []metav1.Condition{{Type: "A", Status: metav1.ConditionTrue, Reason: "a"}}
	got := mergeCondition(conds, metav1.Condition{Type: "B", Status: metav1.ConditionTrue, Reason: "b"})
	if len(got) != 2 {
		t.Fatalf("want 2 conditions, got %d", len(got))
	}
}

func TestDomainStatusWriter_Write_MergesAndPersists(t *testing.T) {
	cr := &networksv1alpha1.Domain{Name: "api.example.com", Namespace: "default"}
	c := newDomainTestClient(t, cr)
	w := NewStatusWriter(c, logr.Discard())

	cond := metav1.Condition{Type: "DomainReady", Status: metav1.ConditionTrue, Reason: "Provisioned"}
	if err := w.Write(context.Background(), cr, cond); err != nil {
		t.Fatalf("Write: %v", err)
	}

	var got networksv1alpha1.Domain
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(cr), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "DomainReady" {
		t.Errorf("unexpected conditions: %+v", got.Status.Conditions)
	}
}

func TestDomainStatusWriter_Write_NotFound_ReturnsError(t *testing.T) {
	c := newDomainTestClient(t)
	w := NewStatusWriter(c, logr.Discard())
	err := w.Write(
		context.Background(),
		&networksv1alpha1.Domain{Name: "missing", Namespace: "default"},
		metav1.Condition{Type: "X", Status: metav1.ConditionTrue, Reason: "X"},
	)
	if err == nil {
		t.Fatal("expected error for missing Domain, got nil")
	}
}
