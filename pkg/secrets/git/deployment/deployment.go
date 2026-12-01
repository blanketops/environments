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
Package deployment reconciles the Deployment git-ssh clone secret — the same
ExternalSecret lifecycle as the Build variant (pkg/secrets/git/build),
scoped to the Deployment's manifests repository.
*/
package deployment

import (
	"context"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/blanketops/environments/pkg/secrets/git/esmerge"
	deploymentResolution "github.com/blanketops/environments/resolution/deployment/resolve"
	environmentResolution "github.com/blanketops/environments/resolution/environment/resolve"
)

// DeploymentGitSSHSecretReconciler converges the ExternalSecret used to
// clone a Deployment's manifests repository over SSH — the same lifecycle
// as BuildGitSSHSecretReconciler, scoped to Deployment.
type DeploymentGitSSHSecretReconciler struct {
	Client client.Client
	Log    logr.Logger
}

// NewDeploymentGitSSHSecretReconciler constructs a DeploymentGitSSHSecretReconciler.
func NewDeploymentGitSSHSecretReconciler(
	c client.Client,
	log logr.Logger,
) *DeploymentGitSSHSecretReconciler {
	return &DeploymentGitSSHSecretReconciler{
		Client: c,
		Log:    log,
	}
}

// Reconcile creates or updates the git-ssh clone ExternalSecret for
// deployment's manifests repository.
func (r *DeploymentGitSSHSecretReconciler) Reconcile(
	ctx context.Context,
	deployment *deploymentResolution.ResolvedDeployment,
	ss environmentResolution.ResolvedSecretStore,
) error {
	source := deployment.Spec.ManifestsRepo
	secretName := source.CloneSecret
	namespace := deployment.Deployment.Namespace

	desired := &unstructured.Unstructured{
		Object: map[string]any{
			"apiVersion": "external-secrets.io/v1",
			"kind":       "ExternalSecret",
			"metadata": map[string]any{
				"name":      secretName,
				"namespace": namespace,
				"labels": map[string]any{
					"blanketops.dev/managed":    "true",
					"blanketops.dev/purpose":    "git-ssh",
					"blanketops.dev/deployment": deployment.Deployment.Name,
				},
			},
			"spec": map[string]any{
				"refreshInterval": "10s",
				"secretStoreRef": map[string]any{
					"name": ss.StoreName,
					"kind": "ClusterSecretStore",
				},
				"target": map[string]any{
					"name": secretName,
					"template": map[string]any{
						"type": "kubernetes.io/ssh-auth",
					},
				},
				"data": []any{
					map[string]any{
						"secretKey": "ssh-privatekey",
						"remoteRef": map[string]any{
							"key":      "blanketops/environments/git/ssh-privatekey",
							"property": "value",
						},
					},
					map[string]any{
						"secretKey": "ssh-publickey",
						"remoteRef": map[string]any{
							"key":      "blanketops/environments/git/ssh-publickey",
							"property": "value",
						},
					},
					map[string]any{
						"secretKey": "known_hosts",
						"remoteRef": map[string]any{
							"key":      "blanketops/environments/git/known-hosts",
							"property": "value",
						},
					},
				},
			},
		},
	}

	if err := controllerutil.SetControllerReference(
		deployment.Deployment,
		desired,
		r.Client.Scheme(),
	); err != nil {
		return err
	}

	var existing unstructured.Unstructured
	existing.SetGroupVersionKind(desired.GroupVersionKind())

	err := r.Client.Get(ctx, client.ObjectKey{Name: secretName, Namespace: namespace}, &existing)

	if apierrors.IsNotFound(err) {
		r.Log.Info("creating ExternalSecret for Git SSH",
			"deployment", deployment.Deployment.Name,
			"secret", secretName,
			"store", ss.StoreName,
		)
		return r.Client.Create(ctx, desired)
	}
	if err != nil {
		return err
	}

	// Converge only the fields this reconciler owns; esmerge leaves ESO's
	// defaulted target.* fields intact so the object doesn't flap (and so the
	// Build/Deployment mediators that share this ExternalSecret don't fight).
	if esmerge.ReconcileManagedSpec(&existing, desired) {
		r.Log.Info("updating ExternalSecret for Git SSH",
			"deployment", deployment.Deployment.Name,
			"secret", secretName,
			"store", ss.StoreName,
		)
		return r.Client.Update(ctx, &existing)
	}

	r.Log.V(1).Info("ExternalSecret already up-to-date",
		"deployment", deployment.Deployment.Name,
		"secret", secretName,
	)
	return nil
}

// Delete removes both the ExternalSecret and the Secret ESO materialized
// from it. See BuildGitSSHSecretReconciler.Delete for why the Secret must be
// deleted explicitly rather than left to the ExternalSecret's ownerReference
// GC cascade.
func (r *DeploymentGitSSHSecretReconciler) Delete(
	ctx context.Context,
	deployment *deploymentResolution.ResolvedDeployment,
) error {
	secretName := deployment.Spec.ManifestsRepo.CloneSecret
	namespace := deployment.Deployment.Namespace

	obj := &unstructured.Unstructured{}
	obj.SetAPIVersion("external-secrets.io/v1")
	obj.SetKind("ExternalSecret")
	obj.SetName(secretName)
	obj.SetNamespace(namespace)
	if err := r.Client.Delete(ctx, obj); err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	secret := &corev1.Secret{}
	secret.SetName(secretName)
	secret.SetNamespace(namespace)
	if err := r.Client.Delete(ctx, secret); err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	return nil
}
