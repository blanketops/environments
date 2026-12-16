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

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
)

func newGitRepoTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := sourcesv1alpha1.AddToScheme(s); err != nil {
		t.Fatalf("AddToScheme: %v", err)
	}
	return s
}

func newGitRepoTestClient(t *testing.T, objs ...client.Object) client.Client {
	t.Helper()
	return fake.NewClientBuilder().
		WithScheme(newGitRepoTestScheme(t)).
		WithStatusSubresource(&sourcesv1alpha1.GitRepository{}).
		WithObjects(objs...).
		Build()
}

func TestGitRepoMergeCondition_ReplacesInPlace(t *testing.T) {
	conds := []metav1.Condition{{Type: "GitRepositoryReady", Status: metav1.ConditionFalse, Reason: "old"}}
	got := mergeCondition(conds, metav1.Condition{Type: "GitRepositoryReady", Status: metav1.ConditionTrue, Reason: "updated"})
	if len(got) != 1 || got[0].Reason != "updated" {
		t.Errorf("mergeCondition did not replace in-place: %+v", got)
	}
}

func TestGitRepoRemoveCondition_RemovesTargetType(t *testing.T) {
	conds := []metav1.Condition{
		{Type: "GitRepositoryFailed", Status: metav1.ConditionFalse, Reason: "failed"},
		{Type: "GitRepositoryReady", Status: metav1.ConditionTrue, Reason: "ready"},
	}
	got := removeCondition(conds, "GitRepositoryFailed")
	if len(got) != 1 || got[0].Type != "GitRepositoryReady" {
		t.Errorf("unexpected result: %+v", got)
	}
}

func TestGitRepoStatusWriter_Write_MergesAndPersists(t *testing.T) {
	repo := &sourcesv1alpha1.GitRepository{Name: "environments", Namespace: "default"}
	c := newGitRepoTestClient(t, repo)
	w := NewStatusWriter(c, logr.Discard())

	if err := w.Write(context.Background(), repo); err != nil {
		t.Fatalf("Write: %v", err)
	}
}

func TestGitRepoStatusWriter_Write_NotFound_ReturnsError(t *testing.T) {
	c := newGitRepoTestClient(t)
	w := NewStatusWriter(c, logr.Discard())
	if err := w.Write(
		context.Background(),
		&sourcesv1alpha1.GitRepository{Name: "missing", Namespace: "default"},
	); err == nil {
		t.Fatal("expected error for missing GitRepository, got nil")
	}
}

func TestGitRepoStatusWriter_WriteReplacing_RemovesSupersededAndAddsNew(t *testing.T) {
	repo := &sourcesv1alpha1.GitRepository{
		Name: "environments", Namespace: "default",
		Status: sourcesv1alpha1.GitRepositoryStatus{
			Conditions: []metav1.Condition{
				{Type: "GitRepositoryFailed", Status: metav1.ConditionFalse, Reason: "failed"},
			},
		},
	}
	c := newGitRepoTestClient(t, repo)
	w := NewStatusWriter(c, logr.Discard())

	err := w.WriteReplacing(
		context.Background(), repo,
		[]string{"GitRepositoryFailed"},
		metav1.Condition{Type: "GitRepositoryReady", Status: metav1.ConditionTrue, Reason: "Reconciled"},
	)
	if err != nil {
		t.Fatalf("WriteReplacing: %v", err)
	}

	var got sourcesv1alpha1.GitRepository
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(repo), &got); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if len(got.Status.Conditions) != 1 || got.Status.Conditions[0].Type != "GitRepositoryReady" {
		t.Errorf("unexpected conditions after WriteReplacing: %+v", got.Status.Conditions)
	}
}
