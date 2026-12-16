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

func TestDomainSentinels_AreNonNil(t *testing.T) {
	for name, err := range map[string]error{
		"ErrDomainNil":        ErrDomainNil,
		"ErrHostEmpty":        ErrHostEmpty,
		"ErrRouteRefEmpty":    ErrRouteRefEmpty,
		"ErrStrategyUnknown":  ErrStrategyUnknown,
		"ErrCertProvisioning": ErrCertProvisioning,
	} {
		if err == nil {
			t.Errorf("%s must not be nil", name)
		}
	}
}

func TestDomainSentinels_AreDistinct(t *testing.T) {
	sentinels := []error{ErrDomainNil, ErrHostEmpty, ErrRouteRefEmpty, ErrStrategyUnknown, ErrCertProvisioning}
	for i, a := range sentinels {
		for j, b := range sentinels {
			if i != j && errors.Is(a, b) {
				t.Errorf("domain sentinels %d and %d must be distinct", i, j)
			}
		}
	}
}

func TestDomainSentinels_WrappingPreservesIdentity(t *testing.T) {
	for _, tt := range []struct {
		name   string
		err    error
		target error
	}{
		{"ErrDomainNil", fmt.Errorf("ctx: %w", ErrDomainNil), ErrDomainNil},
		{"ErrStrategyUnknown", fmt.Errorf("ctx: %w", ErrStrategyUnknown), ErrStrategyUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.target) {
				t.Errorf("errors.Is = false for %s", tt.name)
			}
		})
	}
}

// --- DomainResult.Provisioned ---

func TestDomainResult_Provisioned(t *testing.T) {
	tests := []struct {
		name  string
		phase Phase
		want  bool
	}{
		{"ready is provisioned", PhaseReady, true},
		{"failed is not provisioned", PhaseFailed, false},
		{"zero phase is not provisioned", Phase(""), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := DomainResult{Phase: tt.phase}
			if got := r.Provisioned(); got != tt.want {
				t.Errorf("Provisioned() = %v, want %v", got, tt.want)
			}
		})
	}
}
