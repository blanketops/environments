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

package conditions

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMerge_LastTransitionTimeMovesOnlyWithStatus(t *testing.T) {
	long := metav1.NewTime(time.Now().Add(-time.Hour).Truncate(time.Second))
	conds := []metav1.Condition{{Type: "Ready", Status: metav1.ConditionFalse, Reason: "R", LastTransitionTime: long}}

	Merge(&conds, metav1.Condition{Type: "Ready", Status: metav1.ConditionFalse, Reason: "R2", LastTransitionTime: metav1.Now()})
	if !conds[0].LastTransitionTime.Equal(&long) || conds[0].Reason != "R2" {
		t.Errorf("same status: %+v", conds[0])
	}

	Merge(&conds, metav1.Condition{Type: "Ready", Status: metav1.ConditionTrue, Reason: "R3"})
	if conds[0].LastTransitionTime.Equal(&long) || conds[0].LastTransitionTime.IsZero() {
		t.Errorf("status change: %+v", conds[0])
	}
}
