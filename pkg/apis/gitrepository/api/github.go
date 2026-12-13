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
	"fmt"
	"strings"

	repov1alpha1 "github.com/crossplane-contrib/provider-upjet-github/apis/cluster/repo/v1alpha1"
	v2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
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
func NewGitHubProvider(
	client client.Client,
	scheme *runtime.Scheme,
	log logr.Logger,
	recorder events.EventRecorder,
) *GitHubProvider {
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

// CreateRepositorySpec translates a GitRepository CR and domain.GitRepository
// spec into a Crossplane Repository resource.
func (p *GitHubProvider) CreateRepositorySpec(
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepositorySpec,
) *repov1alpha1.Repository {
	repoName := targetRepoName(cr, spec)
	visibility := defaultVisibility

	return &repov1alpha1.Repository{
		ObjectMeta: metav1.ObjectMeta{
			Name:   cr.Name,
			Labels: baseLabels(cr, spec),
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
func (p *GitHubProvider) CreateRepositoryWebhookSpec(
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepositorySpec,
) *repov1alpha1.RepositoryWebhook {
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

	repoName := targetRepoName(cr, spec)
	active := true
	contentType := defaultContentType

	return &repov1alpha1.RepositoryWebhook{
		ObjectMeta: metav1.ObjectMeta{
			Name:   cr.Name + "-webhook",
			Labels: baseLabels(cr, spec),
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
func (p *GitHubProvider) Ensure(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepositorySpec,
) (domain.GitRepositoryResult, error) {
	res := domain.GitRepositoryResult{
		Success:   false,
		Triggered: false,
		Message:   "",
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
			p.recordEvent(cr, corev1.EventTypeWarning, "EnsureRepositoryFailed", err.Error())
			res.Message = err.Error()
			return res, err
		}
	} else if getErr == nil {
		repo.ResourceVersion = foundRepo.ResourceVersion
		if err := p.Client.Update(ctx, repo); err != nil {
			p.recordEvent(cr, corev1.EventTypeWarning, "EnsureRepositoryFailed", err.Error())
			res.Message = err.Error()
			return res, err
		}
	} else {
		p.recordEvent(cr, corev1.EventTypeWarning, "EnsureRepositoryFailed", getErr.Error())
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
				p.recordEvent(cr, corev1.EventTypeWarning, "EnsureWebhookFailed", err.Error())
				res.Message = err.Error()
				return res, err
			}
		} else if hookErr == nil {
			webhook.ResourceVersion = foundHook.ResourceVersion
			if err := p.Client.Update(ctx, webhook); err != nil {
				p.recordEvent(cr, corev1.EventTypeWarning, "EnsureWebhookFailed", err.Error())
				res.Message = err.Error()
				return res, err
			}
		} else {
			p.recordEvent(cr, corev1.EventTypeWarning, "EnsureWebhookFailed", hookErr.Error())
			res.Message = hookErr.Error()
			return res, hookErr
		}
	} else {
		if err := p.Client.Delete(ctx, webhook); err != nil && !apierrors.IsNotFound(err) {
			p.recordEvent(cr, corev1.EventTypeWarning, "CleanupWebhookFailed", err.Error())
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
	p.recordEvent(cr, corev1.EventTypeNormal, "Ensured", "GitHub repository resources reconciled")

	res.Success = true
	res.Triggered = true
	res.Message = "GitHub repository and webhook reconciled"
	return res, nil
}

// Teardown deletes the Crossplane RepositoryWebhook first and then the
// Crossplane Repository created for cr, and waits until both are gone.
//
// Idempotent — missing resources are ignored.
func (p *GitHubProvider) Teardown(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepositorySpec,
) error {
	if cr == nil || cr.Name == "" {
		return nil
	}

	p.Log.Info(
		"provider.teardown: starting teardown",
		"gitrepository",
		client.ObjectKeyFromObject(cr).String(),
	)

	// ------------------------------------------------
	// Delete RepositoryWebhook first.
	// ------------------------------------------------
	webhook := &repov1alpha1.RepositoryWebhook{
		ObjectMeta: metav1.ObjectMeta{
			Name: cr.Name + "-webhook",
		},
	}
	if err := p.Client.Delete(ctx, webhook); err != nil && !apierrors.IsNotFound(err) {
		p.recordEvent(cr, corev1.EventTypeWarning, "TeardownWebhookFailed", err.Error())
		return fmt.Errorf("delete repository webhook %s: %w", webhook.Name, err)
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
		p.recordEvent(cr, corev1.EventTypeWarning, "TeardownRepositoryFailed", err.Error())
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

	p.recordEvent(cr, corev1.EventTypeNormal, "TeardownComplete", "GitHub repository resources deleted")
	p.Log.Info("provider.teardown: complete", "gitrepository", cr.Name)
	return nil
}

func (p *GitHubProvider) recordEvent(
	cr *sourcesv1alpha1.GitRepository,
	eventType, reason, note string,
) {
	if p.Recorder == nil || cr == nil {
		return
	}
	p.Recorder.Eventf(cr, nil, eventType, reason, reason, note)
}
