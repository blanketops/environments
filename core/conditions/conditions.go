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
Package conditions owns condition management. Conditions are the canonical
mechanism for communicating reconciliation state on a CR's status
subresource. Every domain writes conditions at each stage of its pipeline
via SetCondition so that operators and tooling can observe fine-grained
progress without reading logs.

Condition types are domain-defined (e.g. "BuildResolved", "BuildTriggered")
and written at each reconciliation stage. The three status aliases here
(ConditionTrue, ConditionFalse, ConditionUnknown) are re-exported from
metav1 so domain code imports only conditions and never reaches into
k8s.io directly for condition status values.
*/
package conditions

import (
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Re-exported metav1 condition status constants. Domain code uses these
// aliases so condition writes read naturally at the call site:
//
//	conditions.SetCondition(&cr.Status.Conditions, "BuildResolved", conditions.ConditionTrue, ...)
const (
	ConditionTrue    = metav1.ConditionTrue
	ConditionFalse   = metav1.ConditionFalse
	ConditionUnknown = metav1.ConditionUnknown
)

// CoreStatusTarget receives core status summary fields derived from a
// readiness condition so status/contract layers stay aligned.
type CoreStatusTarget interface {
	SetCoreStatus(ready bool, reason string, lastUpdated metav1.Time)
}

// SetCondition upserts a condition into a CR's conditions slice.
//
// If a condition of the same Type already exists, its Status, Reason,
// Message, and LastTransitionTime are updated in place. If no matching
// condition exists, a new one is appended.
//
// Called by domains at each pipeline stage to record progress:
//
//	conditions.SetCondition(&build.Status.Conditions, "BuildResolved", conditions.ConditionTrue, "Resolved", "...")
//	conditions.SetCondition(&build.Status.Conditions, "BuildTriggered", conditions.ConditionFalse, "TriggerFailed",
//
// err.Error())
//
// The conditions pointer must not be nil; a nil slice is initialised
// on first write.
func SetCondition(
	conds *[]metav1.Condition,
	conditionType string,
	status metav1.ConditionStatus,
	reason, message string,
) {
	SetConditionWithTargetAt(conds, conditionType, status, reason, message, time.Now(), "", nil)
}

// SetConditionWithTarget upserts conditionType using the current time and,
// when conditionType matches readyType, forwards Ready, Reason, and
// LastUpdated to target.
func SetConditionWithTarget(
	conds *[]metav1.Condition,
	conditionType string,
	status metav1.ConditionStatus,
	reason, message string,
	readyType string,
	target CoreStatusTarget,
) metav1.Time {
	return SetConditionWithTargetAt(conds, conditionType, status, reason, message, time.Now(), readyType, target)
}

// SetConditionWithTargetAt upserts conditionType at timestamp `at` and,
// when conditionType matches readyType and target is non-nil, syncs Ready,
// Reason, and LastUpdated using the exact same timestamp.
func SetConditionWithTargetAt(
	conds *[]metav1.Condition,
	conditionType string,
	status metav1.ConditionStatus,
	reason, message string,
	at time.Time,
	readyType string,
	target CoreStatusTarget,
) metav1.Time {
	if at.IsZero() {
		at = time.Now()
	}
	now := metav1.NewTime(at)

	if conds != nil {
		if *conds == nil {
			*conds = []metav1.Condition{}
		}

		updated := false
		for i, cond := range *conds {
			if cond.Type == conditionType {
				(*conds)[i].Status = status
				(*conds)[i].Reason = reason
				(*conds)[i].Message = message
				(*conds)[i].LastTransitionTime = now
				updated = true
				break
			}
		}

		if !updated {
			*conds = append(*conds, metav1.Condition{
				Type:               conditionType,
				Status:             status,
				Reason:             reason,
				Message:            message,
				LastTransitionTime: now,
			})
		}
	}

	if target != nil && readyType != "" && conditionType == readyType {
		target.SetCoreStatus(status == ConditionTrue, reason, now)
	}

	return now
}

// GetCondition returns a pointer to the condition matching conditionType,
// or nil if no such condition exists. The pointer is into the slice —
// callers must not retain it across mutations of the conditions slice.
func GetCondition(conditions []metav1.Condition, conditionType string) *metav1.Condition {
	for i := range conditions {
		if conditions[i].Type == conditionType {
			return &conditions[i]
		}
	}
	return nil
}

// HasCondition reports whether a condition of the given type and status
// exists in the slice. Useful for predicate checks without needing the
// full condition struct.
//
//	if conditions.HasCondition(build.Status.Conditions, "BuildResolved", conditions.ConditionTrue) { ... }
func HasCondition(
	conds []metav1.Condition,
	conditionType string,
	status metav1.ConditionStatus,
) bool {
	for _, cond := range conds {
		if cond.Type == conditionType && cond.Status == status {
			return true
		}
	}
	return false
}
