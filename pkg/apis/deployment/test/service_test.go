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
	"errors"
	"strings"
	"testing"

	application "github.com/blanketops/environments/pkg/apis/deployment/application"

	"github.com/go-logr/logr"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	environmentv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	commoncontractv1 "github.com/blanketops/environments-contract/blanketops/common/v1"
	"github.com/blanketops/environments/pkg/apis/deployment/api"
	"github.com/blanketops/environments/pkg/apis/deployment/domain"
	"github.com/blanketops/environments/pkg/apis/deployment/reconcile"
	"github.com/blanketops/environments/pkg/apis/deployment/strategy"
	intent "github.com/blanketops/environments/pkg/intent/deployment"
	deploymentResolution "github.com/blanketops/environments/resolution/deployment/resolve"
	serviceunitResolution "github.com/blanketops/environments/resolution/serviceunit/resolve"
)

func newServiceTestScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	scheme := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{
		environmentv1alpha1.AddToScheme,
		appsv1.AddToScheme,
		corev1.AddToScheme,
	} {
		if err := add(scheme); err != nil {
			t.Fatalf("AddToScheme: %v", err)
		}
	}
	return scheme
}

func newTestDeploymentService(
	t *testing.T,
	c client.Client,
	scheme *runtime.Scheme,
) *application.DeploymentService {
	t.Helper()
	log := logr.Discard()
	return application.NewDeploymentService(
		intent.NewIntentBuilder(),
		application.NewStatusWriter(c, log),
		reconcile.NewReconciliationExecutor(
			strategy.NewRuntimeProvider(c, scheme, log, nil),
			api.NewKustomizeStrategyProvider(c, scheme, log),
			log,
		),
		log,
	)
}

func TestDeploymentService_Reconcile(t *testing.T) {
	scheme := newServiceTestScheme(t)
	depl := &environmentv1alpha1.Deployment{
		Name: "web", Namespace: "default", Generation: 1,
	}
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(depl).
		WithStatusSubresource(&environmentv1alpha1.Deployment{}).
		Build()

	svc := newTestDeploymentService(t, c, scheme)

	resolved := &deploymentResolution.ResolvedDeployment{
		Deployment: depl,
		Spec: &deploymentResolution.ResolvedDeploymentSpec{
			ServiceUnits:           []string{"api"},
			Runtime:                deploymentResolution.RuntimeKubernetes,
			Strategy:               deploymentResolution.StrategyRolling,
			ReconciliationStrategy: deploymentResolution.ReconciliationImperative,
		},
	}
	serviceUnits := []serviceunitResolution.ResolvedServiceUnit{
		{
			ServiceUnit: &environmentv1alpha1.ServiceUnit{
				Name: "api", Namespace: "default",
			},
			Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
				Type:          commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
				Image:         "docker.io/blanketops/api:v1",
				ContainerPort: 8080,
				Size:          2,
			},
		},
	}

	if err := svc.Reconcile(
		context.Background(),
		resolved,
		serviceUnits,
		logr.Discard(),
	); err != nil {
		t.Fatalf("Reconcile: unexpected error: %v", err)
	}

	var gotDeploy appsv1.Deployment
	if err := c.Get(
		context.Background(),
		client.ObjectKey{Name: "api", Namespace: "default"},
		&gotDeploy,
	); err != nil {
		t.Fatalf("expected a Deployment to have been applied: %v", err)
	}
	if got, want := gotDeploy.Spec.Template.Spec.Containers[0].Image, "docker.io/blanketops/api:v1"; got != want {
		t.Errorf("applied image = %q, want %q", got, want)
	}

	var gotSvc corev1.Service
	if err := c.Get(
		context.Background(),
		client.ObjectKey{Name: "api", Namespace: "default"},
		&gotSvc,
	); err != nil {
		t.Fatalf("expected a Service to have been applied: %v", err)
	}

	var gotCR environmentv1alpha1.Deployment
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(depl), &gotCR); err != nil {
		t.Fatalf("Get Deployment CR: %v", err)
	}
	if len(gotCR.Status.Conditions) == 0 {
		t.Error("expected the Deployment CR to have at least one condition written")
	}
}

// TestDeploymentService_Teardown_RemovesWhatReconcileApplied is a regression
// test for Teardown's TODO stub: ReconciliationExecutor had no Teardown
// method, so DeploymentService.Teardown was a no-op that never removed
// anything, and it was never even called from environments-controller
// either. Reconciles first (mirroring TestDeploymentService_Reconcile), then
// tears down and verifies the same objects Reconcile applied are gone.
func TestDeploymentService_Teardown_RemovesWhatReconcileApplied(t *testing.T) {
	scheme := newServiceTestScheme(t)
	depl := &environmentv1alpha1.Deployment{
		Name: "web", Namespace: "default", Generation: 1,
	}
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(depl).
		WithStatusSubresource(&environmentv1alpha1.Deployment{}).
		Build()

	svc := newTestDeploymentService(t, c, scheme)

	resolved := &deploymentResolution.ResolvedDeployment{
		Deployment: depl,
		Spec: &deploymentResolution.ResolvedDeploymentSpec{
			ServiceUnits:           []string{"api"},
			Runtime:                deploymentResolution.RuntimeKubernetes,
			Strategy:               deploymentResolution.StrategyRolling,
			ReconciliationStrategy: deploymentResolution.ReconciliationImperative,
		},
	}
	serviceUnits := []serviceunitResolution.ResolvedServiceUnit{
		{
			ServiceUnit: &environmentv1alpha1.ServiceUnit{
				Name: "api", Namespace: "default",
			},
			Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
				Type:          commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
				Image:         "docker.io/blanketops/api:v1",
				ContainerPort: 8080,
				Size:          2,
			},
		},
	}

	if err := svc.Reconcile(
		context.Background(),
		resolved,
		serviceUnits,
		logr.Discard(),
	); err != nil {
		t.Fatalf("Reconcile (setup): unexpected error: %v", err)
	}
	if err := c.Get(
		context.Background(),
		client.ObjectKey{Name: "api", Namespace: "default"},
		&appsv1.Deployment{},
	); err != nil {
		t.Fatalf("expected the setup Reconcile to have applied a Deployment: %v", err)
	}

	if err := svc.Teardown(
		context.Background(),
		resolved,
		serviceUnits,
		logr.Discard(),
	); err != nil {
		t.Fatalf("Teardown: unexpected error: %v", err)
	}

	err := c.Get(
		context.Background(),
		client.ObjectKey{Name: "api", Namespace: "default"},
		&appsv1.Deployment{},
	)
	if !apierrors.IsNotFound(err) {
		t.Fatalf(
			"expected the Deployment applied by Reconcile to be deleted by Teardown, got err = %v",
			err,
		)
	}
	err = c.Get(
		context.Background(),
		client.ObjectKey{Name: "api", Namespace: "default"},
		&corev1.Service{},
	)
	if !apierrors.IsNotFound(err) {
		t.Fatalf(
			"expected the Service applied by Reconcile to be deleted by Teardown, got err = %v",
			err,
		)
	}
}

// A deployment that could not be applied is a failed deployment. Reconcile
// records the failure on the CR and also returns it: returning only the
// result of the status write made the caller report success.
func TestDeploymentService_Reconcile_ReturnsAndRecordsAFailedApply(t *testing.T) {
	scheme := newServiceTestScheme(t)
	depl := &environmentv1alpha1.Deployment{
		Name: "web", Namespace: "default", Generation: 1,
	}
	denied := apierrors.NewForbidden(
		appsv1.Resource("deployments"),
		"api",
		errors.New("not allowed"),
	)
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(depl).
		WithStatusSubresource(&environmentv1alpha1.Deployment{}).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
				if _, ok := obj.(*appsv1.Deployment); ok {
					return denied
				}
				return c.Patch(ctx, obj, patch, opts...)
			},
		}).
		Build()

	svc := newTestDeploymentService(t, c, scheme)
	resolved := &deploymentResolution.ResolvedDeployment{
		Deployment: depl,
		Spec: &deploymentResolution.ResolvedDeploymentSpec{
			ServiceUnits:           []string{"api"},
			Runtime:                deploymentResolution.RuntimeKubernetes,
			Strategy:               deploymentResolution.StrategyRolling,
			ReconciliationStrategy: deploymentResolution.ReconciliationImperative,
		},
	}
	serviceUnits := []serviceunitResolution.ResolvedServiceUnit{
		{
			ServiceUnit: &environmentv1alpha1.ServiceUnit{
				Name: "api", Namespace: "default",
			},
			Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
				Type:          commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
				Image:         "docker.io/blanketops/api:v1",
				ContainerPort: 8080,
				Size:          2,
			},
		},
	}

	err := svc.Reconcile(context.Background(), resolved, serviceUnits, logr.Discard())
	if !errors.Is(err, domain.ErrDeploymentFailed) ||
		!strings.Contains(err.Error(), "serviceunit api") ||
		!strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("Reconcile = %v, want ErrDeploymentFailed naming the serviceunit and why", err)
	}

	var got environmentv1alpha1.Deployment
	if err := c.Get(context.Background(), client.ObjectKeyFromObject(depl), &got); err != nil {
		t.Fatalf("Get Deployment CR: %v", err)
	}
	ready := apimeta.FindStatusCondition(got.Status.Conditions, "DeploymentFailed")
	if ready == nil || ready.Status != metav1.ConditionFalse ||
		ready.Reason != "DeploymentFailed" ||
		!strings.Contains(ready.Message, "forbidden") {
		t.Errorf("DeploymentFailed = %+v, want False with reason DeploymentFailed and the cause", ready)
	}
	if reconciling := apimeta.FindStatusCondition(
		got.Status.Conditions,
		"DeploymentReconciling",
	); reconciling != nil {
		t.Errorf(
			"DeploymentReconciling = %+v, a failed deployment must not be reported as reconciling",
			reconciling,
		)
	}
}

// When the failure cannot be recorded either, both errors are returned.
func TestDeploymentService_Reconcile_FailedApplyAndFailedStatusWrite(t *testing.T) {
	scheme := newServiceTestScheme(t)
	depl := &environmentv1alpha1.Deployment{
		Name: "web", Namespace: "default", Generation: 1,
	}
	denied := apierrors.NewForbidden(
		appsv1.Resource("deployments"),
		"api",
		errors.New("not allowed"),
	)
	statusDown := errors.New("status write failed")
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(depl).
		WithStatusSubresource(&environmentv1alpha1.Deployment{}).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
				return denied
			},
			SubResourceUpdate: func(context.Context, client.Client, string, client.Object, ...client.SubResourceUpdateOption) error {
				return statusDown
			},
		}).
		Build()

	svc := newTestDeploymentService(t, c, scheme)
	resolved := &deploymentResolution.ResolvedDeployment{
		Deployment: depl,
		Spec: &deploymentResolution.ResolvedDeploymentSpec{
			ServiceUnits:           []string{"api"},
			Runtime:                deploymentResolution.RuntimeKubernetes,
			Strategy:               deploymentResolution.StrategyRolling,
			ReconciliationStrategy: deploymentResolution.ReconciliationImperative,
		},
	}
	serviceUnits := []serviceunitResolution.ResolvedServiceUnit{
		{
			ServiceUnit: &environmentv1alpha1.ServiceUnit{
				Name: "api", Namespace: "default",
			},
			Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
				Type:  commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
				Image: "docker.io/blanketops/api:v1",
			},
		},
	}

	err := svc.Reconcile(context.Background(), resolved, serviceUnits, logr.Discard())
	if !errors.Is(err, domain.ErrDeploymentFailed) || !errors.Is(err, statusDown) {
		t.Fatalf("Reconcile = %v, want both the deployment failure and the status error", err)
	}
}

// Teardown must not depend on the ServiceUnits. What was applied is named
// after them, and the names are in the Deployment's contract; the ServiceUnits
// themselves may be gone by the time the Deployment is deleted, or may name a
// Build that never pushed an image. Either used to fail the teardown and leave
// the workload running behind a Deployment that could not be deleted.
func TestDeploymentService_Teardown_NeedsOnlyTheDeployment(t *testing.T) {
	scheme := newServiceTestScheme(t)
	depl := &environmentv1alpha1.Deployment{
		Name: "web", Namespace: "default", Generation: 1,
	}
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(depl).
		WithStatusSubresource(&environmentv1alpha1.Deployment{}).
		Build()
	svc := newTestDeploymentService(t, c, scheme)

	resolved := &deploymentResolution.ResolvedDeployment{
		Deployment: depl,
		Spec: &deploymentResolution.ResolvedDeploymentSpec{
			ServiceUnits:           []string{"api", "worker"},
			Runtime:                deploymentResolution.RuntimeKubernetes,
			Strategy:               deploymentResolution.StrategyRolling,
			ReconciliationStrategy: deploymentResolution.ReconciliationImperative,
		},
	}
	applied := []serviceunitResolution.ResolvedServiceUnit{
		{
			ServiceUnit: &environmentv1alpha1.ServiceUnit{
				Name: "api", Namespace: "default",
			},
			Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
				Type:          commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
				Image:         "docker.io/blanketops/api:v1",
				ContainerPort: 8080,
				Size:          1,
			},
		},
		{
			ServiceUnit: &environmentv1alpha1.ServiceUnit{
				Name: "worker", Namespace: "default",
			},
			Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
				Type:          commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_STATIC,
				Image:         "docker.io/blanketops/worker:v1",
				ContainerPort: 9000,
				Size:          1,
			},
		},
	}
	if err := svc.Reconcile(context.Background(), resolved, applied, logr.Discard()); err != nil {
		t.Fatalf("Reconcile (setup): %v", err)
	}

	tests := map[string][]serviceunitResolution.ResolvedServiceUnit{
		"serviceunits are gone": nil,
		"a serviceunit names a build that has no image": {
			{
				ServiceUnit: &environmentv1alpha1.ServiceUnit{
					Name: "api", Namespace: "default",
				},
				Spec: &serviceunitResolution.ResolvedServiceUnitSpec{
					Type: commoncontractv1.ServiceUnitType_SERVICE_UNIT_TYPE_BUILD,
				},
			},
		},
	}
	for name, units := range tests {
		t.Run(name, func(t *testing.T) {
			// Idempotent: the second sub-test finds nothing left and still succeeds.
			if err := svc.Teardown(
				context.Background(),
				resolved,
				units,
				logr.Discard(),
			); err != nil {
				t.Fatalf("Teardown: %v", err)
			}
			for _, unit := range []string{"api", "worker"} {
				key := client.ObjectKey{Name: unit, Namespace: "default"}
				if err := c.Get(
					context.Background(),
					key,
					&appsv1.Deployment{},
				); !apierrors.IsNotFound(
					err,
				) {
					t.Errorf("Deployment %s after Teardown: err = %v, want not found", unit, err)
				}
				if err := c.Get(
					context.Background(),
					key,
					&corev1.Service{},
				); !apierrors.IsNotFound(
					err,
				) {
					t.Errorf("Service %s after Teardown: err = %v, want not found", unit, err)
				}
			}
		})
	}
}

func TestDeploymentService_Teardown_NilResolvedDeployment(t *testing.T) {
	scheme := newServiceTestScheme(t)
	svc := newTestDeploymentService(t, fake.NewClientBuilder().WithScheme(scheme).Build(), scheme)

	for name, resolved := range map[string]*deploymentResolution.ResolvedDeployment{
		"nil":       nil,
		"no object": {Spec: &deploymentResolution.ResolvedDeploymentSpec{}},
		"no spec":   {Deployment: &environmentv1alpha1.Deployment{}},
	} {
		if err := svc.Teardown(context.Background(), resolved, nil, logr.Discard()); err == nil {
			t.Errorf("Teardown(%s) = nil, want an error", name)
		}
	}
}

func TestDeploymentService_Reconcile_NilResolvedDeploymentSurfacesIntentBuilderError(t *testing.T) {
	scheme := newServiceTestScheme(t)
	c := fake.NewClientBuilder().WithScheme(scheme).Build()
	svc := newTestDeploymentService(t, c, scheme)

	err := svc.Reconcile(
		context.Background(),
		&deploymentResolution.ResolvedDeployment{},
		nil,
		logr.Discard(),
	)
	if err == nil {
		t.Fatal("expected an error when the ResolvedDeployment has no Spec, got nil")
	}
}
