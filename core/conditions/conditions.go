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
	"k8s.io/apimachinery/pkg/api/meta"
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
// It is shorthand for Merge; see Merge for the LastTransitionTime rule.
//
// The conditions pointer must not be nil.
func SetCondition(
	conditions *[]metav1.Condition,
	conditionType string,
	status metav1.ConditionStatus,
	reason, message string,
) {
	Merge(conditions, metav1.Condition{
		Type:    conditionType,
		Status:  status,
		Reason:  reason,
		Message: message,
	})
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
	return SetConditionWithTargetAt(conds, conditionType, status, reason, message, metav1.Now(), readyType, target)
}

// SetConditionWithTargetAt upserts conditionType at timestamp `at` and,
// when conditionType matches readyType and target is non-nil, syncs Ready,
// Reason, and LastUpdated using the exact same timestamp.
func SetConditionWithTargetAt(
	conds *[]metav1.Condition,
	conditionType string,
	status metav1.ConditionStatus,
	reason, message string,
	at metav1.Time,
	readyType string,
	target CoreStatusTarget,
) metav1.Time {
	if at.IsZero() {
		at = metav1.Now()
	}

	if conds != nil {
		if *conds == nil {
			*conds = []metav1.Condition{}
		}

		cond := metav1.Condition{
			Type:               conditionType,
			Status:             status,
			Reason:             reason,
			Message:            message,
			LastTransitionTime: at,
		}

		if existing := meta.FindStatusCondition(*conds, conditionType); existing != nil && existing.Status != status {
			cond.LastTransitionTime = at
		}

		meta.SetStatusCondition(conds, cond)
	}

	if target != nil && readyType != "" && conditionType == readyType {
		target.SetCoreStatus(status == ConditionTrue, reason, at)
	}

	return at
}

// Merge upserts cond by Type. LastTransitionTime moves only when Status
// changes, so writing the same observation twice leaves the object unchanged
// and does not produce another watch event.
func Merge(conditions *[]metav1.Condition, cond metav1.Condition) {
	if *conditions == nil {
		*conditions = []metav1.Condition{}
	}

	if existing := meta.FindStatusCondition(*conditions, cond.Type); existing != nil && existing.Status != cond.Status {
		if cond.LastTransitionTime.IsZero() {
			cond.LastTransitionTime = metav1.Now()
		}
	}

	meta.SetStatusCondition(conditions, cond)
}

// Remove removes all conditions of the given type from the slice.
func Remove(conds []metav1.Condition, condType string) []metav1.Condition {
	kept := conds[:0:0]
	for _, c := range conds {
		if c.Type != condType {
			kept = append(kept, c)
		}
	}
	return kept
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
