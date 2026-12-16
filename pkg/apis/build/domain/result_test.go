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

import "testing"

// TestBuildResult_ZeroValue documents the zero-value contract for BuildResult.
// A zero BuildResult must represent "nothing has happened" — no execution has
// been triggered and no outcome has been recorded. Callers that receive a zero
// BuildResult from a provider that chose not to act must be able to rely on
// these defaults without nil-checking.
func TestBuildResult_ZeroValue(t *testing.T) {
	var r BuildResult
	if r.Triggered {
		t.Error("zero BuildResult must have Triggered=false: a build that was not dispatched must not appear triggered")
	}
	if r.Success {
		t.Error("zero BuildResult must have Success=false: an undispatched build has no successful outcome")
	}
	if r.Message != "" {
		t.Errorf("zero BuildResult must have empty Message, got %q", r.Message)
	}
	if r.ExecutionRef != "" {
		t.Errorf("zero BuildResult must have empty ExecutionRef, got %q", r.ExecutionRef)
	}
	if r.BuildHash != "" {
		t.Errorf("zero BuildResult must have empty BuildHash, got %q", r.BuildHash)
	}
	if r.ArtifactRef != "" {
		t.Errorf("zero BuildResult must have empty ArtifactRef, got %q", r.ArtifactRef)
	}
	if r.OnFailure {
		t.Error("zero BuildResult must have OnFailure=false")
	}
	if r.LastFailureAt != nil {
		t.Error("zero BuildResult must have nil LastFailureAt")
	}
}
