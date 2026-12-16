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

	eventsv1alpha1 "github.com/blanketops/environments-api/api/events/v1alpha1"
)

func newGitHubEventTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := eventsv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newGitHubEventTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newGitHubEventTestScheme(t)).
		WithStatusSubresource(&eventsv1alpha1.GitHubEvent{}).
		WithObjects(objs...).
		Build()
}

func TestGitHubEventMergeCondition_ReplacesInPlace(t *testing.T) {
	conds := []metav1.Condition{{Type: "GitHubEventReady", Status: metav1.ConditionFalse, Reason: "old"}}
	got := mergeCondition(conds, metav1.Condition{Type: "GitHubEventReady", Status: metav1.ConditionTrue, Reason: "updated"})
	if len(got) != 1 || got[0].Reason != "updated" {
		t.Errorf("mergeCondition did not replace in-place: %+v", got)
	}
}

func TestGitHubEventRemoveCondition_RemovesTargetType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "GitHubEventFailed", Status: metav1.ConditionFalse, Reason: "failed"},
		{Type: "GitHubEventReady", Status: metav1.ConditionTrue, Reason: "ready"},
	}
	got := removeCondition(conds, "GitHubEventFailed")
	if len(got) != 1 || got[0].Type != "GitHubEventReady" {
		t.Errorf("unexpected result: %+v", got)
	}
}

func TestGitHubEventStatusWriter_Write_MergesAndPersists(t *testing.T) {
	gh := &eventsv1alpha1.GitHubEvent{Name: "pr-trigger", Namespace: "default"}
	c := newGitHubEventTestClient(t, gh)
	w := NewStatusWriter(c, logr.Discard())

	cond := metav1.Condition{Type: "GitHubEventReady", Status: metav1.ConditionTrue, Reason: "Triggered"}
	if err := w.Write(context.Background(), gh, cond); err != nil {
		t.Fatalf("Write: %v", err)
	}

	var got eventsv1alpha1.GitHubEvent
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(gh), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "GitHubEventReady" {
		t.Errorf("unexpected conditions: %+v", got.Status.Conditions)
	}
}

func TestGitHubEventStatusWriter_Write_NotFound_ReturnsError(t *testing.T) {
	c := newGitHubEventTestClient(t)
	w := NewStatusWriter(c, logr.Discard())
	err := w.Write(
		context.Background(),
		&eventsv1alpha1.GitHubEvent{Name: "missing", Namespace: "default"},
		metav1.Condition{Type: "X", Status: metav1.ConditionTrue, Reason: "X"},
	)
	if err == nil {
		t.Fatal("expected error for missing GitHubEvent, got nil")
	}
}

func TestGitHubEventStatusWriter_WriteReplacing_RemovesSupersededAndAddsNew(t *testing.T) {
	gh := &eventsv1alpha1.GitHubEvent{
		Name: "pr-trigger", Namespace: "default",
		Status: eventsv1alpha1.GitHubEventStatus{
			Conditions: []metav1.Condition{
				{Type: "GitHubEventFailed", Status: metav1.ConditionFalse, Reason: "failed"},
			},
		},
	}
	c := newGitHubEventTestClient(t, gh)
	w := NewStatusWriter(c, logr.Discard())

	err := w.WriteReplacing(
		context.Background(), gh,
		[]string{"GitHubEventFailed"},
		metav1.Condition{Type: "GitHubEventReady", Status: metav1.ConditionTrue, Reason: "Triggered"},
	)
	if err != nil {
		t.Fatalf("WriteReplacing: %v", err)
	}

	var got eventsv1alpha1.GitHubEvent
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(gh), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "GitHubEventReady" {
		t.Errorf("unexpected conditions after WriteReplacing: %+v", got.Status.Conditions)
	}
}
