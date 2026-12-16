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

func TestImageWithDigest(t *testing.T) {
	tests := []struct {
		name   string
		image  string
		digest string
		want   string
	}{
		{
			name:   "empty image always returns empty",
			image:  "",
			digest: "sha256:abc",
			want:   "",
		},
		{
			name:   "empty digest returns image unchanged",
			image:  "registry/repo:tag",
			digest: "",
			want:   "registry/repo:tag",
		},
		{
			name:   "both empty returns empty",
			image:  "",
			digest: "",
			want:   "",
		},
		{
			name:   "appends digest to plain image",
			image:  "registry/repo:v1.2.3",
			digest: "sha256:deadbeef",
			want:   "registry/repo:v1.2.3@sha256:deadbeef",
		},
		{
			name:   "replaces existing digest in-place",
			image:  "registry/repo:v1.2.3@sha256:old",
			digest: "sha256:new",
			want:   "registry/repo:v1.2.3@sha256:new",
		},
		{
			name:   "image without tag gets digest appended",
			image:  "registry/repo",
			digest: "sha256:abc123",
			want:   "registry/repo@sha256:abc123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ImageWithDigest(tt.image, tt.digest)
			if got != tt.want {
				t.Errorf("ImageWithDigest(%q, %q) = %q, want %q", tt.image, tt.digest, got, tt.want)
			}
		})
	}
}
