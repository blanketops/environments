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

func TestSentinelErrors_AreNonNil(t *testing.T) {
	if ErrServiceUnitNil == nil {
		t.Fatal("ErrServiceUnitNil must not be nil")
	}
	if ErrTypeUnknown == nil {
		t.Fatal("ErrTypeUnknown must not be nil")
	}
}

func TestSentinelErrors_AreDistinct(t *testing.T) {
	if errors.Is(ErrServiceUnitNil, ErrTypeUnknown) {
		t.Fatal("ErrServiceUnitNil and ErrTypeUnknown must be distinct sentinels")
	}
}

func TestSentinelErrors_WrappingPreservesIdentity(t *testing.T) {
	for _, tt := range []struct {
		name    string
		wrapped error
		target  error
	}{
		{"ErrServiceUnitNil wraps", fmt.Errorf("ctx: %w", ErrServiceUnitNil), ErrServiceUnitNil},
		{"ErrTypeUnknown wraps", fmt.Errorf("ctx: %w", ErrTypeUnknown), ErrTypeUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.wrapped, tt.target) {
				t.Errorf("errors.Is = false; wrapping must preserve identity")
			}
		})
	}
}
