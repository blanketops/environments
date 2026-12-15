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
Package api provisions GitHub webhook and repository registration via Crossplane upjet-github.

See also:
  - ./pkg/apis/gitrepository/application/service.go — orchestrates reconciliation using this provider
*/
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/gitrepository/domain"
	"github.com/blanketops/environments/pkg/secrets/github/hookurl"
	"github.com/blanketops/environments/pkg/secrets/github/webhooksecret"
)

const fieldOwner = "blanketops"

// Compile-time assertion — GitHubProvider must satisfy Provider.
var _ Provider = (*GitHubProvider)(nil)

// ── Provider ──────────────────────────────────────────────────────────────────

// GitHubProvider implements Provider against the upjet-github Crossplane
// provider, ensuring the Repository and RepositoryWebhook resources that
// back a GitRepository CR.
type GitHubProvider struct {
	Client   ctrlclient.Client
	Scheme   *runtime.Scheme
	Log      logr.Logger
	Recorder events.EventRecorder
}

// NewGitHubProvider constructs a GitHubProvider.
func NewGitHubProvider(
	c ctrlclient.Client,
	scheme *runtime.Scheme,
	log logr.Logger,
	rec events.EventRecorder,
) *GitHubProvider {
	return &GitHubProvider{
		Client:   c,
		Scheme:   scheme,
		Log:      log,
		Recorder: rec,
	}
}

// ── Builders ──────────────────────────────────────────────────────────────────

func repositoryResourceName(cr *sourcesv1alpha1.GitRepository) string {
	return cr.Name
}

func webhookResourceName(cr *sourcesv1alpha1.GitRepository) string {
	return cr.Name + "-webhook"
}

func deployKeyResourceName(cr *sourcesv1alpha1.GitRepository) string {
	return cr.Name + "-deploy-key"
}

func targetRepoName(cr *sourcesv1alpha1.GitRepository, spec domain.GitRepository) string {
	if spec.Repository.Name != "" {
		return spec.Repository.Name
	}
	return cr.Name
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
		Spec: RepositorySpec{
			ProviderConfigRef: ProviderConfigRef{
				Name: "github-upjet",
			},
			ForProvider: RepositoryParameters{
				Name:       new(targetRepoName(cr, spec)),
				Visibility: new("private"),
			},
		},
	}
}

func buildRepositoryWebhook(
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepository,
) *RepositoryWebhook {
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
			events = append(events, new(ev))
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
		Spec: RepositoryWebhookSpec{
			ProviderConfigRef: ProviderConfigRef{
				Name: "github-upjet",
			},
			ForProvider: RepositoryWebhookParameters{
				Active:     new(true),
				Events:     events,
				Repository: new(targetRepoName(cr, spec)),
				Configuration: []RepositoryWebhookConfigurationParameters{
					{
						URLSecretRef: SecretKeyRef{
							Name:      hookurl.HookURLSecretName(cr.Name),
							Namespace: cr.Namespace,
							Key:       hookurl.HookURLSecretKey,
						},
						// json so Argo Events can address body.* fields directly;
						// GitHub's default "form" encoding wraps the payload.
						ContentType: new("json"),
						// HMAC secret so GitHub signs deliveries. Sourced from the
						// same store key the eventsource validates against, so the
						// signatures match. See pkg/secrets/github/webhooksecret.
						SecretSecretRef: &SecretKeyRef{
							Name:      webhooksecret.SecretName(cr.Name),
							Namespace: cr.Namespace,
							Key:       webhooksecret.SecretKey,
						},
					},
				},
			},
		},
	}
}

// buildDeployKey creates a DeployKey resource for SSH authentication.
// It fetches the public key from the git-ssh-credentials secret that ExternalSecrets synced from Vault.
func buildDeployKey(
	ctx context.Context,
	p *GitHubProvider,
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepository,
) (*DeployKey, error) {
	// Fetch the git-ssh-credentials secret to get the public key
	secretName := "git-ssh-credentials"
	secret := &corev1.Secret{}
	if err := p.Client.Get(ctx, ctrlclient.ObjectKey{Namespace: cr.Namespace, Name: secretName}, secret); err != nil {
		if apierrors.IsNotFound(err) {
			return nil, fmt.Errorf("secret %s/%s not found (ExternalSecrets may not have synced yet): %w", cr.Namespace, secretName, err)
		}
		return nil, fmt.Errorf("get secret %s/%s: %w", cr.Namespace, secretName, err)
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
		"github.ensure: reconciling repository",
		"gitrepository", ctrlclient.ObjectKeyFromObject(cr),
		"repository", targetRepoName(cr, spec),
	)

	// 1. Repository
	repo := buildRepository(cr, spec)
	if err := p.apply(ctx, cr, repo); err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "EnsureRepositoryFailed", err.Error())
		return domain.Failure(err.Error()), err
	}

	// 2. RepositoryWebhook — apply when declared, or remove if previously created and now empty.
	if len(spec.Webhooks) > 0 {
		webhook := buildRepositoryWebhook(cr, spec)
		if err := p.apply(ctx, cr, webhook); err != nil {
			p.recordEvent(cr, corev1.EventTypeWarning, "EnsureWebhookFailed", err.Error())
			return domain.Failure(err.Error()), err
		}
	} else {
		if err := p.deleteIfExists(ctx, &RepositoryWebhook{
			APIVersion: SchemeGroupVersion.String(),
			Kind:       "RepositoryWebhook",
			Name:       webhookResourceName(cr),
		}); err != nil {
			p.recordEvent(cr, corev1.EventTypeWarning, "CleanupWebhookFailed", err.Error())
			return domain.Failure(err.Error()), err
		}
	}

	// 3. DeployKey for SSH authentication
	deployKey, err := buildDeployKey(ctx, p, cr, spec)
	if err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "EnsureDeployKeyFailed", err.Error())
		return domain.Failure(err.Error()), err
	}
	if err := p.apply(ctx, cr, deployKey); err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "EnsureDeployKeyFailed", err.Error())
		return domain.Failure(err.Error()), err
	}

	p.Log.Info(
		"github.ensure: reconciliation complete",
		"gitrepository", ctrlclient.ObjectKeyFromObject(cr),
		"repository", targetRepoName(cr, spec),
	)
	p.recordEvent(cr, corev1.EventTypeNormal, "Ensured", "GitHub repository resources reconciled")

	return domain.Success(), nil
}

// ── Apply ─────────────────────────────────────────────────────────────────────

// NOTE: Crossplane-managed resources MUST be applied via SSA.
// Never use Update() — it will race the Crossplane controllers.
func (p *GitHubProvider) apply(ctx context.Context, cr *sourcesv1alpha1.GitRepository, obj ctrlclient.Object) error {
	if obj == nil {
		return fmt.Errorf("apply object: nil object")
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
}

// ── Helpers ───────────────────────────────────────────────────────────────────

//go:fix inline

func (p *GitHubProvider) recordEvent(
	cr *sourcesv1alpha1.GitRepository,
	eventType string,
	reason string,
	note string,
) {
	if p.Recorder == nil || cr == nil {
		return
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
	return nil
}

// Teardown deletes the Crossplane Repository, RepositoryWebhook, and DeployKey this
// provider created. Resources now use ownerReferences for Kubernetes GC safety.
func (p *GitHubProvider) Teardown(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
	spec domain.GitRepository,
) error {
	p.Log.Info(
		"github.teardown: removing repository",
		"gitrepository", ctrlclient.ObjectKeyFromObject(cr),
	)

	// 1. RepositoryWebhook first — release the hook before the repo it
	//    targets, so Crossplane isn't left reconciling a webhook against a
	//    Repository that's mid-deletion.
	webhook := &RepositoryWebhook{
		APIVersion: SchemeGroupVersion.String(),
		Kind:       "RepositoryWebhook",
		Name:       webhookResourceName(cr),
	}
	if err := p.deleteIfExists(ctx, webhook); err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "TeardownWebhookFailed", err.Error())
		return fmt.Errorf("delete repository webhook: %w", err)
	}

	// 2. DeployKey — delete before repository so SSH key is removed from GitHub
	deployKey := &DeployKey{
		APIVersion: SchemeGroupVersion.String(),
		Kind:       "DeployKey",
		Name:       deployKeyResourceName(cr),
	}
	if err := p.deleteIfExists(ctx, deployKey); err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "TeardownDeployKeyFailed", err.Error())
		return fmt.Errorf("delete deploy key: %w", err)
	}

	// 3. Repository.
	repo := &Repository{
		APIVersion: SchemeGroupVersion.String(),
		Kind:       "Repository",
		Name:       repositoryResourceName(cr),
	}
	if err := p.deleteIfExists(ctx, repo); err != nil {
		p.recordEvent(cr, corev1.EventTypeWarning, "TeardownRepositoryFailed", err.Error())
		return fmt.Errorf("delete repository: %w", err)
	}

	// 4. Gate finalizer removal on the Crossplane managed resources actually
	//    being GONE. deleteIfExists only ISSUES the delete; Crossplane then
	//    runs its own finalizer to delete the live GitHub repo/webhook/deploykey,
	//    which takes time and can fail (e.g. a provider token lacking delete_repo →
	//    403 "Must have admin rights"). Returning nil now would let the
	//    controller drop the GitRepository finalizer while the repo is still
	//    live behind a terminating MR — a false-positive teardown that orphans
	//    the repo. Report still-terminating so the finalizer is kept and the
	//    reconcile retries until the MRs disappear.
	pending, err := p.pendingManagedResources(ctx, cr)
	if err != nil {
		return err
	}
	if len(pending) > 0 {
		p.Log.Info(
			"github.teardown: waiting for crossplane managed resources to delete",
			"gitrepository",
			ctrlclient.ObjectKeyFromObject(cr),
			"pending",
			strings.Join(pending, ", "),
		)
		return fmt.Errorf(
			"waiting for crossplane managed resources to finish deleting: %s",
			strings.Join(pending, ", "),
		)
	}

	p.Log.Info("github.teardown: complete", "repository", repositoryResourceName(cr))
	p.recordEvent(
		cr,
		corev1.EventTypeNormal,
		"TeardownComplete",
		"GitHub repository resources deleted",
	)
	return nil
}

// pendingManagedResources returns the names of the Crossplane Repository,
// RepositoryWebhook, and DeployKey that still exist for cr (i.e. have been
// asked to delete but Crossplane has not finished reclaiming the live GitHub
// resource yet). An empty slice means teardown is genuinely complete.
//
// Uses unstructured Gets rather than the typed Repository/RepositoryWebhook/DeployKey:
// the controller-runtime cached client resolves a typed Get through the
// informer cache, which requires the corresponding List kind
// (RepositoryList/RepositoryWebhookList/DeployKeyList) to be registered in the
// scheme — and the api package registers only the singular kinds. Unstructured
// Gets carry their own GVK and avoid that requirement.
func (p *GitHubProvider) pendingManagedResources(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
) ([]string, error) {
	var pending []string

	check := func(kind, name string) error {
		obj := &unstructured.Unstructured{}
		obj.SetGroupVersionKind(SchemeGroupVersion.WithKind(kind))
		err := p.Client.Get(ctx, ctrlclient.ObjectKey{Name: name}, obj)
		switch {
		case err == nil:
			pending = append(pending, kind+"/"+name)
			return nil
		case apierrors.IsNotFound(err):
			return nil
		default:
			return fmt.Errorf("get %s %s: %w", kind, name, err)
		}
	}

	if err := check("Repository", repositoryResourceName(cr)); err != nil {
		return nil, err
	}
	if err := check("RepositoryWebhook", webhookResourceName(cr)); err != nil {
		return nil, err
	}
	if err := check("DeployKey", deployKeyResourceName(cr)); err != nil {
		return nil, err
	}

	return pending, nil
}
