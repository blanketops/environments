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
Package api defines Crossplane upjet-github managed resource types for repository and webhook.

See also:
  - ./pkg/apis/gitrepository/application/service.go — orchestrates reconciliation using this provider
*/
package api

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// SchemeGroupVersion mirrors the upjet-github provider CRD API group
// installed in the cluster. upbound/provider-github does not ship importable
// Go types — these structs own the schema locally.
var (
	SchemeGroupVersion = schema.GroupVersion{
		Group:   "repo.github.upbound.io",
		Version: "v1alpha1",
	}
	AddToScheme   = schemeBuilder.AddToScheme
	schemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)
)

func addKnownTypes(s *runtime.Scheme) error {
	s.AddKnownTypes(SchemeGroupVersion,
		&Repository{},
		&RepositoryWebhook{},
		&DeployKey{},
	)
	metav1.AddToGroupVersion(s, SchemeGroupVersion)
	return nil
}

// ── Repository ────────────────────────────────────────────────────────────────

// Repository mirrors the upjet-github provider's Repository CRD.
// upbound/provider-github does not ship importable Go types, so this
// struct owns the schema locally.
type Repository struct {
	metav1.TypeMeta   `               json:",inline"`
	metav1.ObjectMeta `               json:"metadata,omitempty"`
	Spec              RepositorySpec `json:"spec"`
}

func (r *Repository) DeepCopyObject() runtime.Object {
	out := new(Repository)
	*out = *r
	out.ObjectMeta = *r.DeepCopy()
	return out
}

// RepositorySpec is the spec of a Repository resource.
type RepositorySpec struct {
	ProviderConfigRef ProviderConfigRef    `json:"providerConfigRef"`
	ForProvider       RepositoryParameters `json:"forProvider"`
}

// RepositoryParameters are the upjet-github Terraform parameters for a
// Repository.
type RepositoryParameters struct {
	Name       *string `json:"name"`
	Visibility *string `json:"visibility"`
}

// ── RepositoryWebhook ─────────────────────────────────────────────────────────

// RepositoryWebhook mirrors the upjet-github provider's RepositoryWebhook
// CRD. See Repository for why this is defined locally.
type RepositoryWebhook struct {
	metav1.TypeMeta   `                      json:",inline"`
	metav1.ObjectMeta `                      json:"metadata,omitempty"`
	Spec              RepositoryWebhookSpec `json:"spec"`
}

func (r *RepositoryWebhook) DeepCopyObject() runtime.Object {
	out := new(RepositoryWebhook)
	*out = *r
	out.ObjectMeta = *r.DeepCopy()
	out.Spec.ForProvider = r.Spec.ForProvider.deepCopy()
	return out
}

// RepositoryWebhookSpec is the spec of a RepositoryWebhook resource.
type RepositoryWebhookSpec struct {
	ProviderConfigRef ProviderConfigRef           `json:"providerConfigRef"`
	ForProvider       RepositoryWebhookParameters `json:"forProvider"`
}

// RepositoryWebhookParameters are the upjet-github Terraform parameters for
// a RepositoryWebhook.
type RepositoryWebhookParameters struct {
	Active        *bool                                      `json:"active"`
	Events        []*string                                  `json:"events"`
	Repository    *string                                    `json:"repository"`
	Configuration []RepositoryWebhookConfigurationParameters `json:"configuration"`
}

func (p RepositoryWebhookParameters) deepCopy() RepositoryWebhookParameters {
	out := p
	out.Events = append([]*string(nil), p.Events...)
	out.Configuration = append([]RepositoryWebhookConfigurationParameters(nil), p.Configuration...)
	for i := range out.Configuration {
		if ct := out.Configuration[i].ContentType; ct != nil {
			v := *ct
			out.Configuration[i].ContentType = &v
		}
		if sr := out.Configuration[i].SecretSecretRef; sr != nil {
			v := *sr
			out.Configuration[i].SecretSecretRef = &v
		}
	}
	return out
}

// RepositoryWebhookConfigurationParameters mirrors the Terraform configuration
// block. URLSecretRef sources the hook URL from a Secret — Crossplane's native
// pattern for sensitive fields. ContentType selects the webhook payload
// encoding ("json" so Argo Events can address body.* fields as top-level JSON;
// the GitHub default "form" wraps the payload and breaks that). SecretSecretRef
// sources the HMAC secret GitHub signs deliveries with; without it GitHub sends
// no X-Hub-Signature and a secret-configured Argo Events eventsource rejects the
// delivery as "missing signature".
type RepositoryWebhookConfigurationParameters struct {
	URLSecretRef    SecretKeyRef  `json:"urlSecretRef"`
	ContentType     *string       `json:"contentType,omitempty"`
	SecretSecretRef *SecretKeyRef `json:"secretSecretRef,omitempty"`
}

// ── Shared ────────────────────────────────────────────────────────────────────

// ProviderConfigRef identifies the Crossplane ProviderConfig to use.
type ProviderConfigRef struct {
	Name string `json:"name"`
}

// SecretKeyRef is a reference to a key within a Kubernetes Secret.
type SecretKeyRef struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Key       string `json:"key"`
}

// ── DeployKey ──────────────────────────────────────────────────────────────────

// DeployKey mirrors the upjet-github provider's DeployKey CRD.
type DeployKey struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DeployKeySpec `json:"spec"`
}

func (d *DeployKey) DeepCopyObject() runtime.Object {
	out := new(DeployKey)
	*out = *d
	out.ObjectMeta = *d.DeepCopy()
	return out
}

// DeployKeySpec is the spec of a DeployKey resource.
type DeployKeySpec struct {
	ProviderConfigRef ProviderConfigRef    `json:"providerConfigRef"`
	ForProvider       DeployKeyParameters `json:"forProvider"`
}

// DeployKeyParameters are the upjet-github Terraform parameters for a DeployKey.
type DeployKeyParameters struct {
	Title      *string `json:"title"`
	Key        *string `json:"key"`
	ReadOnly   *bool   `json:"readOnly"`
	Repository *string `json:"repository"`
}
