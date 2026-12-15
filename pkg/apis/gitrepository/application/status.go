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
contract state, or preserve domain flags. It just calls Status().Update() on the
passed GitRepository object (conditions + Contract already set by the domain). No re-fetch, no retries.
*/
package application

import (
	"context"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	sourcesv1alpha1 "github.com/blanketops/environments-api/api/sources/v1alpha1"
)

// StatusWriter persists the GitRepository CR status as-is.
// It does NOT derive conditions, manage contract state, or preserve domain flags.
// It just calls Status().Update() on the passed GitRepository object (conditions + Contract already set).
// No re-fetch, no retries, no merging — the caller handles all that.
type StatusWriter struct {
	// Client is the Kubernetes client used for status reads and writes.
	Client client.Client
	// Log is the logger instance for this writer.
	Log logr.Logger
}

// NewStatusWriter constructs a StatusWriter.
func NewStatusWriter(c client.Client, log logr.Logger) *StatusWriter {
	return &StatusWriter{
		Client: c,
		Log:    log.WithName("gitrepository-status-writer"),
	}
}

// Write persists the GitRepository CR status as-is.
// The caller must have already set conditions and Contract on the GitRepository object.
// This writer just calls Status().Update() — no re-fetch, no retries, no merging.
// superseded condition types are removed from the GitRepository's conditions before persisting.
func (w *StatusWriter) Write(ctx context.Context, cr *sourcesv1alpha1.GitRepository, superseded ...string) error {
	log := w.Log.WithValues("gitrepository", cr.Name, "namespace", cr.Namespace)

	// Remove superseded conditions
	for _, condType := range superseded {
		if removed := removeCondition(cr.Status.Conditions, condType); len(
			removed,
		) != len(
			cr.Status.Conditions,
		) {
			cr.Status.Conditions = removed
			log.Info("condition removed", "type", condType)
		}
	}

	if err := w.Client.Status().Update(ctx, cr); err != nil {
		log.Error(err, "failed to persist gitrepository status")
		return err
	}
	log.Info("gitrepository status persisted")
	return nil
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
