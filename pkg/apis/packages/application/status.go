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
Package application writes PackageResult back onto Package CR status.contract
and merges Conditions.

Four named conditions reflect the kapp-controller App lifecycle:

  - PackageFailed      (ConditionFalse)   — execution error or failed App phase
  - PackageApplied     (ConditionTrue)    — kapp App reconcile succeeded
  - PackageReconciling (ConditionUnknown) — App dispatched, outcome pending
  - PackagePending     (ConditionFalse)   — not yet started (no result, no error)

Superseded semantics (mirrors deployment):
  - Failure clears all positive states.
  - Applied clears all other states.
  - Reconciling clears failure and pending but preserves PackageApplied —
    the last known good state stays visible while a new kapp cycle runs.
  - Pending clears failure only.

buildCondition and setContract are package-level (not on PackageService)
because the kapp-controller App observer bypasses the service and calls
Write directly.

See also:
  - ./pkg/apis/packages/api/provider.go — Provider interface
  - ./pkg/apis/packages/domain/model.go — domain types
*/
package application

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	env1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/core/conditions"
	"github.com/blanketops/environments/pkg/apis/packages/domain"
)

// StatusWriter writes a PackageResult back onto a Package CR's status as
// the authoritative, user-facing PackageStatus.
type StatusWriter struct {
	Client client.Client
	Log    logr.Logger
}

// NewStatusWriter constructs a StatusWriter.
func NewStatusWriter(c client.Client, log logr.Logger) *StatusWriter {
	return &StatusWriter{
		Client: c,
		Log:    log.WithName("package-status-writer"),
	}
}

// Write derives contract status and a condition from result/runErr, sets the
// contract on pkg in memory, then re-fetches and persists via RetryOnConflict.
//
// A provider that fails may return no result — Write handles nil result safely.
// Called by both PackageService and the kapp-controller App observer.
func (w *StatusWriter) Write(
	ctx context.Context,
	pkg *env1alpha1.Package,
	result *domain.PackageResult,
	runErr error,
) error {
	cond, superseded, ok := buildCondition(result, runErr)
	if !ok {
		return nil
	}

	setContract(pkg, result, runErr)

	log := w.Log.WithValues("package", pkg.Name, "namespace", pkg.Namespace)
	log.Info("condition derived", "type", cond.Type, "status", cond.Status, "reason", cond.Reason)

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		latest := &env1alpha1.Package{}
		if err := w.Client.Get(ctx, client.ObjectKeyFromObject(pkg), latest); err != nil {
			log.Error(err, "failed to re-fetch package before status write")
			return err
		}

		// Re-apply contract on every retry attempt.
		latest.Status.Contract = pkg.Status.Contract

		// Remove superseded condition types, then merge the new one.
		for _, condType := range superseded {
			latest.Status.Conditions = removeCondition(latest.Status.Conditions, condType)
		}
		latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)

		if err := w.Client.Status().Update(ctx, latest); err != nil {
			log.Error(err, "failed to persist package status")
			return err
		}

		log.Info("package status persisted successfully")
		return nil
	})
}

// buildCondition derives the single condition for a package reconcile pass,
// the condition types it supersedes, and whether anything should be written.
//
// Returns (zero, nil, false) when both result and runErr are nil — there is
// nothing meaningful to persist.
//
// Package-level so the kapp-controller App observer can call Write without
// going through the service.
func buildCondition(result *domain.PackageResult, runErr error) (metav1.Condition, []string, bool) {
	now := metav1.NewTime(time.Now())
	switch {
	case runErr != nil:
		return metav1.Condition{
			Type:               "PackageFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "PackageFailed",
			Message:            runErr.Error(),
			LastTransitionTime: now,
		}, []string{"PackageApplied", "PackageReconciling", "PackagePending"}, true

	case result != nil && result.Phase == domain.PackagePhaseSucceeded:
		return metav1.Condition{
			Type:               "PackageApplied",
			Status:             metav1.ConditionTrue,
			Reason:             "PackageApplied",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"PackageFailed", "PackageReconciling", "PackagePending"}, true

	case result != nil && result.Phase == domain.PackagePhaseFailed:
		return metav1.Condition{
			Type:               "PackageFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "PackageFailed",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"PackageApplied", "PackageReconciling", "PackagePending"}, true

	case result != nil:
		// Covers Pending, Reconciling, Deploying, Applied, Drifted, Unknown,
		// and the kapp Executed-but-not-finished in-progress state.
		return metav1.Condition{
			Type:               "PackageReconciling",
			Status:             metav1.ConditionUnknown,
			Reason:             "PackageReconciling",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"PackageFailed", "PackagePending"}, true

	default:
		// nil result + nil error: nothing to write.
		return metav1.Condition{}, nil, false
	}
}

// setContract marshals a PackageStatus derived from result/runErr into
// pkg.Status.Contract. If result is nil a zero PackageStatus is used as the
// base before the runErr override is applied.
func setContract(pkg *env1alpha1.Package, result *domain.PackageResult, runErr error) {
	if result == nil {
		result = &domain.PackageResult{Phase: domain.PackagePhaseUnknown}
	}

	contractStatus := domain.PackageStatus{
		Phase:         result.Phase,
		Success:       result.Success,
		Message:       result.Message,
		DesiredRef:    result.DesiredRef,
		DesiredCommit: result.DesiredCommit,
		KappAction:    result.Kapp.Action,
		Diff:          result.Kapp.Diff,
		Executed:      result.Kapp.Executed,
		StartedAt:     result.StartedAt,
		FinishedAt:    result.FinishedAt,
	}
	if runErr != nil {
		contractStatus.Phase = domain.PackagePhaseFailed
		contractStatus.Success = false
		contractStatus.Message = runErr.Error()
	}

	raw, err := json.Marshal(contractStatus)
	if err == nil {
		pkg.Status.Contract = runtime.RawExtension{Raw: raw}
	}
}

// -----------------------------------------------------------------------------
// helpers
// -----------------------------------------------------------------------------

func mergeCondition(conds []metav1.Condition, newCond metav1.Condition) []metav1.Condition {
	conditions.Merge(&conds, newCond)
	return conds
}

func removeCondition(conds []metav1.Condition, condType string) []metav1.Condition {
	kept := conds[:0:0]
	for _, c := range conds {
		if c.Type != condType {
			kept = append(kept, c)
		}
	}
	return kept
}
