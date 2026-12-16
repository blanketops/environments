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
Package application persists Deployment conditions to the CR status subresource.

Four named conditions reflect deployment's natural 3-way terminal state plus a
pending baseline:

  - DeploymentFailed      (ConditionFalse)   — execution error or failed phase
  - DeploymentReady       (ConditionTrue)    — all service units reconciled
  - DeploymentReconciling (ConditionUnknown) — GitOps or imperative in progress
  - DeploymentPending     (ConditionFalse)   — not yet started

Superseded semantics:
  - Failure clears all positive states (Ready, Reconciling, Pending).
  - Ready clears all other states.
  - Reconciling clears failure and pending but intentionally preserves
    DeploymentReady — the last known good state stays visible while a new
    reconcile cycle runs.
  - Pending clears failure only.

buildCondition is package-level (not on DeploymentService) because the
Flux observer bypasses the service and calls WriteDeploymentResult directly.

See also:
  - ./pkg/apis/deployment/api/provider.go — Provider interface
  - ./pkg/apis/deployment/domain/model.go — domain types
*/
package application

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	env1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/core/conditions"
	"github.com/blanketops/environments/pkg/apis/deployment/domain"
)

// StatusWriter merges a Deployment's reconciliation outcome onto the CR's
// status subresource as contract status and conditions.
type StatusWriter struct {
	Client client.Client
	Log    logr.Logger
}

// NewStatusWriter constructs a StatusWriter.
func NewStatusWriter(c client.Client, log logr.Logger) *StatusWriter {
	return &StatusWriter{
		Client: c,
		Log:    log.WithName("deployment-status-writer"),
	}
}

// WriteDeploymentResult merges contract status and conditions onto the
// Deployment CR and persists. Uses RetryOnConflict + re-fetch on each attempt
// — concurrent writers (service and Flux observer) may bump resourceVersion
// between the reconciler's initial fetch and this write.
func (w *StatusWriter) WriteDeploymentResult(
	ctx context.Context,
	depl *env1alpha1.Deployment,
	result *domain.DeploymentResult,
	runErr error,
) error {
	log := w.Log.WithValues("deployment", depl.Name, "namespace", depl.Namespace)

	// Derive condition outside the retry loop — idempotent, no API calls.
	cond, superseded, ok := buildCondition(result, runErr, log)
	if !ok {
		return nil
	}

	// Marshal contract once — same value on every retry attempt.
	var contractRaw []byte
	if result != nil {
		raw, err := json.Marshal(result)
		if err != nil {
			log.Error(err, "failed to marshal deployment contract status")
			return err
		}
		contractRaw = raw
	}

	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		latest := &env1alpha1.Deployment{}
		if err := w.Client.Get(ctx, client.ObjectKeyFromObject(depl), latest); err != nil {
			log.Error(err, "failed to re-fetch deployment before status write")
			return err
		}

		// Re-apply contract status on every attempt.
		if contractRaw != nil {
			latest.Status.Contract = runtime.RawExtension{Raw: contractRaw}
			log.Info("contract status written", "phase", result.Phase, "message", result.Message)
		}

		// Remove superseded condition types.
		for _, condType := range superseded {
			latest.Status.Conditions = removeCondition(latest.Status.Conditions, condType)
		}
		// Remove legacy "Reconciling" condition written before the 4-condition model.
		meta.RemoveStatusCondition(&latest.Status.Conditions, "Reconciling")

		// Merge the new condition.
		latest.Status.Conditions = mergeCondition(latest.Status.Conditions, cond)
		log.Info("condition updated",
			"type", cond.Type,
			"status", cond.Status,
			"reason", cond.Reason,
		)

		if err := w.Client.Status().Update(ctx, latest); err != nil {
			log.Error(err, "failed to persist deployment status")
			return err
		}

		log.Info("deployment status persisted successfully")
		return nil
	})
}

// buildCondition derives the single condition for a deployment reconcile pass,
// the condition types it supersedes, and whether anything should be written.
//
// Returns (zero, nil, false) when both result and runErr are nil — nothing
// meaningful to persist.
//
// Package-level so the Flux observer can call WriteDeploymentResult without
// going through the service.
func buildCondition(result *domain.DeploymentResult, runErr error, log logr.Logger) (metav1.Condition, []string, bool) {
	now := metav1.NewTime(time.Now())
	switch {
	case runErr != nil:
		log.Info("deployment failed", "message", runErr.Error())
		return metav1.Condition{
			Type:               "DeploymentFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "DeploymentFailed",
			Message:            runErr.Error(),
			LastTransitionTime: now,
		}, []string{"DeploymentReady", "DeploymentReconciling", "DeploymentPending"}, true

	case result != nil && result.Phase == domain.DeploymentPhaseFailed:
		log.Info("deployment failed", "message", result.Message)
		return metav1.Condition{
			Type:               "DeploymentFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "DeploymentFailed",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"DeploymentReady", "DeploymentReconciling", "DeploymentPending"}, true

	case result != nil && result.Phase == domain.DeploymentPhaseReady:
		log.Info("deployment ready", "message", result.Message)
		return metav1.Condition{
			Type:               "DeploymentReady",
			Status:             metav1.ConditionTrue,
			Reason:             "DeploymentReady",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"DeploymentFailed", "DeploymentReconciling", "DeploymentPending"}, true

	case result != nil:
		// Covers Reconciling, Deploying, and any in-progress phase.
		log.Info("deployment reconciling", "phase", result.Phase)
		return metav1.Condition{
			Type:               "DeploymentReconciling",
			Status:             metav1.ConditionUnknown,
			Reason:             "DeploymentReconciling",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"DeploymentFailed", "DeploymentPending"}, true

	default:
		// nil result + nil error: nothing to write.
		return metav1.Condition{}, nil, false
	}
}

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
