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

package test

import (
	"context"
	"encoding/json"
	"testing"

	api "github.com/blanketops/environments/pkg/apis/githubevent/api"

	argoeventsv1alpha1 "github.com/argoproj/argo-events/pkg/apis/events/v1alpha1"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	eventsv1alpha1 "github.com/blanketops/environments-api/api/events/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/githubevent/domain"
	githubeventResolution "github.com/blanketops/environments/resolution/githubevent/resolve"
)

// Local mirrors of unexported constants from api/github.go.
// These values are stable — changing them in production is a breaking change.
const (
	argoEventsNamespace          = "argo-events"
	githubSensorServiceAccount   = "github-sensor-sa"
	githubEventWriterRole        = "githubevent-writer"
	githubEventWriterRoleBinding = "argo-events-githubevent-writer"
)

// sensorNameForCR mirrors the naming convention in api/github.go.
func sensorNameForCR(crName string) string { return "github-sensor-" + crName }

// eventSourceKey mirrors the naming convention in api/github.go.
func eventSourceKey(crName string) string { return "repo-" + crName }

func newGitHubEventTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{
		corev1.AddToScheme,
		rbacv1.AddToScheme,
		argoeventsv1alpha1.AddToScheme,
		eventsv1alpha1.AddToScheme,
	} {
		if err := add(scheme); err != nil {
			t.Fatalf("AddToScheme: %v", err)
		}
	}
	return scheme
}

func TestGitHubProvider_Ensure_SetsNoOwnerReferences(t *testing.T) {
	scheme := newGitHubEventTestScheme(t)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	p := api.NewGitHubProvider(c, scheme, logr.Discard(), nil)

	cr := &eventsv1alpha1.GitHubEvent{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "my-event",
			Namespace: "default",
			UID:       "test-uid",
		},
	}
	resolved := &githubeventResolution.ResolvedGitHubEvent{Event: cr}
	spec := domain.GitHubEvent{
		Type:       domain.EventPush,
		Repository: domain.Repository{Owner: "acme", Name: "widgets"},
	}

	if _, err := p.Ensure(context.Background(), resolved, spec); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	var sensor argoeventsv1alpha1.Sensor
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: sensorNameForCR("my-event"), Namespace: argoEventsNamespace,
	}, &sensor); err != nil {
		t.Fatalf("get sensor: %v", err)
	}
	if len(sensor.OwnerReferences) != 0 {
		t.Errorf(
			"sensor.OwnerReferences = %+v, want none (cross-namespace CR/Sensor, cleaned up by Teardown instead)",
			sensor.OwnerReferences,
		)
	}

	var src argoeventsv1alpha1.EventSource
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: "github", Namespace: argoEventsNamespace,
	}, &src); err != nil {
		t.Fatalf("get eventsource: %v", err)
	}
	if len(src.OwnerReferences) != 0 {
		t.Errorf(
			"EventSource (shared singleton) OwnerReferences = %+v, want none",
			src.OwnerReferences,
		)
	}

	var sa corev1.ServiceAccount
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: githubSensorServiceAccount, Namespace: argoEventsNamespace,
	}, &sa); err != nil {
		t.Fatalf("get serviceaccount: %v", err)
	}
	if len(sa.OwnerReferences) != 0 {
		t.Errorf(
			"ServiceAccount (shared singleton) OwnerReferences = %+v, want none",
			sa.OwnerReferences,
		)
	}

	var role rbacv1.Role
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: githubEventWriterRole, Namespace: argoEventsNamespace,
	}, &role); err != nil {
		t.Fatalf("get role: %v", err)
	}
	if len(role.OwnerReferences) != 0 {
		t.Errorf("Role (shared singleton) OwnerReferences = %+v, want none", role.OwnerReferences)
	}

	var roleBinding rbacv1.RoleBinding
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: githubEventWriterRoleBinding, Namespace: argoEventsNamespace,
	}, &roleBinding); err != nil {
		t.Fatalf("get rolebinding: %v", err)
	}
	if len(roleBinding.OwnerReferences) != 0 {
		t.Errorf(
			"RoleBinding (shared singleton) OwnerReferences = %+v, want none",
			roleBinding.OwnerReferences,
		)
	}
}

func TestGitHubProvider_Ensure_SensorPayloadHasEnvironmentLabelAndTargetNamespace(t *testing.T) {
	scheme := newGitHubEventTestScheme(t)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	p := api.NewGitHubProvider(c, scheme, logr.Discard(), nil)

	cr := &eventsv1alpha1.GitHubEvent{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "push-main-001",
			Namespace: "team-payments",
			Labels: map[string]string{
				"environments.blanketops.dev/name": "environment-sample",
			},
		},
	}
	resolved := &githubeventResolution.ResolvedGitHubEvent{Event: cr}
	spec := domain.GitHubEvent{
		Type:       domain.EventPush,
		Repository: domain.Repository{Owner: "ntlaletsi70", Name: "for-kaniko-app-test"},
	}

	if _, err := p.Ensure(context.Background(), resolved, spec); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	var sensor argoeventsv1alpha1.Sensor
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: sensorNameForCR("push-main-001"), Namespace: argoEventsNamespace,
	}, &sensor); err != nil {
		t.Fatalf("get sensor: %v", err)
	}

	if len(sensor.Spec.Triggers) == 0 {
		t.Fatal("sensor has no triggers")
	}
	trigger := sensor.Spec.Triggers[0]
	if trigger.Template == nil || trigger.Template.K8s == nil ||
		trigger.Template.K8s.Source == nil || trigger.Template.K8s.Source.Resource == nil {
		t.Fatal("sensor trigger missing K8s source resource")
	}

	var payload map[string]any
	if err := json.Unmarshal(trigger.Template.K8s.Source.Resource.Value, &payload); err != nil {
		t.Fatalf("unmarshal payload: %v", err)
	}

	metadata, ok := payload["metadata"].(map[string]any)
	if !ok {
		t.Fatal("payload missing metadata")
	}
	if ns, _ := metadata["namespace"].(string); ns != "team-payments" {
		t.Errorf("payload metadata.namespace = %q, want %q", ns, "team-payments")
	}

	labels, ok := metadata["labels"].(map[string]any)
	if !ok {
		t.Fatal("payload metadata missing labels")
	}
	envLabel, ok := labels["environments.blanketops.dev/name"].(string)
	if !ok {
		t.Fatal("payload labels missing environments.blanketops.dev/name")
	}
	if envLabel != "environment-sample" {
		t.Errorf("payload label environments.blanketops.dev/name = %q, want %q", envLabel, "environment-sample")
	}
}

func TestGitHubProvider_Ensure_PreservesExistingEventSourceEntries(t *testing.T) {
	scheme := newGitHubEventTestScheme(t)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	p := api.NewGitHubProvider(c, scheme, logr.Discard(), nil)

	cr1 := &eventsv1alpha1.GitHubEvent{
		ObjectMeta: metav1.ObjectMeta{Name: "push-main", Namespace: "ns-a"},
	}
	cr2 := &eventsv1alpha1.GitHubEvent{
		ObjectMeta: metav1.ObjectMeta{Name: "pr-main", Namespace: "ns-b"},
	}

	if _, err := p.Ensure(
		context.Background(),
		&githubeventResolution.ResolvedGitHubEvent{Event: cr1},
		domain.GitHubEvent{
			Type:       domain.EventPush,
			Repository: domain.Repository{Owner: "acme", Name: "service-a"},
		},
	); err != nil {
		t.Fatalf("Ensure cr1: %v", err)
	}

	if _, err := p.Ensure(
		context.Background(),
		&githubeventResolution.ResolvedGitHubEvent{Event: cr2},
		domain.GitHubEvent{
			Type:       domain.EventPullRequest,
			Repository: domain.Repository{Owner: "acme", Name: "service-b"},
		},
	); err != nil {
		t.Fatalf("Ensure cr2: %v", err)
	}

	var src argoeventsv1alpha1.EventSource
	if err := c.Get(context.Background(), client.ObjectKey{
		Name: "github", Namespace: argoEventsNamespace,
	}, &src); err != nil {
		t.Fatalf("get eventsource: %v", err)
	}

	if _, ok := src.Spec.Github[eventSourceKey("push-main")]; !ok {
		t.Errorf("EventSource missing entry %q after second Ensure", eventSourceKey("push-main"))
	}
	if _, ok := src.Spec.Github[eventSourceKey("pr-main")]; !ok {
		t.Errorf("EventSource missing entry %q after second Ensure", eventSourceKey("pr-main"))
	}
}

func TestGitHubProvider_Teardown_DeletesSensorIdempotently(t *testing.T) {
	scheme := newGitHubEventTestScheme(t)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	p := api.NewGitHubProvider(c, scheme, logr.Discard(), nil)

	cr := &eventsv1alpha1.GitHubEvent{
		ObjectMeta: metav1.ObjectMeta{Name: "my-event", Namespace: "default"},
	}
	resolved := &githubeventResolution.ResolvedGitHubEvent{Event: cr}
	spec := domain.GitHubEvent{
		Type:       domain.EventPush,
		Repository: domain.Repository{Owner: "acme", Name: "widgets"},
	}

	if _, err := p.Ensure(context.Background(), resolved, spec); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	if err := p.Teardown(context.Background(), resolved); err != nil {
		t.Fatalf("Teardown (first call): %v", err)
	}

	var sensor argoeventsv1alpha1.Sensor
	err := c.Get(context.Background(), client.ObjectKey{
		Name: sensorNameForCR("my-event"), Namespace: argoEventsNamespace,
	}, &sensor)
	if !apierrors.IsNotFound(err) {
		t.Fatalf("get sensor after Teardown err = %v, want NotFound", err)
	}

	// Second teardown on already-deleted sensor should be a no-op success.
	if err := p.Teardown(context.Background(), resolved); err != nil {
		t.Fatalf("Teardown (idempotent second call): %v", err)
	}
}
