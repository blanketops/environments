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
This file owns the StatusWriter — the persistence boundary between the Build
domain's in-memory conditions and the CR status subresource.

The StatusWriter is deliberately dumb: it does not derive conditions, manage
contract state, or preserve domain flags. It just calls Status().Update() on the
passed Build object (conditions + Contract already set by the domain). No re-fetch, no retries.
*/
package application

import (
	"context"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	buildv1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/core/conditions"
)

// StatusWriter persists the Build CR status as-is.
// It does NOT derive conditions, manage contract state, or preserve domain flags.
// It just calls Status().Update() on the passed Build object (conditions + Contract already set).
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
		Log:    log.WithName("build-status-writer"),
	}
}

// Write persists the Build CR status as-is.
// The caller must have already set conditions and Contract on the Build object.
// This writer just calls Status().Update() — no re-fetch, no retries, no merging.
func (w *StatusWriter) Write(
	ctx context.Context,
	build *buildv1.Build,
	conds ...metav1.Condition,
) error {
	return w.WriteReplacing(ctx, build, nil, conds...)
}

// WriteReplacing behaves like Write and, in the same update, removes the
// condition types listed in superseded. Use it when the conditions being
// written make earlier ones false: a succeeded run supersedes BuildFailed, a
// failed run supersedes BuildSuccess. Merging alone would leave both on the
// Build. A type that is also in conditions is written, not removed.
//
// Returns the raw API error — conflict handling is the controller's
// responsibility via controller-runtime requeue.
func (w *StatusWriter) WriteReplacing(
	ctx context.Context,
	build *buildv1.Build,
	superseded []string,
	conds ...metav1.Condition,
) error {
	log := w.Log.WithValues("build", build.Name, "namespace", build.Namespace)
	latest := &buildv1.Build{}
	if err := w.Client.Get(ctx, client.ObjectKeyFromObject(build), latest); err != nil {
		log.Error(err, "failed to re-fetch build before status write")
		return err
	}
	for _, condType := range superseded {
		if removed := removeCondition(latest.Status.Conditions, condType); len(removed) != len(latest.Status.Conditions) {
			latest.Status.Conditions = removed
			log.Info("condition removed", "type", condType)
		}
	}
	for _, cond := range conditions {
		latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)
		log.Info("condition merged", "type", cond.Type, "status", cond.Status, "reason", cond.Reason)
	}
	if len(build.Status.Contract.Raw) > 0 {
		latest.Status.Contract = build.Status.Contract
		log.Info("contract persisted")
	}
	if err := w.Client.Status().Update(ctx, latest); err != nil {
		log.Error(err, "failed to persist build status")
		return err
	}
	log.Info("build status persisted")
	return nil
}

// mergeCondition upserts newCond by Type; see conditions.Merge.
func mergeCondition(conds []metav1.Condition, newCond metav1.Condition) []metav1.Condition {
	conditions.Merge(&conds, newCond)
	return conds
}
