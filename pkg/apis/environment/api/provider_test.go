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

package api

import "testing"

func TestResolveStoreName(t *testing.T) {
	tests := []struct {
		provider string
		want     string
	}{
		{"aws", StoreAWS},
		{"SECRET_STORE_PROVIDER_AWS", StoreAWS},
		{"vault", StoreVault},
		{"SECRET_STORE_PROVIDER_VAULT", StoreVault},
		{"gcp", StoreGCP},
		{"SECRET_STORE_PROVIDER_GCP", StoreGCP},
		{"azure", StoreAzure},
		{"SECRET_STORE_PROVIDER_AZURE", StoreAzure},
		{"", StoreFake},
		{"unknown", StoreFake},
		{"fake", StoreFake},
	}
	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			if got := ResolveStoreName(tt.provider); got != tt.want {
				t.Errorf("ResolveStoreName(%q) = %q, want %q", tt.provider, got, tt.want)
			}
		})
	}
}
