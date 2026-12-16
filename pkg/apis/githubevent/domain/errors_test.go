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

func TestGitHubEventSentinels_AreNonNil(t *testing.T) {
	for name, err := range map[string]error{
		"ErrMissingRepository": ErrMissingRepository,
		"ErrInvalidRepository": ErrInvalidRepository,
		"ErrMissingEventType":  ErrMissingEventType,
		"ErrUnsupportedEvent":  ErrUnsupportedEvent,
		"ErrMissingRef":        ErrMissingRef,
		"ErrMissingCommit":     ErrMissingCommit,
		"ErrMissingActor":      ErrMissingActor,
		"ErrAlreadyHandled":    ErrAlreadyHandled,
		"ErrInvalidState":      ErrInvalidState,
	} {
		if err == nil {
			t.Errorf("%s must not be nil", name)
		}
	}
}

func TestGitHubEventSentinels_AreDistinct(t *testing.T) {
	sentinels := []error{
		ErrMissingRepository,
		ErrInvalidRepository,
		ErrMissingEventType,
		ErrUnsupportedEvent,
		ErrAlreadyHandled,
		ErrInvalidState,
	}
	for i, a := range sentinels {
		for j, b := range sentinels {
			if i != j && errors.Is(a, b) {
				t.Errorf("sentinel %d and %d must be distinct", i, j)
			}
		}
	}
}

func TestGitHubEventSentinels_WrappingPreservesIdentity(t *testing.T) {
	for _, tt := range []struct {
		name   string
		err    error
		target error
	}{
		{"ErrMissingRepository", fmt.Errorf("ctx: %w", ErrMissingRepository), ErrMissingRepository},
		{"ErrAlreadyHandled", fmt.Errorf("ctx: %w", ErrAlreadyHandled), ErrAlreadyHandled},
		{"ErrInvalidState", fmt.Errorf("ctx: %w", ErrInvalidState), ErrInvalidState},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.target) {
				t.Errorf("errors.Is = false for %s", tt.name)
			}
		})
	}
}
