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
This file owns the StatusWriter — the persistence boundary between the
GitRepository domain's in-memory conditions and the CR status subresource.

The StatusWriter is deliberately dumb: it does not derive conditions, manage
contract state, or preserve domain flags. Condition semantics belong to the
service; this writer only merges what it is handed and persists it.

WriteReplacing re-fetches before writing so concurrent writes from the
gitrepository observer (which reflects Crossplane resource readiness back
onto this CR) do not get clobbered by a stale base object.
*/
package application

import (
	"context"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
	"github.com/blanketops/environments/core/conditions"
)

// StatusWriter persists GitRepository conditions to the CR status.
// It does NOT derive conditions, manage contract state, or preserve domain flags.
type StatusWriter struct {
	Client client.Client
	Log    logr.Logger
}

// NewStatusWriter constructs a StatusWriter.
func NewStatusWriter(c client.Client, log logr.Logger) *StatusWriter {
	return &StatusWriter{
		Client: c,
		Log:    log.WithName("gitrepository-status-writer"),
	}
}

// Write persists a GitRepository whose conditions and contract have already
// been set in memory by the caller (e.g. the gitrepository observer, which
// fetches the object immediately before calling this). No re-fetch is done.
// superseded condition types are removed before persisting.
func (w *StatusWriter) Write(ctx context.Context, cr *sourcesv1alpha1.GitRepository, superseded ...string) error {
	log := w.Log.WithValues("gitrepository", cr.Name, "namespace", cr.Namespace)
	for _, condType := range superseded {
		cr.Status.Conditions = removeCondition(cr.Status.Conditions, condType)
	}
	if err := w.Client.Status().Update(ctx, cr); err != nil {
		log.Error(err, "failed to persist gitrepository status")
		return err
	}
	log.Info("gitrepository status persisted")
	return nil
}

// WriteReplacing re-fetches the GitRepository, removes the condition types
// listed in superseded, merges the new conditions, carries any in-memory
// contract through, and persists via Status().Update().
//
// Re-fetching before writing avoids clobbering concurrent writes from the
// gitrepository observer, which reflects Crossplane resource readiness back
// onto the same status subresource.
func (w *StatusWriter) WriteReplacing(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
	superseded []string,
	conds ...metav1.Condition,
) error {
	log := w.Log.WithValues("gitrepository", cr.Name, "namespace", cr.Namespace)

	latest := &sourcesv1alpha1.GitRepository{}
	if err := w.Client.Get(ctx, client.ObjectKeyFromObject(cr), latest); err != nil {
		log.Error(err, "failed to re-fetch gitrepository before status write")
		return err
	}

	for _, condType := range superseded {
		latest.Status.Conditions = removeCondition(latest.Status.Conditions, condType)
	}
	for _, cond := range conds {
		latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)
		log.Info("condition merged", "type", cond.Type, "status", cond.Status, "reason", cond.Reason)
	}
	if len(cr.Status.Contract.Raw) > 0 {
		latest.Status.Contract = cr.Status.Contract
		log.Info("contract persisted")
	}

	if err := w.Client.Status().Update(ctx, latest); err != nil {
		log.Error(err, "failed to persist gitrepository status")
		return err
	}
	log.Info("gitrepository status persisted")
	return nil
}

// mergeCondition upserts newCond by Type; delegates to core conditions.Merge.
func mergeCondition(conds []metav1.Condition, newCond metav1.Condition) []metav1.Condition {
	conditions.Merge(&conds, newCond)
	return conds
}

// removeCondition returns conds without the condition of the given type.
func removeCondition(conds []metav1.Condition, condType string) []metav1.Condition {
	kept := conds[:0:0]
	for _, c := range conds {
		if c.Type != condType {
			kept = append(kept, c)
		}
	}
	return kept
}
