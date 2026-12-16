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

func TestGitRepoSentinels_AreNonNil(t *testing.T) {
	for name, err := range map[string]error{
		"ErrMissingProvider":   ErrMissingProvider,
		"ErrInvalidRepository": ErrInvalidRepository,
		"ErrInvalidWebhook":    ErrInvalidWebhook,
	} {
		if err == nil {
			t.Errorf("%s must not be nil", name)
		}
	}
}

func TestGitRepoSentinels_AreDistinct(t *testing.T) {
	if errors.Is(ErrMissingProvider, ErrInvalidRepository) {
		t.Fatal("sentinels must be distinct")
	}
	if errors.Is(ErrInvalidRepository, ErrInvalidWebhook) {
		t.Fatal("sentinels must be distinct")
	}
}

func TestGitRepoSentinels_WrappingPreservesIdentity(t *testing.T) {
	for _, tt := range []struct {
		name   string
		err    error
		target error
	}{
		{"ErrMissingProvider", fmt.Errorf("ctx: %w", ErrMissingProvider), ErrMissingProvider},
		{"ErrInvalidRepository", fmt.Errorf("ctx: %w", ErrInvalidRepository), ErrInvalidRepository},
		{"ErrInvalidWebhook", fmt.Errorf("ctx: %w", ErrInvalidWebhook), ErrInvalidWebhook},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.err, tt.target) {
				t.Errorf("errors.Is = false for %s", tt.name)
			}
		})
	}
}

// --- RepositoryID.String ---

func TestRepositoryID_String(t *testing.T) {
	tests := []struct {
		name string
		id   RepositoryID
		want string
	}{
		{"both set", RepositoryID{Owner: "blanketops", Name: "environments"}, "blanketops/environments"},
		{"empty owner", RepositoryID{Name: "environments"}, ""},
		{"empty name", RepositoryID{Owner: "blanketops"}, ""},
		{"both empty", RepositoryID{}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.id.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- Webhook.String ---

func TestWebhook_String(t *testing.T) {
	tests := []struct {
		name string
		w    Webhook
		want string
	}{
		{"empty events", Webhook{}, ""},
		{"single event", Webhook{Events: []EventType{EventPush}}, "push"},
		{"multiple events", Webhook{Events: []EventType{EventPush, EventPullRequest}}, "push,pull_request"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.w.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

// --- ExternalRepositoryURLFromID ---

func TestExternalRepositoryURLFromID(t *testing.T) {
	tests := []struct {
		name     string
		provider Provider
		repoID   string
		want     string
	}{
		{"github", ProviderGitHub, "blanketops/environments", "https://github.com/blanketops/environments"},
		{"unknown provider returns empty", Provider("gitlab"), "foo/bar", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExternalRepositoryURLFromID(tt.provider, tt.repoID); got != tt.want {
				t.Errorf("ExternalRepositoryURLFromID(%q, %q) = %q, want %q", tt.provider, tt.repoID, got, tt.want)
			}
		})
	}
}

// --- State.IsTerminal ---

func TestGitRepoState_IsTerminal(t *testing.T) {
	tests := []struct {
		state State
		want  bool
	}{
		{StateReady, true},
		{StateError, true},
		{StatePending, false},
		{State("unknown"), false},
	}
	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			if got := tt.state.IsTerminal(); got != tt.want {
				t.Errorf("IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}
