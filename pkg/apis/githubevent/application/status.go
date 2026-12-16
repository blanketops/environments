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
GitHubEvent domain's in-memory conditions and the CR status subresource.

Two methods serve two callers with different freshness guarantees:
  - Write: for the githubevent observer, which fetches the object immediately
    before calling this. No re-fetch is done; conditions are merged and the
    in-memory contract (already set by the observer) is persisted as-is.
  - WriteReplacing: for the service, which may hold a stale object. Re-fetches
    before writing, removes superseded condition types, merges new conditions,
    and carries the in-memory contract through.
*/
package application

import (
	"context"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	eventsv1alpha1 "github.com/blanketops/environments-api/api/events/v1alpha1"
	"github.com/blanketops/environments/core/conditions"
)

// StatusWriter persists GitHubEvent conditions to the CR status.
// It does NOT derive conditions, manage contract state, or preserve domain flags.
type StatusWriter struct {
	Client client.Client
	Log    logr.Logger
}

// NewStatusWriter constructs a StatusWriter.
func NewStatusWriter(c client.Client, log logr.Logger) *StatusWriter {
	return &StatusWriter{Client: c, Log: log.WithName("githubevent-status-writer")}
}

// Write persists a GitHubEvent whose conditions and contract have already been
// set in memory by the caller (e.g. the githubevent observer, which fetches the
// object immediately before calling this). No re-fetch is done.
func (w *StatusWriter) Write(ctx context.Context, gh *eventsv1alpha1.GitHubEvent, conds ...metav1.Condition) error {
	if gh == nil {
		return nil
	}
	log := w.Log.WithValues("githubevent", gh.Name, "namespace", gh.Namespace)
	for _, cond := range conds {
		gh.Status.Conditions = mergeCondition(gh.Status.Conditions, cond)
		log.Info("condition merged", "type", cond.Type, "status", cond.Status, "reason", cond.Reason)
	}
	if err := w.Client.Status().Update(ctx, gh); err != nil {
		log.Error(err, "failed to persist githubevent status")
		return err
	}
	log.Info("githubevent status persisted")
	return nil
}

// WriteReplacing re-fetches the GitHubEvent, removes the condition types listed
// in superseded, merges the new conditions, carries any in-memory contract
// through, and persists via Status().Update().
//
// Re-fetching before writing avoids clobbering concurrent writes from the
// githubevent observer.
func (w *StatusWriter) WriteReplacing(
	ctx context.Context,
	gh *eventsv1alpha1.GitHubEvent,
	superseded []string,
	conds ...metav1.Condition,
) error {
	log := w.Log.WithValues("githubevent", gh.Name, "namespace", gh.Namespace)

	latest := &eventsv1alpha1.GitHubEvent{}
	if err := w.Client.Get(ctx, client.ObjectKeyFromObject(gh), latest); err != nil {
		log.Error(err, "failed to re-fetch githubevent before status write")
		return err
	}

	for _, condType := range superseded {
		latest.Status.Conditions = removeCondition(latest.Status.Conditions, condType)
	}
	for _, cond := range conds {
		latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)
		log.Info("condition merged", "type", cond.Type, "status", cond.Status, "reason", cond.Reason)
	}
	if len(gh.Status.Contract.Raw) > 0 {
		latest.Status.Contract = gh.Status.Contract
		log.Info("contract persisted")
	}

	if err := w.Client.Status().Update(ctx, latest); err != nil {
		log.Error(err, "failed to persist githubevent status")
		return err
	}
	log.Info("githubevent status persisted")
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
