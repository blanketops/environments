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

func TestRouteSentinels_AreNonNil(t *testing.T) {
	for name, err := range map[string]error{
		"ErrRouteNil":        ErrRouteNil,
		"ErrHostEmpty":       ErrHostEmpty,
		"ErrRuntimeEmpty":    ErrRuntimeEmpty,
		"ErrRuntimeUnknown":  ErrRuntimeUnknown,
		"ErrServiceRefEmpty": ErrServiceRefEmpty,
	} {
		if err == nil {
			t.Errorf("%s must not be nil", name)
		}
	}
}

func TestRouteSentinels_AreDistinct(t *testing.T) {
	sentinels := []error{ErrRouteNil, ErrHostEmpty, ErrRuntimeEmpty, ErrRuntimeUnknown, ErrServiceRefEmpty}
	for i, a := range sentinels {
		for j, b := range sentinels {
			if i != j && errors.Is(a, b) {
				t.Errorf("route sentinels %d and %d must be distinct", i, j)
			}
		}
	}
}

func TestRouteSentinels_WrappingPreservesIdentity(t *testing.T) {
	for _, tt := range []struct {
		name   string
		err    error
		target error
	}{
		{"ErrRouteNil", fmt.Errorf("ctx: %w", ErrRouteNil), ErrRouteNil},
		{"ErrRuntimeUnknown", fmt.Errorf("ctx: %w", ErrRuntimeUnknown), ErrRuntimeUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.target) {
				t.Errorf("errors.Is = false for %s", tt.name)
			}
		})
	}
}

// --- RouteResult.Materialized ---

func TestRouteResult_Materialized(t *testing.T) {
	tests := []struct {
		name  string
		phase Phase
		want  bool
	}{
		{"ready phase is materialized", PhaseReady, true},
		{"failed phase is not materialized", PhaseFailed, false},
		{"zero phase is not materialized", Phase(""), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := RouteResult{Phase: tt.phase}
			if got := r.Materialized(); got != tt.want {
				t.Errorf("Materialized() = %v, want %v", got, tt.want)
			}
		})
	}
}
