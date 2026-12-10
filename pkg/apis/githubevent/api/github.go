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

/*
Package api provisions the Argo Events stack (EventBus, EventSource, Sensor, RBAC) for GitHubEvent CRs.

See also:
- ./pkg/apis/githubevent/application/service.go — orchestrates reconciliation using this provider
*/
package api

import (
	"context"
	"encoding/json"
	"fmt"

	argoeventsv1alpha1 "github.com/argoproj/argo-events/pkg/apis/events/v1alpha1"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"

	"github.com/blanketops/environments/pkg/apis/githubevent/domain"
	githubeventResolution "github.com/blanketops/environments/resolution/githubevent/resolve"
)

const (
	argoEventsNamespace = "argo-events"
	fieldManager        = "githubevent-provider"
)

// githubSensorServiceAccount is the dedicated ServiceAccount the GitHub
// Sensor runs as. Scoped narrowly to GitHubEvent write access — the Sensor
// has no business touching anything else in the cluster.
const githubSensorServiceAccount = "github-sensor-sa"

// githubEventWriterRole / githubEventWriterRoleBinding name the RBAC objects
// granting the Sensor SA permission to create/patch GitHubEvent CRs.
const (
	githubEventWriterRole        = "githubevent-writer"
	githubEventWriterRoleBinding = "argo-events-githubevent-writer"
)

// GitHubProvider is the concrete Provider implementation for GitHubEvent.
// It provisions the Argo Events stack (EventBus, EventSource, Sensor) and
// the RBAC the Sensor needs to write GitHubEvent CRs.
type GitHubProvider struct {
	Client   client.Client
	Scheme   *runtime.Scheme
	Log      logr.Logger
	Recorder events.EventRecorder
}

// NewGitHubProvider constructs a GitHubProvider.
func NewGitHubProvider(
	c client.Client,
	scheme *runtime.Scheme,
	log logr.Logger,
	rec events.EventRecorder,
) *GitHubProvider {
	return &GitHubProvider{Client: c, Scheme: scheme, Log: log, Recorder: rec}
}

func eventSourceKey(crName string) string {
	return "repo-" + crName
}

func sensorNameForCR(crName string) string {
	return "github-sensor-" + crName
}

func (p *GitHubProvider) createTypedEventBus() *argoeventsv1alpha1.EventBus {
	replicas := int32(1)
	return &argoeventsv1alpha1.EventBus{
		TypeMeta: metav1.TypeMeta{
			APIVersion: argoeventsv1alpha1.SchemeGroupVersion.String(),
			Kind:       "EventBus",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "default",
			Namespace: argoEventsNamespace,
		},
		Spec: argoeventsv1alpha1.EventBusSpec{
			NATS: &argoeventsv1alpha1.NATSBus{
				Native: &argoeventsv1alpha1.NativeStrategy{Replicas: replicas},
			},
		},
	}
}

func (p *GitHubProvider) createTypedGitHubEventSource(
	spec domain.GitHubEvent,
	crName string,
) *argoeventsv1alpha1.EventSource {
	owner, repoName := spec.Repository.Owner, spec.Repository.Name

	// Use webhook secret from domain spec if provided, otherwise use defaults
	var webhookSecret *corev1.SecretKeySelector
	if spec.Webhook.SecretRef.Name != "" && spec.Webhook.SecretRef.Key != "" {
		webhookSecret = &corev1.SecretKeySelector{
			Name: spec.Webhook.SecretRef.Name,
			Key:  spec.Webhook.SecretRef.Key,
		}
	} else {
		webhookSecret = &corev1.SecretKeySelector{
			Name: "github-webhook-secret",
			Key:  "secret",
		}
	}

	return &argoeventsv1alpha1.EventSource{
		TypeMeta: metav1.TypeMeta{
			APIVersion: argoeventsv1alpha1.SchemeGroupVersion.String(),
			Kind:       "EventSource",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "github",
			Namespace: argoEventsNamespace,
		},
		Spec: argoeventsv1alpha1.EventSourceSpec{
			Github: map[string]argoeventsv1alpha1.GithubEventSource{
				eventSourceKey(crName): {
					Repositories: []argoeventsv1alpha1.OwnedRepositories{
						{Owner: owner, Names: []string{repoName}},
					},
					Events:        []string{string(spec.Type)},
					Webhook:       &argoeventsv1alpha1.WebhookContext{Endpoint: "/github", Port: "12000"},
					WebhookSecret: webhookSecret,
					Active:        true,
				},
			},
		},
	}
}

// createTypedGitHubIngress creates an Ingress for the GitHub EventSource.
// The EventSource service (github-eventsource) is created by Argo Events in argoEventsNamespace.
// This is only created if the GitHubEvent spec specifies an ingress host.
func (p *GitHubProvider) createTypedGitHubIngress(
	host string,
	crName string,
) *networkingv1.Ingress {
	pathType := networkingv1.PathTypePrefix
	return &networkingv1.Ingress{
		TypeMeta: metav1.TypeMeta{
			APIVersion: networkingv1.SchemeGroupVersion.String(),
			Kind:       "Ingress",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      "github-eventsource-" + crName,
			Namespace: argoEventsNamespace,
			Annotations: map[string]string{
				"nginx.ingress.kubernetes.io/rewrite-target": "/",
			},
		},
		Spec: networkingv1.IngressSpec{
			Rules: []networkingv1.IngressRule{
				{
					Host: host,
					IngressRuleValue: networkingv1.IngressRuleValue{
						HTTP: &networkingv1.HTTPIngressRuleValue{
							Paths: []networkingv1.HTTPIngressPath{
								{
									Path:     "/github",
									PathType: &pathType,
									Backend: networkingv1.IngressBackend{
										Service: &networkingv1.IngressServiceBackend{
											Name: "github-eventsource",
											Port: networkingv1.ServiceBackendPort{
												Number: 12000,
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}
}

// createTypedSensorServiceAccount is the identity the github-sensor Pod runs
// as. Created separately from the Role/RoleBinding so it can be referenced
// by name on the Sensor's pod template before RBAC is necessarily applied
// in the same reconcile pass — apply() is idempotent either way.
func (p *GitHubProvider) createTypedSensorServiceAccount() *corev1.ServiceAccount {
	return &corev1.ServiceAccount{
		TypeMeta: metav1.TypeMeta{
			APIVersion: corev1.SchemeGroupVersion.String(),
			Kind:       "ServiceAccount",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      githubSensorServiceAccount,
			Namespace: argoEventsNamespace,
		},
	}
}

// createTypedGitHubEventRole grants the verbs the Sensor's patch trigger needs
// against GitHubEvent in argoEventsNamespace. If GitHubEvent CRs are created
// in other namespaces, ensure equivalent permissions exist in those target
// namespaces (e.g., via a Role/RoleBinding in each target namespace or a
// ClusterRole/ClusterRoleBinding).
func (p *GitHubProvider) createTypedGitHubEventRole() *rbacv1.Role {
	return &rbacv1.Role{
		TypeMeta: metav1.TypeMeta{
			APIVersion: rbacv1.SchemeGroupVersion.String(),
			Kind:       "Role",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      githubEventWriterRole,
			Namespace: argoEventsNamespace,
		},
		Rules: []rbacv1.PolicyRule{
			{
				APIGroups: []string{"events.blanketops.dev"},
				Resources: []string{"githubevents"},
				Verbs:     []string{"get", "list", "watch", "create", "update", "patch"},
			},
		},
	}
}

func (p *GitHubProvider) createTypedGitHubEventRoleBinding() *rbacv1.RoleBinding {
	return &rbacv1.RoleBinding{
		TypeMeta: metav1.TypeMeta{
			APIVersion: rbacv1.SchemeGroupVersion.String(),
			Kind:       "RoleBinding",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      githubEventWriterRoleBinding,
			Namespace: argoEventsNamespace,
		},
		Subjects: []rbacv1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      githubSensorServiceAccount,
				Namespace: argoEventsNamespace,
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind:     "Role",
			Name:     githubEventWriterRole,
			APIGroup: "rbac.authorization.k8s.io",
		},
	}
}

// createTypedGitHubSensor builds the Sensor that watches for GitHub webhook
// deliveries and, on match, patches the target GitHubEvent CR's spec.contract
// fields. Every TriggerParameter sets DependencyName because Argo Events'
// sensor-controller validates that field even for static values.
//
// The Sensor runs as githubSensorServiceAccount so the RBAC grant applies to
// the identity executing the Kubernetes trigger.
func (p *GitHubProvider) createTypedGitHubSensor(
	spec domain.GitHubEvent,
	crNamespace string,
	crName string,
	environmentName string,
) (*argoeventsv1alpha1.Sensor, error) {
	if crNamespace == "" {
		crNamespace = argoEventsNamespace
	}

	sensorName := sensorNameForCR(crName)
	depName := "github-dep-" + crName
	basePayload := map[string]any{
		"apiVersion": "events.blanketops.dev/v1alpha1",
		"kind":       "GitHubEvent",
		"metadata": map[string]any{
			"name":      crName,
			"namespace": crNamespace,
			"labels": map[string]any{
				"environments.blanketops.dev/name": environmentName,
			},
		},
		"spec": map[string]any{
			"contract": map[string]any{},
		},
	}
	basePayloadBytes, err := json.Marshal(basePayload)
	if err != nil {
		return nil, err
	}

	return &argoeventsv1alpha1.Sensor{
		TypeMeta: metav1.TypeMeta{
			APIVersion: argoeventsv1alpha1.SchemeGroupVersion.String(),
			Kind:       "Sensor",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      sensorName,
			Namespace: argoEventsNamespace,
			Labels: map[string]string{
				"events.blanketops.dev/githubevent": crName,
			},
		},
		Spec: argoeventsv1alpha1.SensorSpec{
			Template: &argoeventsv1alpha1.Template{
				ServiceAccountName: githubSensorServiceAccount,
			},
			Dependencies: []argoeventsv1alpha1.EventDependency{{
				Name:            depName,
				EventSourceName: "github",
				EventName:       eventSourceKey(crName),
				Filters: &argoeventsv1alpha1.EventDependencyFilter{
					Data: []argoeventsv1alpha1.DataFilter{{
						Path:  "headers.X-Github-Event",
						Type:  "string",
						Value: []string{string(spec.Type)},
					}},
				},
			}},
			Triggers: []argoeventsv1alpha1.Trigger{{
				Template: &argoeventsv1alpha1.TriggerTemplate{
					Name: "github-payload",
					K8s: &argoeventsv1alpha1.StandardK8STrigger{
						Operation: "patch",
						Source: &argoeventsv1alpha1.ArtifactLocation{
							Resource: &argoeventsv1alpha1.K8SResource{Value: basePayloadBytes},
						},
						Parameters: []argoeventsv1alpha1.TriggerParameter{
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									DataTemplate:   `{{ index (index .Input.headers "X-Github-Event") 0 }}`,
								},
								Dest: "spec.contract.eventType",
							},
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									DataTemplate:   `{{ index (index .Input.headers "X-Github-Delivery") 0 }}`,
								},
								Dest: "spec.contract.eventId",
							},
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									DataKey:        "body.repository.full_name",
								},
								Dest: "spec.contract.repository",
							},
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									DataKey:        "body.ref",
								},
								Dest: "spec.contract.ref",
							},
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									DataKey:        "body.after",
								},
								Dest: "spec.contract.commitSHA",
							},
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									DataKey:        "body.sender.login",
								},
								Dest: "spec.contract.actor",
							},
							{
								Src: &argoeventsv1alpha1.TriggerParameterSource{
									DependencyName: depName,
									Value:          &crName,
								},
								Dest: "spec.contract.githubEventRef",
							},
						},
					},
				},
			}},
		},
	}, nil
}

// Ensure provisions or reconciles the Argo Events stack — plus the RBAC the
// Sensor needs — for the GitHubEvent CR.
//
// Ensure does NOT wait for a webhook delivery. Infrastructure provisioning
// completing successfully is signaled via Triggered=true — the actual
// payload-received outcome is written later by the observer/reconcile path
// that detects the Sensor's patch on this CR's own spec.contract.
func (p *GitHubProvider) Ensure(
	ctx context.Context,
	resolved *githubeventResolution.ResolvedGitHubEvent,
	spec domain.GitHubEvent,
) (domain.GitHubEventResult, error) {
	res := domain.GitHubEventResult{
		Success: false,
		Message: "",
	}

	if resolved == nil || resolved.Event == nil {
		err := fmt.Errorf("ensure infrastructure: resolved GitHubEvent is nil")
		res.Message = err.Error()
		return res, err
	}
	if resolved.Event.Name == "" {
		err := fmt.Errorf("ensure infrastructure: GitHubEvent name is empty")
		res.Message = err.Error()
		return res, err
	}

	cr := resolved.Event
	p.Log.Info(
		"provider.evaluate: starting orchestration",
		"githubevent", client.ObjectKeyFromObject(cr).String(),
		"eventType", spec.Type,
	)

	// ------------------------------------------------
	// Stage 1: Build the typed objects.
	// ------------------------------------------------
	bus := p.createTypedEventBus()
	src := p.createTypedGitHubEventSource(spec, cr.Name)
	sa := p.createTypedSensorServiceAccount()
	role := p.createTypedGitHubEventRole()
	roleBinding := p.createTypedGitHubEventRoleBinding()

	sensor, err := p.createTypedGitHubSensor(
		spec,
		cr.Namespace,
		cr.Name,
		cr.Labels["environments.blanketops.dev/name"],
	)
	if err != nil {
		res.Message = err.Error()
		return res, err
	}

	// Create Ingress if host is specified in the GitHubEvent spec
	var ingress *networkingv1.Ingress
	if spec.IngressHost != "" {
		ingress = p.createTypedGitHubIngress(spec.IngressHost, cr.Name)
	}

	// ------------------------------------------------
	// Stage 2: Apply each object via Server-Side Apply. No owner references
	// are set — EventBus, EventSource, and the RBAC trio (sa/role/roleBinding)
	// are shared across GitHubEvent CRs, and the Sensor lives in
	// argoEventsNamespace while cr can live in another namespace. Teardown
	// deletes the Sensor explicitly by its deterministic name.
	//
	// RBAC and the EventSource land before the Sensor so the ServiceAccount
	// and event source entry exist when the Sensor starts. First failure aborts.
	// ------------------------------------------------
	objs := []client.Object{bus, sa, role, roleBinding, src, sensor}
	if ingress != nil {
		objs = append(objs, ingress)
	}
	for _, obj := range objs {
		if err := p.apply(ctx, obj); err != nil {
			p.Log.Error(
				err,
				"ensure: failed applying object",
				"kind",
				p.objectKind(obj),
				"name",
				obj.GetName(),
			)
			res.Message = err.Error()
			return res, err
		}
	}

	// ------------------------------------------------
	// Infrastructure ensured — return intent result.
	//
	// Triggered=true mirrors Run(): the ingress infrastructure was
	// successfully created or already existed. Success stays false — this
	// only confirms infrastructure is ready, not that a payload arrived.
	// ------------------------------------------------
	res.Success = true
	res.Triggered = true        // Infrastructure is ready
	res.PayloadRecieved = false // NOTHING arrived yet
	res.Message = "GitHubEvent infrastructure provisioned"

	p.Log.Info(
		"provider.ensure: orchestration complete",
		"githubevent", cr.Name,
		"sensor", sensor.Name,
	)

	return res, nil
}

func (p *GitHubProvider) objectKind(obj client.Object) string {
	if obj == nil {
		return ""
	}
	if kind := obj.GetObjectKind().GroupVersionKind().Kind; kind != "" {
		return kind
	}
	if p.Scheme != nil {
		if gvk, err := apiutil.GVKForObject(obj, p.Scheme); err == nil && gvk.Kind != "" {
			return gvk.Kind
		}
	}
	return fmt.Sprintf("%T", obj)
}

func (p *GitHubProvider) apply(ctx context.Context, obj client.Object) error {
	// Special handling for EventSource: merge with existing entries
	if es, ok := obj.(*argoeventsv1alpha1.EventSource); ok {
		return p.applyEventSource(ctx, es)
	}

	p.Log.V(1).Info(
		"apply: server-side apply",
		"kind",
		p.objectKind(obj),
		"name",
		obj.GetName(),
	)
	//nolint:staticcheck // client.Apply is deprecated but still functional; migration to ApplyConfiguration is complex
	return p.Client.Patch(
		ctx,
		obj,
		client.Apply,
		client.FieldOwner(fieldManager),
		client.ForceOwnership,
	)
}

// applyEventSource fetches existing EventSource, merges the new entry, and applies.
func (p *GitHubProvider) applyEventSource(ctx context.Context, es *argoeventsv1alpha1.EventSource) error {
	key := client.ObjectKeyFromObject(es)
	existing := &argoeventsv1alpha1.EventSource{}
	err := p.Client.Get(ctx, key, existing)
	if client.IgnoreNotFound(err) != nil {
		return err
	}

	// Merge entries
	if existing.Spec.Github == nil {
		existing.Spec.Github = make(map[string]argoeventsv1alpha1.GithubEventSource)
	}
	for k, v := range es.Spec.Github {
		existing.Spec.Github[k] = v
	}

	// Ensure name/namespace/TypeMeta are set for server-side apply
	existing.Name = key.Name
	existing.Namespace = key.Namespace
	existing.TypeMeta = metav1.TypeMeta{
		APIVersion: argoeventsv1alpha1.SchemeGroupVersion.String(),
		Kind:       "EventSource",
	}

	//nolint:staticcheck // client.Apply is deprecated but still functional; migration to ApplyConfiguration is complex
	return p.Client.Patch(
		ctx,
		existing,
		client.Apply,
		client.FieldOwner(fieldManager),
		client.ForceOwnership,
	)
}

// Teardown deletes the per-CR Sensor associated with this GitHubEvent.
//
// EventBus, EventSource, the Sensor ServiceAccount, and its RBAC are shared
// across GitHubEvent CRs and are intentionally left intact so deleting one
// GitHubEvent does not break active triggers for others.
//
// Teardown is idempotent: a missing Sensor is treated as success.
func (p *GitHubProvider) Teardown(
	ctx context.Context,
	resolved *githubeventResolution.ResolvedGitHubEvent,
) error {
	if resolved == nil || resolved.Event == nil {
		return fmt.Errorf("teardown sensor: resolved GitHubEvent is nil")
	}
	if resolved.Event.Name == "" {
		return fmt.Errorf("teardown sensor: GitHubEvent name is empty")
	}

	cr := resolved.Event
	sensorName := sensorNameForCR(cr.Name)

	sensor := &argoeventsv1alpha1.Sensor{
		ObjectMeta: metav1.ObjectMeta{
			Name:      sensorName,
			Namespace: argoEventsNamespace,
		},
	}

	p.Log.Info(
		"provider.teardown: deleting sensor",
		"githubevent", client.ObjectKeyFromObject(cr).String(),
		"sensor", sensorName,
		"namespace", argoEventsNamespace,
	)

	propagation := metav1.DeletePropagationBackground
	err := p.Client.Delete(ctx, sensor, &client.DeleteOptions{
		PropagationPolicy: &propagation,
	})
	if err != nil && !apierrors.IsNotFound(err) {
		p.Log.Error(err, "provider.teardown: failed deleting sensor", "sensor", sensorName)
		return fmt.Errorf("delete sensor %s: %w", sensorName, err)
	}

	if apierrors.IsNotFound(err) {
		p.Log.V(1).Info("provider.teardown: sensor already absent", "sensor", sensorName)
	}

	return nil
}
