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

package domain

import (
	"errors"
	"fmt"
	"testing"
)

func TestDeploymentSentinel_IsNonNil(t *testing.T) {
	if ErrDeploymentFailed == nil {
		t.Fatal("ErrDeploymentFailed must not be nil")
	}
}

func TestDeploymentSentinel_WrappingPreservesIdentity(t *testing.T) {
	wrapped := fmt.Errorf("outer: %w", ErrDeploymentFailed)
	if !errors.Is(wrapped, ErrDeploymentFailed) {
		t.Error("errors.Is = false; wrapping must preserve identity")
	}
}

// --- DeploymentResult.Failure ---

func TestDeploymentResult_Failure_NilReceiverReturnsNil(t *testing.T) {
	var r *DeploymentResult
	if r.Failure() != nil {
		t.Error("nil receiver must return nil")
	}
}

func TestDeploymentResult_Failure_NonFailedPhaseReturnsNil(t *testing.T) {
	for _, phase := range []DeploymentPhase{
		DeploymentPhaseReady,
		DeploymentPhaseReconciling,
		DeploymentPhasePending,
		DeploymentPhaseDeploying,
	} {
		r := &DeploymentResult{Phase: phase}
		if r.Failure() != nil {
			t.Errorf("phase %q: Failure() must return nil for non-failed result", phase)
		}
	}
}

func TestDeploymentResult_Failure_FailedPhaseWrapsErrDeploymentFailed(t *testing.T) {
	r := &DeploymentResult{Phase: DeploymentPhaseFailed}
	err := r.Failure()
	if err == nil {
		t.Fatal("Failure() must return non-nil for failed phase")
	}
	if !errors.Is(err, ErrDeploymentFailed) {
		t.Errorf("Failure() = %v, want to wrap ErrDeploymentFailed", err)
	}
}

func TestDeploymentResult_Failure_IncludesFailedServiceUnitNames(t *testing.T) {
	r := &DeploymentResult{
		Phase: DeploymentPhaseFailed,
		ServiceUnits: []ServiceUnitResult{
			{Name: "api", Phase: ServiceUnitPhaseFailed, Error: "image not found"},
			{Name: "worker", Phase: ServiceUnitPhaseReady},
		},
	}
	err := r.Failure()
	if err == nil {
		t.Fatal("Failure() must return non-nil")
	}
	msg := err.Error()
	for _, want := range []string{"api", "image not found"} {
		if !contains(msg, want) {
			t.Errorf("Failure() message %q missing %q", msg, want)
		}
	}
	if contains(msg, "worker") {
		t.Errorf("Failure() message must not include non-failed unit 'worker'")
	}
}

func TestDeploymentResult_Failure_FallsBackToResultMessage(t *testing.T) {
	r := &DeploymentResult{Phase: DeploymentPhaseFailed, Message: "timeout"}
	err := r.Failure()
	if err == nil || !contains(err.Error(), "timeout") {
		t.Errorf("Failure() = %v, want message to include 'timeout'", err)
	}
}

func contains(s, sub string) bool {
	return len(sub) > 0 && len(s) >= len(sub) &&
		func() bool {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}()
}
