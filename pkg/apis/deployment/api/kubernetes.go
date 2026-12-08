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
Package api implements the Kubernetes Deployment and Service apply/teardown for ServiceUnits via server-side apply.

See also:
  - ./pkg/apis/deployment/application/service.go — orchestrates reconciliation using this provider
*/
package api

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilerrors "k8s.io/apimachinery/pkg/util/errors"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/blanketops/environments/pkg/apis/deployment/domain"
	intent "github.com/blanketops/environments/pkg/intent/deployment"
	serviceunitIntent "github.com/blanketops/environments/pkg/intent/serviceunit"
)

// K8SProvider applies and tears down the Kubernetes Deployment and Service
// objects for a single ServiceUnit via server-side apply.
type K8SProvider struct {
	Client   client.Client
	Scheme   *runtime.Scheme
	Log      logr.Logger
	Recorder events.EventRecorder
}

// NewK8SProvider constructs a K8SProvider.
func NewK8SProvider(
	c client.Client,
	scheme *runtime.Scheme,
	log logr.Logger,
	rec events.EventRecorder,
) *K8SProvider {
	return &K8SProvider{
		Client:   c,
		Scheme:   scheme,
		Log:      log,
		Recorder: rec,
	}
}

//
// Core Apply Logic
//
// Strategy dispatch (which Strategy, which Runtime) lives in
// pkg/apis/deployment/strategy — this provider only knows how to apply and
// tear down the Kubernetes objects for a single ServiceUnit.
//

// ApplyServiceUnit applies the Deployment and Service objects for a single
// ServiceUnit and reports the resulting observed state.
func (p *K8SProvider) ApplyServiceUnit(
	ctx context.Context,
	intent *intent.DeploymentIntent,
	su *serviceunitIntent.ServiceUnitIntent,
) (*domain.ServiceUnitResult, error) {
	if err := p.applyDeployment(ctx, intent, su); err != nil {
		return nil, err
	}

	if err := p.applyService(ctx, intent, su); err != nil {
		return nil, err
	}

	ready, err := p.isDeploymentReady(ctx, intent, su)
	if err != nil {
		return nil, err
	}

	phase := domain.ServiceUnitPhase("Deploying")
	if ready {
		phase = domain.ServiceUnitPhase("Ready")
	}

	return &domain.ServiceUnitResult{
		Name:               su.Name,
		Phase:              phase,
		Image:              su.Image,
		Runtime:            domain.Runtime(intent.Runtime),
		LastTransitionTime: time.Now(),
	}, nil
}

func (p *K8SProvider) applyDeployment(
	ctx context.Context,
	intent *intent.DeploymentIntent,
	su *serviceunitIntent.ServiceUnitIntent,
) error {
	deploy := &appsv1.Deployment{
		APIVersion: "apps/v1",
		Kind:       "Deployment",
		Name:       su.Name,
		Namespace:  intent.Namespace,
		Labels: map[string]string{
			"serviceUnit": su.Name,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &su.Size,
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					"serviceUnit": su.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"serviceUnit": su.Name,
					},
				},
				Spec: corev1.PodSpec{
					ImagePullSecrets: imagePullSecrets(su.ImagePullSecret),
					Containers: []corev1.Container{
						{
							Name:  su.Name,
							Image: su.Image,
							Ports: []corev1.ContainerPort{
								{ContainerPort: su.Port},
							},
						},
					},
				},
			},
		},
	}

	// Set ownerReference so Kubernetes GC reclaims the Deployment when the parent Deployment CR is deleted
	if intent.Source != nil {
		if err := controllerutil.SetControllerReference(intent.Source, deploy, p.Scheme); err != nil {
			return fmt.Errorf("set owner reference: %w", err)
		}
	}

	p.Log.Info("Applying Kubernetes Deployment", "name", su.Name)

	return p.Client.Patch(
		ctx,
		deploy,
		client.Apply, //nolint:staticcheck
		&client.PatchOptions{FieldManager: "blanketops-k8s-provider", Force: new(true)},
	)
}

func (p *K8SProvider) applyService(
	ctx context.Context,
	intent *intent.DeploymentIntent,
	su *serviceunitIntent.ServiceUnitIntent,
) error {
	svc := &corev1.Service{
		APIVersion: "v1",
		Kind:       "Service",
		Name:       su.Name,
		Namespace:  intent.Namespace,
		Spec: corev1.ServiceSpec{
			Selector: map[string]string{
				"serviceUnit": su.Name,
			},
			Ports: []corev1.ServicePort{
				{
					Port:       su.Port,
					TargetPort: intstr.FromInt(int(su.Port)),
				},
			},
		},
	}

	// Set ownerReference so Kubernetes GC reclaims the Service when the parent Deployment CR is deleted
	if intent.Source != nil {
		if err := controllerutil.SetControllerReference(intent.Source, svc, p.Scheme); err != nil {
			return fmt.Errorf("set owner reference: %w", err)
		}
	}

	p.Log.Info("Applying Kubernetes Service", "name", su.Name)

	return p.Client.Patch(
		ctx,
		svc,
		client.Apply, //nolint:staticcheck
		&client.PatchOptions{FieldManager: "blanketops-k8s-provider", Force: new(true)},
	)
}

func (p *K8SProvider) isDeploymentReady(
	ctx context.Context,
	intent *intent.DeploymentIntent,
	su *serviceunitIntent.ServiceUnitIntent,
) (bool, error) {
	var deploy appsv1.Deployment
	if err := p.Client.Get(
		ctx,
		client.ObjectKey{
			Name:      su.Name,
			Namespace: intent.Namespace,
		},
		&deploy,
	); err != nil {
		return false, err
	}

	if deploy.Spec.Replicas == nil {
		return false, nil
	}

	return deploy.Status.ReadyReplicas == *deploy.Spec.Replicas, nil
}

// Teardown deletes the Kubernetes Deployment and Service this provider
// created for each ServiceUnit in the intent. Resources now have
// ownerReferences to the parent Deployment CR, so Kubernetes GC will
// reclaim them if Teardown isn't called. Teardown provides explicit
// synchronous cleanup for determinism.
// Idempotent — a missing Deployment or Service is not an error. Attempts
// both objects for every ServiceUnit regardless of individual failures and
// aggregates errors, so one stuck object doesn't block cleanup of the rest.
func (p *K8SProvider) Teardown(
	ctx context.Context,
	deploymentIntent *intent.DeploymentIntent,
) error {
	if deploymentIntent == nil {
		return nil
	}

	var errs []error
	deleteOpts := &client.DeleteOptions{
		PropagationPolicy: ptr.To(metav1.DeletePropagationBackground),
	}

	for i := range deploymentIntent.ServiceUnits {
		su := &deploymentIntent.ServiceUnits[i]

		deploy := &appsv1.Deployment{
			Name:      su.Name,
			Namespace: deploymentIntent.Namespace,
		}
		p.Log.Info(
			"provider.teardown: deleting deployment",
			"namespace",
			deploymentIntent.Namespace,
			"name",
			su.Name,
		)
		if err := p.Client.Delete(
			ctx,
			deploy,
			deleteOpts,
		); err != nil &&
			!apierrors.IsNotFound(err) {
			errs = append(
				errs,
				fmt.Errorf("delete deployment %s/%s: %w", deploymentIntent.Namespace, su.Name, err),
			)
		}

		svc := &corev1.Service{
			Name:      su.Name,
			Namespace: deploymentIntent.Namespace,
		}
		p.Log.Info(
			"provider.teardown: deleting service",
			"namespace",
			deploymentIntent.Namespace,
			"name",
			su.Name,
		)
		if err := p.Client.Delete(ctx, svc, deleteOpts); err != nil && !apierrors.IsNotFound(err) {
			errs = append(
				errs,
				fmt.Errorf("delete service %s/%s: %w", deploymentIntent.Namespace, su.Name, err),
			)
		}
	}

	if len(errs) > 0 {
		return utilerrors.NewAggregate(errs)
	}
	return nil
}

// imagePullSecrets references the registry credential a ServiceUnit's image
// is pulled with. Returns nil when there is none, so a public image gets no
// reference at all.
func imagePullSecrets(name string) []corev1.LocalObjectReference {
	if name == "" {
		return nil
	}
	return []corev1.LocalObjectReference{{Name: name}}
}
