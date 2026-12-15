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
Package api implements the GitRepository provider layer for BlanketOps
Environments.

This file owns the GitHub provider — mirroring the Kaniko provider layout to
construct Crossplane Repository and RepositoryWebhook specs from the resolved
GitRepository spec and reconcile them idempotently.

Because Crossplane Repository and RepositoryWebhook resources are
cluster-scoped while GitRepository is namespaced, ownership is tracked via
labels rather than controller owner references, and Teardown deletes the
webhook before the repository and waits until both are gone before
releasing the finalizer.
*/
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	repov1alpha1 "github.com/crossplane-contrib/provider-upjet-github/apis/cluster/repo/v1alpha1"
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/go-logr/logr"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	"github.com/blanketops/environments/pkg/secrets/github/hookurl"
	"github.com/blanketops/environments/pkg/secrets/github/webhooksecret"
)

const (
	defaultProviderConfigKind = "ClusterProviderConfig"
	defaultProviderConfigName = "github-upjet"
	defaultVisibility         = "private"
	defaultContentType        = "json"
)

var _ Provider = (*GitHubProvider)(nil)

// GitHubProvider orchestrates Crossplane Repository and RepositoryWebhook
// resources on behalf of the BlanketOps gitrepository domain.
type GitHubProvider struct {
	Client   client.Client
	Scheme   *runtime.Scheme
	Log      logr.Logger
	Recorder events.EventRecorder
}

// NewGitHubProvider constructs a GitHubProvider with the given dependencies.
func NewGitHubProvider(client client.Client, scheme *runtime.Scheme, log logr.Logger, recorder events.EventRecorder) *GitHubProvider {
	return &GitHubProvider{
		Client:   client,
		Scheme:   scheme,
		Log:      log,
		Recorder: recorder,
	}
}

// -----------------------------------------------------------------------------
// Crossplane Repository spec construction
// -----------------------------------------------------------------------------

func targetRepoName(cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) string {
	if spec.Repository.Name != "" {
		return spec.Repository.Name
	}
	return cr.Name
}

func baseLabels(cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) map[string]string {
	labels := map[string]string{
		"sources.blanketops.dev/gitrepository": cr.Name,
		"sources.blanketops.dev/provider":      string(spec.Provider),
	}
	if appName := cr.Labels["environments.blanketops.dev/name"]; appName != "" {
		labels["environments.blanketops.dev/name"] = appName
	}
	return labels
}

func providerConfigRef() *v2.Reference {
	return &v2.Reference{
		Name: defaultProviderConfigName,
	}
}

func buildRepository(
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepository,
) *Repository {
	return &Repository{
		APIVersion: SchemeGroupVersion.String(),
		Kind:       "Repository",
		Name:       repositoryResourceName(cr),
		Labels: map[string]string{
			"sources.blanketops.dev/gitrepository-name":      cr.Name,
			"sources.blanketops.dev/gitrepository-namespace": cr.Namespace,
			"sources.blanketops.dev/provider":                string(spec.Provider),
		},
		Spec: repov1alpha1.RepositorySpec{
			ClusterManagedResourceSpec: v2.ClusterManagedResourceSpec{
				ProviderConfigReference: providerConfigRef(),
			},
			ForProvider: repov1alpha1.RepositoryParameters{
				Name:       &repoName,
				Visibility: &visibility,
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Crossplane RepositoryWebhook spec construction
// -----------------------------------------------------------------------------

// CreateRepositoryWebhookSpec translates a GitRepository CR and
// domain.GitRepository spec into a Crossplane RepositoryWebhook resource.
func (p *GitHubProvider) CreateRepositoryWebhookSpec(cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) *repov1alpha1.RepositoryWebhook {
	seen := make(map[string]struct{})
	events := make([]*string, 0)
	for _, wh := range spec.Webhooks {
		for _, e := range wh.Events {
			ev := string(e)
			if ev == "" {
				continue
			}
			if _, exists := seen[ev]; exists {
				continue
			}
			seen[ev] = struct{}{}
			val := ev
			events = append(events, &val)
		}
	}

	return &RepositoryWebhook{
		APIVersion: SchemeGroupVersion.String(),
		Kind:       "RepositoryWebhook",
		Name:       webhookResourceName(cr),
		Labels: map[string]string{
			"sources.blanketops.dev/gitrepository-name":      cr.Name,
			"sources.blanketops.dev/gitrepository-namespace": cr.Namespace,
			"sources.blanketops.dev/provider":                string(spec.Provider),
		},
		Spec: repov1alpha1.RepositoryWebhookSpec{
			ClusterManagedResourceSpec: v2.ClusterManagedResourceSpec{
				ProviderConfigReference: providerConfigRef(),
			},
			ForProvider: repov1alpha1.RepositoryWebhookParameters{
				Active:     &active,
				Events:     events,
				Repository: &repoName,
				Configuration: []repov1alpha1.ConfigurationParameters{
					{
						URLSecretRef: v2.SecretKeySelector{
							SecretReference: v2.SecretReference{
								Name:      hookurl.HookURLSecretName(cr.Name),
								Namespace: cr.Namespace,
							},
							Key: hookurl.HookURLSecretKey,
						},
						// json so Argo Events can address body.* fields directly;
						// GitHub's default "form" encoding wraps the payload.
						ContentType: &contentType,
						// HMAC secret so GitHub signs deliveries. Sourced from the
						// same store key the eventsource validates against.
						SecretSecretRef: &v2.SecretKeySelector{
							SecretReference: v2.SecretReference{
								Name:      webhooksecret.SecretName(cr.Name),
								Namespace: cr.Namespace,
							},
							Key: webhooksecret.SecretKey,
						},
					},
				},
			},
		},
	}
}

// -----------------------------------------------------------------------------
// Provider execution
// -----------------------------------------------------------------------------

// Ensure reconciles the Crossplane Repository and RepositoryWebhook resources
// backing cr against spec. Returns a GitRepositoryResult indicating the outcome.
// No validation is performed here — validation happens at resolution time.
func (p *GitHubProvider) Ensure(ctx context.Context, cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) (domain.GitRepositoryResult, error) {
	res := domain.GitRepositoryResult{
		Success:   false,
		Triggered: false,
		Message:   "",
	}

	publicKeyBytes, ok := secret.Data["ssh-publickey"]
	if !ok {
		return nil, fmt.Errorf("secret %s/%s missing ssh-publickey key", cr.Namespace, secretName)
	}
	publicKey := string(publicKeyBytes)

	return &DeployKey{
		APIVersion: SchemeGroupVersion.String(),
		Kind:       "DeployKey",
		Name:       deployKeyResourceName(cr),
		Labels: map[string]string{
			"sources.blanketops.dev/gitrepository-name":      cr.Name,
			"sources.blanketops.dev/gitrepository-namespace": cr.Namespace,
			"sources.blanketops.dev/provider":                string(spec.Provider),
		},
		Spec: DeployKeySpec{
			ProviderConfigRef: ProviderConfigRef{
				Name: "github-upjet",
			},
			ForProvider: DeployKeyParameters{
				Title:      new("blanketops-environments"),
				Key:        new(publicKey),
				ReadOnly:   new(false),
				Repository: new(targetRepoName(cr, spec)),
			},
		},
	}, nil
}

// ── Ensure ────────────────────────────────────────────────────────────────────

// Ensure reconciles the upjet-github Repository (and, if webhooks are
// declared, RepositoryWebhook) resources backing cr against spec.
func (p *GitHubProvider) Ensure(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepository,
) (domain.Result, error) {
	if cr == nil || cr.Name == "" {
		return domain.Failure(
				"GitRepository CR or name is empty",
			), fmt.Errorf(
				"ensure gitrepository: GitRepository CR or name is empty",
			)
	}

	if err := spec.Validate(); err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "InvalidSpec", err.Error())
		return domain.Failure(err.Error()), err
	}

	p.Log.Info(
		"provider.ensure: starting orchestration",
		"gitrepository",
		client.ObjectKeyFromObject(cr).String(),
		"repository",
		targetRepoName(cr, spec),
	)

	// ------------------------------------------------
	// Stage 1: Upsert the Crossplane Repository.
	// ------------------------------------------------
	repo := p.CreateRepositorySpec(cr, spec)
	foundRepo := &repov1alpha1.Repository{}
	getErr := p.Client.Get(ctx, client.ObjectKeyFromObject(repo), foundRepo)

	if apierrors.IsNotFound(getErr) {
		if err := p.Client.Create(ctx, repo); err != nil {
			res.Message = err.Error()
			return res, err
		}
	} else if getErr == nil {
		repo.ResourceVersion = foundRepo.ResourceVersion
		if err := p.Client.Update(ctx, repo); err != nil {
			res.Message = err.Error()
			return res, err
		}
	} else {
		res.Message = getErr.Error()
		return res, getErr
	}

	// ------------------------------------------------
	// Stage 2: Upsert or delete RepositoryWebhook.
	// ------------------------------------------------
	webhook := p.CreateRepositoryWebhookSpec(cr, spec)
	if len(spec.Webhooks) > 0 {
		foundHook := &repov1alpha1.RepositoryWebhook{}
		hookErr := p.Client.Get(ctx, client.ObjectKeyFromObject(webhook), foundHook)
		if apierrors.IsNotFound(hookErr) {
			if err := p.Client.Create(ctx, webhook); err != nil {
				res.Message = err.Error()
				return res, err
			}
		} else if hookErr == nil {
			webhook.ResourceVersion = foundHook.ResourceVersion
			if err := p.Client.Update(ctx, webhook); err != nil {
				res.Message = err.Error()
				return res, err
			}
		} else {
			res.Message = hookErr.Error()
			return res, hookErr
		}
	} else {
		if err := p.Client.Delete(ctx, webhook); err != nil && !apierrors.IsNotFound(err) {
			res.Message = err.Error()
			return res, err
		}
	}

	p.Log.Info(
		"provider.ensure: orchestration complete",
		"gitrepository",
		cr.Name,
		"repository",
		targetRepoName(cr, spec),
	)

	// Applied is not Ready: only the observer, reading the provider's own
	// Ready condition, may say the repository exists.
	res.Success = false
	res.Triggered = true
	res.Message = "applied; waiting for the provider"
	return res, nil
}

// Teardown deletes the Crossplane RepositoryWebhook first and then the
// Crossplane Repository created for cr, and waits until both are gone.
//
// Idempotent — missing resources are ignored.
func (p *GitHubProvider) Teardown(ctx context.Context, cr *sourcesv1alpha1.GitRepository, spec domain.GitRepositorySpec) error {
	if cr == nil || cr.Name == "" {
		return nil
	}

	gvk := obj.GetObjectKind().GroupVersionKind()
	p.Log.Info(
		"github.apply: applying (ssa)",
		"gvk", gvk,
		"name", obj.GetName(),
	)

	// Marshal to Unstructured so the SSA Patch does not require the typed
	// Go struct to be registered in the manager scheme. The api package
	// registers its own scheme but the manager scheme has the upjet-github
	// types registered — they share the same GVK but are different Go types,
	// causing "no kind is registered" on the typed Patch path.
	raw, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("apply object %s: marshal: %w", obj.GetName(), err)
	}
	u := &unstructured.Unstructured{}
	if err := json.Unmarshal(raw, &u.Object); err != nil {
		return fmt.Errorf("apply object %s: unmarshal to unstructured: %w", obj.GetName(), err)
	}
	u.SetGroupVersionKind(gvk)
	u.SetManagedFields(nil)

	// Owner refs are only valid when owner and controlled share a namespace.
	// Crossplane Repository/RepositoryWebhook are cluster-scoped (no namespace)
	// so skip — labels provide the back-link; Teardown() handles cleanup.
	if cr != nil && u.GetNamespace() != "" {
		if err := controllerutil.SetControllerReference(cr, u, p.Scheme); err != nil {
			return fmt.Errorf("set controller reference: %w", err)
		}
	}

	return p.Client.Patch(
		ctx,
		u,
		ctrlclient.Apply, //nolint:staticcheck
		ctrlclient.ForceOwnership,
		ctrlclient.FieldOwner(fieldOwner),
	)

	// ------------------------------------------------
	// Delete RepositoryWebhook first.
	// ------------------------------------------------
	webhook := &repov1alpha1.RepositoryWebhook{
		ObjectMeta: metav1.ObjectMeta{
			Name: cr.Name + "-webhook",
		},
	}
	p.Recorder.Eventf(cr, nil, eventType, reason, reason, note)
}

func (p *GitHubProvider) deleteIfExists(ctx context.Context, obj ctrlclient.Object) error {
	// Convert to Unstructured to avoid "no kind registered" scheme errors —
	// same reason as apply(): api.Repository/RepositoryWebhook are not in
	// the manager scheme.
	raw, err := json.Marshal(obj)
	if err != nil {
		return fmt.Errorf("deleteIfExists marshal: %w", err)
	}
	u := &unstructured.Unstructured{}
	if err := json.Unmarshal(raw, &u.Object); err != nil {
		return fmt.Errorf("deleteIfExists unmarshal: %w", err)
	}
	u.SetGroupVersionKind(obj.GetObjectKind().GroupVersionKind())
	if err := p.Client.Delete(ctx, u); err != nil && !apierrors.IsNotFound(err) {
		return err
	}

	// ------------------------------------------------
	// Delete Repository.
	// ------------------------------------------------
	repo := &repov1alpha1.Repository{
		ObjectMeta: metav1.ObjectMeta{
			Name: cr.Name,
		},
	}
	if err := p.Client.Delete(ctx, repo); err != nil && !apierrors.IsNotFound(err) {
		return fmt.Errorf("delete repository %s: %w", repo.Name, err)
	}

	// ------------------------------------------------
	// Gate finalizer removal until both are gone.
	// ------------------------------------------------
	var pending []string
	if err := p.Client.Get(ctx, client.ObjectKeyFromObject(webhook), &repov1alpha1.RepositoryWebhook{}); err == nil {
		pending = append(pending, "RepositoryWebhook/"+webhook.Name)
	} else if !apierrors.IsNotFound(err) {
		return fmt.Errorf("get repository webhook %s: %w", webhook.Name, err)
	}

	if err := p.Client.Get(ctx, client.ObjectKeyFromObject(repo), &repov1alpha1.Repository{}); err == nil {
		pending = append(pending, "Repository/"+repo.Name)
	} else if !apierrors.IsNotFound(err) {
		return fmt.Errorf("get repository %s: %w", repo.Name, err)
	}

	if len(pending) > 0 {
		return fmt.Errorf("waiting for crossplane resources to finish deleting: %s", strings.Join(pending, ", "))
	}

	p.Log.Info("provider.teardown: complete", "gitrepository", cr.Name)
	return nil
}
