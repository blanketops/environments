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

func TestSentinelErrors_AreDistinct(t *testing.T) {
	// errors.Is on two plain sentinels is equivalent to == but satisfies errorlint.
	if errors.Is(ErrBuildFailed, ErrInvalidBuild) {
		t.Fatal("ErrBuildFailed and ErrInvalidBuild must be distinct sentinels")
	}
}

func TestSentinelErrors_AreNonNil(t *testing.T) {
	if ErrBuildFailed == nil {
		t.Fatal("ErrBuildFailed must not be nil")
	}
	if ErrInvalidBuild == nil {
		t.Fatal("ErrInvalidBuild must not be nil")
	}
}

func TestSentinelErrors_WrappingPreservesIdentity(t *testing.T) {
	wrapped := fmt.Errorf("context: %w", ErrBuildFailed)
	if !errors.Is(wrapped, ErrBuildFailed) {
		t.Error("errors.Is(wrapped, ErrBuildFailed) = false; wrapping must preserve identity")
	}
	if errors.Is(wrapped, ErrInvalidBuild) {
		t.Error("errors.Is(wrapped, ErrInvalidBuild) = true; different sentinel must not match through wrap")
	}
}

func TestSentinelErrors_ErrInvalidBuild_WrappingPreservesIdentity(t *testing.T) {
	wrapped := fmt.Errorf("build %q: %w: missing strategy", "my-build", ErrInvalidBuild)
	if !errors.Is(wrapped, ErrInvalidBuild) {
		t.Error("errors.Is(wrapped, ErrInvalidBuild) = false")
	}
	if errors.Is(wrapped, ErrBuildFailed) {
		t.Error("errors.Is(wrapped, ErrBuildFailed) = true; different sentinel must not match")
	}
}
