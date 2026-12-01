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
contract state, or preserve domain flags. Condition semantics belong to the
domain; this writer only merges what it is handed and persists it. The one
concern it does own is write safety under concurrency — the Build status has
two writers (the build reconciler and the buildrun-observer, per the CQRS
split), so every persist is conflict-retried against a fresh read.
*/
package application

import (
	"context"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	retry "k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	buildv1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
)

// StatusWriter persists Build conditions to the CR status.
// It does NOT derive conditions, manage contract state, or preserve domain flags.
// Callers pass the Build CR with conditions already set; this writer merges and persists.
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

// Write merges the provided conditions into the Build CR status and persists.
// Uses RetryOnConflict + re-fetch on each attempt — the buildrun-observer
// writes BuildSuccess concurrently which bumps resourceVersion between the
// reconciler's initial fetch and this write, causing conflicts. Re-fetching
// on every retry attempt guarantees we always write to the latest version.
//
// The caller's Build object is used only as a lookup key for its conditions
// — its local status is NOT refreshed from the re-fetched latest version.
// The one exception is Status.Contract: if the caller has populated it
// (buildrun-observer does, to carry ExecutionRef/BuildHash/Success/Triggered
// for build-observer's applyRetry to read back), it is persisted verbatim
// alongside the conditions. Callers that leave Contract empty (the primary
// BuildService.Reconcile path today) see no change in behavior.
func (w *StatusWriter) Write(
	ctx context.Context,
	build *buildv1.Build,
	conditions ...metav1.Condition,
) error {
	return w.WriteReplacing(ctx, build, nil, conditions...)
}

// WriteReplacing behaves like Write and, in the same update, removes the
// condition types listed in superseded. Use it when the conditions being
// written make earlier ones false: a succeeded run supersedes BuildFailed, a
// failed run supersedes BuildSuccess. Merging alone would leave both on the
// Build. A type that is also in conditions is written, not removed.
func (w *StatusWriter) WriteReplacing(
	ctx context.Context,
	build *buildv1.Build,
	superseded []string,
	conditions ...metav1.Condition,
) error {
	log := w.Log.WithValues("build", build.Name, "namespace", build.Namespace)
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		// Re-fetch latest version — resourceVersion may have been bumped by
		// the buildrun-observer between the reconciler's initial fetch and here.
		latest := &buildv1.Build{}
		if err := w.Client.Get(ctx, client.ObjectKeyFromObject(build), latest); err != nil {
			log.Error(err, "failed to re-fetch build before status write")
			return err
		}
		for _, condType := range superseded {
			if removed := removeCondition(latest.Status.Conditions, condType); len(
				removed,
			) != len(
				latest.Status.Conditions,
			) {
				latest.Status.Conditions = removed
				log.Info("condition removed", "type", condType)
			}
		}
		for _, cond := range conditions {
			latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)
			log.Info(
				"condition merged",
				"type",
				cond.Type,
				"status",
				cond.Status,
				"reason",
				cond.Reason,
			)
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
	})
}

// mergeCondition upserts newCond into conds by Type — replace on match,
// append otherwise. The replacement is unconditional: newCond is written
// as given, including its LastTransitionTime, even when Status is
// unchanged from the existing condition. Transition-time preservation is
// the condition producer's responsibility, not this writer's.
func mergeCondition(conds []metav1.Condition, newCond metav1.Condition) []metav1.Condition {
	for i, c := range conds {
		if c.Type == newCond.Type {
			conds[i] = newCond
			return conds
		}
	}
	return append(conds, newCond)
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
