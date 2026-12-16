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
	"testing"
)

// --- PackageError hierarchy ---

func TestInvalidSpecError(t *testing.T) {
	e := InvalidSpecError{Msg: "strategy missing"}
	if e.Error() != "invalid package spec: strategy missing" {
		t.Errorf("Error() = %q", e.Error())
	}
	if e.Reason() != "InvalidSpec" {
		t.Errorf("Reason() = %q, want InvalidSpec", e.Reason())
	}
	if e.Retryable() {
		t.Error("InvalidSpecError must not be retryable")
	}
	var pe PackageError
	if !errors.As(error(e), &pe) {
		t.Error("InvalidSpecError must implement PackageError")
	}
}

func TestRepositoryError(t *testing.T) {
	e := RepositoryError{RepoURL: "https://github.com/x/y", Msg: "clone failed"}
	if e.Error() != "repository error [https://github.com/x/y]: clone failed" {
		t.Errorf("Error() = %q", e.Error())
	}
	if e.Reason() != "RepositoryError" {
		t.Errorf("Reason() = %q, want RepositoryError", e.Reason())
	}
	if !e.Retryable() {
		t.Error("RepositoryError must be retryable")
	}
}

func TestKappExecutionError(t *testing.T) {
	e := KappExecutionError{Action: "deploy", Msg: "timeout"}
	if e.Error() != "kapp deploy failed: timeout" {
		t.Errorf("Error() = %q", e.Error())
	}
	if e.Reason() != "KappExecutionFailed" {
		t.Errorf("Reason() = %q, want KappExecutionFailed", e.Reason())
	}
	if !e.Retryable() {
		t.Error("KappExecutionError must be retryable")
	}
}

func TestDiffRequiredError(t *testing.T) {
	e := DiffRequiredError{Msg: "dry-run failed"}
	if e.Error() != "diff required: dry-run failed" {
		t.Errorf("Error() = %q", e.Error())
	}
	if e.Reason() != "DiffRequired" {
		t.Errorf("Reason() = %q, want DiffRequired", e.Reason())
	}
	if e.Retryable() {
		t.Error("DiffRequiredError must not be retryable")
	}
}

func TestDriftDetectedError(t *testing.T) {
	e := DriftDetectedError{Msg: "configmap changed"}
	if e.Error() != "state drift detected: configmap changed" {
		t.Errorf("Error() = %q", e.Error())
	}
	if e.Reason() != "DriftDetected" {
		t.Errorf("Reason() = %q, want DriftDetected", e.Reason())
	}
	if !e.Retryable() {
		t.Error("DriftDetectedError must be retryable")
	}
}

func TestErrTeardownInProgress_IsNonNil(t *testing.T) {
	if ErrTeardownInProgress == nil {
		t.Fatal("ErrTeardownInProgress must not be nil")
	}
}

// --- PackageID ---

func TestPackageID_ServiceAccountName(t *testing.T) {
	id := PackageID{Namespace: "default", Name: "my-pkg"}
	if got := id.ServiceAccountName(); got != "my-pkg-package" {
		t.Errorf("ServiceAccountName() = %q, want my-pkg-package", got)
	}
}

func TestPackageID_DeployerBindingName(t *testing.T) {
	id := PackageID{Namespace: "staging", Name: "my-pkg"}
	if got := id.DeployerBindingName(); got != "blanketops-package-staging-my-pkg" {
		t.Errorf("DeployerBindingName() = %q, want blanketops-package-staging-my-pkg", got)
	}
}

// --- ParseApplyStrategy ---

func TestParseApplyStrategy(t *testing.T) {
	tests := []struct {
		input string
		want  ApplyStrategy
		isErr bool
	}{
		{"kustomization", StrategyKustomize, false},
		{"kustomize", StrategyKustomize, false},
		{"", StrategyPlainYAML, false},
		{"plain", StrategyPlainYAML, false},
		{"helm", "", true},
		{"unknown", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseApplyStrategy(tt.input)
			if tt.isErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				var e PackageError
				if !errors.As(err, &e) {
					t.Errorf("error must implement PackageError, got %T", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("ParseApplyStrategy(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
