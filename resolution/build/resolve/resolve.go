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

/*
Package resolve implements resolution for the Build CR.

The Build CR stores its spec as a raw JSON contract (spec.contract) rather
than typed Kubernetes fields. ResolveBuild decodes this raw contract into a
fully typed ResolvedBuild — the authoritative runtime representation consumed
by all downstream domain and application logic.

Resolution validates required fields, including the strategy, and enforces
policy invariants (e.g. maxAttempts must be > 0 when retry is enabled).
All failures surface as errors — resolution never panics. A panic in the
resolution layer would crash the controller process.
*/
package resolve

import (
	"encoding/json"
	"fmt"

	environmentv1alpha1 "github.com/blanketops/environments-api/api/environments/v1alpha1"
)

// -----------------------------------------------------------------------------
// Runtime types (AUTHORITATIVE)
//
// ResolvedBuild is the single runtime representation of a Build CR.
// All downstream domain and application logic MUST use this type.
// Never re-read from the raw CR spec after resolution.
// -----------------------------------------------------------------------------

// ResolvedBuild pairs the original Kubernetes Build object with its fully
// decoded and validated spec.
type ResolvedBuild struct {
	Build *environmentv1alpha1.Build
	Spec  *ResolvedBuildSpec
}

// ResolvedBuildSpec is the decoded and validated Build spec.
type ResolvedBuildSpec struct {
	Image          string
	Source         ResolvedSource
	Githubevent    string
	Strategy       ResolvedStrategy
	ServiceAccount *ResolvedServiceAccount
	// Policy is never nil after ResolveBuild. It is empty when the contract
	// declares no policy.
	Policy *ResolvedBuildPolicy
}

// ResolvedSource is the decoded source-repository configuration for a Build.
type ResolvedSource struct {
	URL         string
	Revision    string
	ContextDir  string
	CloneSecret string
}

// Strategy kinds a Build contract may declare.
const (
	// StrategyKindCluster is a cluster-scoped build strategy.
	StrategyKindCluster = "ClusterBuildStrategy"
	// StrategyKindNamespaced is a build strategy in the Build's namespace.
	StrategyKindNamespaced = "NamespacedBuildStrategy"
)

// ResolvedStrategy is the decoded build strategy (e.g. Buildah, Kaniko,
// Buildpacks) selected for a Build. Both fields are required by resolution:
// Name is never empty and StrategyKind is one of the StrategyKind constants.
type ResolvedStrategy struct {
	Name         string
	StrategyKind string
}

// ResolvedServiceAccount is the decoded service account a Build's execution
// runs as.
type ResolvedServiceAccount struct {
	Name   string
	Secret string
}

// ResolvedBuildPolicy is the decoded trigger and retry policy for a Build.
// Both parts are optional: no Triggers means no event starts a build, and a
// nil Retry means a failed build is not retried.
type ResolvedBuildPolicy struct {
	Triggers []ResolvedTrigger
	Retry    *ResolvedRetryPolicy
}

// ResolvedTrigger is a single decoded trigger condition that can initiate a
// Build run.
type ResolvedTrigger struct {
	Type string
}

// ResolvedRetryPolicy is the decoded retry behavior for a failed Build run.
type ResolvedRetryPolicy struct {
	OnFailure   bool
	MaxAttempts uint32
}

// -----------------------------------------------------------------------------
// Resolution entry point
// -----------------------------------------------------------------------------

// ResolveBuild decodes and validates the raw JSON contract from the Build CR
// spec into a ResolvedBuild. Returns an error if the CR is nil, the contract
// is absent, or any required field is missing or malformed.
func ResolveBuild(build *environmentv1alpha1.Build) (*ResolvedBuild, error) {
	if build == nil {
		return nil, fmt.Errorf("build is nil")
	}
	if len(build.Spec.Contract.Raw) == 0 {
		return nil, fmt.Errorf("spec.contract is required")
	}

	var raw map[string]any
	if err := json.Unmarshal(build.Spec.Contract.Raw, &raw); err != nil {
		return nil, fmt.Errorf("failed to decode raw contract: %w", err)
	}

	// ------------------------------------------------
	// Source (REQUIRED).
	//
	// cloneSecret is validated when declared — an empty secret name after
	// declaration indicates a misconfigured CR, not an optional field.
	// ------------------------------------------------
	srcRaw, ok := raw["source"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("source is required")
	}

	sourceURL, err := mustString(srcRaw, "url")
	if err != nil {
		return nil, fmt.Errorf("source.url: %w", err)
	}

	source := ResolvedSource{
		URL:         sourceURL,
		Revision:    optionalString(srcRaw, "revision"),
		ContextDir:  optionalString(srcRaw, "contextDir"),
		CloneSecret: optionalString(srcRaw, "cloneSecret"),
	}

	if _, declared := srcRaw["cloneSecret"]; declared && source.CloneSecret == "" {
		return nil, fmt.Errorf("source.cloneSecret declared but resolved empty")
	}

	image, err := mustString(raw, "image")
	if err != nil {
		return nil, fmt.Errorf("image: %w", err)
	}

	// ------------------------------------------------
	// Strategy (REQUIRED).
	//
	// A Build always names the strategy that builds it, and its scope.
	// Nothing downstream picks one on the Build's behalf. The kind is kept
	// as the contract spells it; the mapper translates it to the Shipwright
	// kind.
	// ------------------------------------------------
	stratRaw, ok := raw["strategy"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("strategy is required")
	}

	strategyName, err := mustString(stratRaw, "name")
	if err != nil {
		return nil, fmt.Errorf("strategy.name: %w", err)
	}

	strategyKind, err := mustString(stratRaw, "kind")
	if err != nil {
		return nil, fmt.Errorf("strategy.kind: %w", err)
	}
	switch strategyKind {
	case StrategyKindCluster, StrategyKindNamespaced:
	default:
		return nil, fmt.Errorf("unsupported strategy.kind %q", strategyKind)
	}

	githubevent := optionalString(raw, "githubevent")

	var sa *ResolvedServiceAccount
	if saRaw, ok := raw["serviceAccount"].(map[string]any); ok {
		sa = &ResolvedServiceAccount{
			Name:   optionalString(saRaw, "name"),
			Secret: optionalString(saRaw, "secret"),
		}
	}

	// ------------------------------------------------
	// Policy (OPTIONAL).
	//
	// Neither the policy block nor allowedTriggers is required. The
	// resolved policy is never nil: a Build that declares none resolves to
	// an empty one — no triggers, no retry — so consumers can read it
	// without a nil check.
	// ------------------------------------------------
	policy := &ResolvedBuildPolicy{}
	if polRaw, ok := raw["policy"].(map[string]any); ok {
		// Extract triggers. Contract key is "allowedTriggers"
		// (build.proto's BuildPolicy.allowed_triggers) — not "triggers".
		if triggersRaw, ok := polRaw["allowedTriggers"].([]any); ok {
			for _, t := range triggersRaw {
				if tMap, ok := t.(map[string]any); ok {
					if typeStr, ok := tMap["type"].(string); ok {
						policy.Triggers = append(policy.Triggers, ResolvedTrigger{Type: typeStr})
					}
				}
			}
		}

		// Extract retry
		if retryRaw, ok := polRaw["retry"].(map[string]any); ok {
			retry := &ResolvedRetryPolicy{
				OnFailure:   optionalBool(retryRaw, "onFailure"),
				MaxAttempts: optionalUint32(retryRaw, "maxAttempts"),
			}
			if retry.OnFailure && retry.MaxAttempts == 0 {
				return nil, fmt.Errorf("policy.retry.maxAttempts must be > 0 when onFailure=true")
			}
			policy.Retry = retry
		}
	}

	return &ResolvedBuild{
		Build: build,
		Spec: &ResolvedBuildSpec{
			Image:       image,
			Githubevent: githubevent,
			Source:      source,
			Strategy: ResolvedStrategy{
				Name:         strategyName,
				StrategyKind: strategyKind,
			},
			ServiceAccount: sa,
			Policy:         policy,
		},
	}, nil
}

// -----------------------------------------------------------------------------
// Extraction helpers
//
// mustString returns an error rather than panicking — resolution must never
// crash the controller process. All required field failures are surfaced as
// errors that the domain layer records as conditions on the CR.
// -----------------------------------------------------------------------------

func mustString(m map[string]any, key string) (string, error) {
	v, ok := m[key]
	if !ok {
		return "", fmt.Errorf("missing required field %q", key)
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", fmt.Errorf("field %q must be a non-empty string", key)
	}
	return s, nil
}

func optionalString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func optionalBool(m map[string]any, key string) bool {
	if v, ok := m[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return false
}

func optionalUint32(m map[string]any, key string) uint32 {
	if v, ok := m[key]; ok {
		switch n := v.(type) {
		case float64:
			return uint32(n) //nolint:gosec // TODO(post-1.0): explicit bounds check
		case int:
			return uint32(n) //nolint:gosec // TODO(post-1.0): explicit bounds check
		}
	}
	return 0
}
