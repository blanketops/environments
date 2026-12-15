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
Package application persists GitRepository conditions and contract status to the CR
status subresource.

StatusWriter is the single persistence boundary for the gitrepository observer.
It accepts a GitRepository CR whose status has already been mutated in-memory by
buildContractAndConditions, re-fetches the latest version to avoid resourceVersion
conflicts, removes superseded condition types, merges the new conditions, copies
the contract, and calls Status().Update.

See also:
  - ./pkg/apis/gitrepository/domain/model.go — GitRepositoryStatus type persisted here
*/
package application

import (
	"context"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
)

// StatusWriter persists GitRepository status to the API server.
// It owns the persistence boundary: the observer layer mutates the CR
// in-memory; StatusWriter re-fetches, merges, and writes.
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

// Write persists the in-memory status mutations on cr to the API server.
//
// superseded lists condition types that should be removed before the new
// conditions are merged. Returns the raw API error — conflict handling is
// the controller's responsibility via controller-runtime requeue.
func (w *StatusWriter) Write(
	ctx context.Context,
	cr *sourcesv1alpha1.GitRepository,
	superseded ...string,
) error {
	log := w.Log.WithValues("gitrepository", cr.Name, "namespace", cr.Namespace)

	latest := &sourcesv1alpha1.GitRepository{}
	if err := w.Client.Get(ctx, client.ObjectKeyFromObject(cr), latest); err != nil {
		log.Error(err, "failed to re-fetch gitrepository before status write")
		return err
	}

	// Remove superseded condition types.
	for _, condType := range superseded {
		if removed := removeCondition(latest.Status.Conditions, condType); len(removed) != len(latest.Status.Conditions) {
			latest.Status.Conditions = removed
			log.Info("condition removed", "type", condType)
		}
	}

	// Merge conditions from the in-memory CR.
	for _, cond := range cr.Status.Conditions {
		latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)
		log.Info("condition merged", "type", cond.Type, "status", cond.Status, "reason", cond.Reason)
	}
	log.Info("gitrepository status persisted")
	return nil
}

	// Copy contract status written by buildContractAndConditions.
	if len(cr.Status.Contract.Raw) > 0 {
		latest.Status.Contract = cr.Status.Contract
		log.Info("contract persisted")
	}

	if err := w.Client.Status().Update(ctx, latest); err != nil {
		log.Error(err, "failed to persist gitrepository status")
		return err
	}

	log.Info("gitrepository status persisted successfully")
	return nil
}

func mergeCondition(conds []metav1.Condition, newCond metav1.Condition) []metav1.Condition {
	for i, c := range conds {
		if c.Type == newCond.Type {
			conds[i] = newCond
			return conds
		}
	}
	return append(conds, newCond)
}

func removeCondition(conds []metav1.Condition, condType string) []metav1.Condition {
	out := conds[:0]
	for _, c := range conds {
		if c.Type != condType {
			out = append(out, c)
		}
	}
	return out
}
