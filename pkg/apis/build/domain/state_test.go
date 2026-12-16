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

func TestBuildStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		name   string
		status BuildStatus
		want   bool
	}{
		{
			name:   "zero value: not triggered, not terminal",
			status: BuildStatus{},
			want:   false,
		},
		{
			name:   "triggered and succeeded: terminal",
			status: BuildStatus{Triggered: true, Success: true},
			want:   true,
		},
		{
			name:   "triggered and not yet succeeded: terminal — dispatched means in-pipeline",
			status: BuildStatus{Triggered: true, Success: false},
			want:   true,
		},
		{
			name:   "not triggered even if success somehow set: not terminal",
			status: BuildStatus{Triggered: false, Success: true},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsTerminal(); got != tt.want {
				t.Errorf("IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}
