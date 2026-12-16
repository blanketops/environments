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

package application

import (
	"encoding/json"
	"errors"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	buildv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
	"github.com/blanketops/environments/pkg/apis/build/domain"
	bldResolution "github.com/blanketops/environments/resolution/build/resolve"
)

func newTestBuildService() *BuildService {
	// Collaborators are nil — both buildCondition and setContract operate only
	// on their arguments and do not touch mapper, status, or backend.
	return &BuildService{}
}

// --- buildCondition ---

func TestBuildService_BuildCondition_RunError_YieldsBuildFailed(t *testing.T) {
	svc := newTestBuildService()
	runErr := errors.New("shipwright unavailable")
	cond, superseded := svc.buildCondition(domain.BuildResult{}, runErr)

	if cond.Type != "BuildFailed" {
		t.Errorf("Type = %q, want BuildFailed", cond.Type)
	}
	if cond.Status != metav1.ConditionFalse {
		t.Errorf("Status = %q, want False", cond.Status)
	}
	if cond.Message != runErr.Error() {
		t.Errorf("Message = %q, want %q", cond.Message, runErr.Error())
	}
	wantSuperseded := []string{"BuildSuccess", "BuildReady", "BuildPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildService_BuildCondition_Success_YieldsBuildSuccess(t *testing.T) {
	svc := newTestBuildService()
	cond, superseded := svc.buildCondition(domain.BuildResult{Success: true, Message: "done"}, nil)

	if cond.Type != "BuildSuccess" {
		t.Errorf("Type = %q, want BuildSuccess", cond.Type)
	}
	if cond.Status != metav1.ConditionTrue {
		t.Errorf("Status = %q, want True", cond.Status)
	}
	wantSuperseded := []string{"BuildFailed", "BuildPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildService_BuildCondition_Triggered_YieldsBuildReady(t *testing.T) {
	svc := newTestBuildService()
	cond, superseded := svc.buildCondition(domain.BuildResult{Triggered: true}, nil)

	if cond.Type != "BuildReady" {
		t.Errorf("Type = %q, want BuildReady", cond.Type)
	}
	if cond.Status != metav1.ConditionTrue {
		t.Errorf("Status = %q, want True", cond.Status)
	}
	wantSuperseded := []string{"BuildFailed", "BuildPending"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

func TestBuildService_BuildCondition_Default_YieldsBuildPending(t *testing.T) {
	svc := newTestBuildService()
	// Neither error, nor success, nor triggered — not yet dispatched.
	cond, superseded := svc.buildCondition(domain.BuildResult{}, nil)

	if cond.Type != "BuildPending" {
		t.Errorf("Type = %q, want BuildPending", cond.Type)
	}
	if cond.Status != metav1.ConditionFalse {
		t.Errorf("Status = %q, want False", cond.Status)
	}
	wantSuperseded := []string{"BuildFailed"}
	if len(superseded) != len(wantSuperseded) {
		t.Errorf("superseded = %v, want %v", superseded, wantSuperseded)
	}
}

// --- setContract ---

func newTestResolvedBuild(existingContract []byte) *bldResolution.ResolvedBuild {
	build := &buildv1alpha1.Build{Name: "api", Namespace: "default"}
	if existingContract != nil {
		build.Status.Contract = runtime.RawExtension{Raw: existingContract}
	}
	return &bldResolution.ResolvedBuild{Build: build}
}

func TestBuildService_SetContract_RunError_PhaseIsFailed(t *testing.T) {
	svc := newTestBuildService()
	resolved := newTestResolvedBuild(nil)

	svc.setContract(resolved, domain.BuildResult{}, errors.New("boom"))

	var status domain.BuildStatus
	if err := json.Unmarshal(resolved.Build.Status.Contract.Raw, &status); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if status.Phase != "BUILD_PHASE_FAILED" {
		t.Errorf("Phase = %q, want BUILD_PHASE_FAILED", status.Phase)
	}
}

func TestBuildService_SetContract_Triggered_PhaseIsRunning(t *testing.T) {
	svc := newTestBuildService()
	resolved := newTestResolvedBuild(nil)

	svc.setContract(resolved, domain.BuildResult{Triggered: true}, nil)

	var status domain.BuildStatus
	if err := json.Unmarshal(resolved.Build.Status.Contract.Raw, &status); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if status.Phase != "BUILD_PHASE_RUNNING" {
		t.Errorf("Phase = %q, want BUILD_PHASE_RUNNING", status.Phase)
	}
	if !status.Triggered {
		t.Error("Triggered must be true")
	}
}

func TestBuildService_SetContract_Default_PhaseIsPending(t *testing.T) {
	svc := newTestBuildService()
	resolved := newTestResolvedBuild(nil)

	svc.setContract(resolved, domain.BuildResult{}, nil)

	var status domain.BuildStatus
	if err := json.Unmarshal(resolved.Build.Status.Contract.Raw, &status); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if status.Phase != "BUILD_PHASE_PENDING" {
		t.Errorf("Phase = %q, want BUILD_PHASE_PENDING", status.Phase)
	}
}

func TestBuildService_SetContract_PreservesExistingImage(t *testing.T) {
	svc := newTestBuildService()
	existing, _ := json.Marshal(domain.BuildStatus{Image: "registry/api:v1@sha256:abc"})
	resolved := newTestResolvedBuild(existing)

	// New result does not carry an image (build failed or pending).
	svc.setContract(resolved, domain.BuildResult{}, errors.New("oops"))

	var status domain.BuildStatus
	if err := json.Unmarshal(resolved.Build.Status.Contract.Raw, &status); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if status.Image != "registry/api:v1@sha256:abc" {
		t.Errorf("Image = %q; existing image must be preserved across a failed run", status.Image)
	}
}
