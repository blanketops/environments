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
This file owns BuildService — the application service that orchestrates the
build reconciliation pipeline.

BuildService is the single entry point called by the build domain after
resolution. It sequences four steps in order:

1. Map the resolved Build contract to a domain BuildSpec (Mapper).
2. Select the correct build provider for the strategy (BackendSelector).
3. Dispatch execution via the provider (Provider.Run).
4. Set conditions/Contract on the Build and persist via StatusWriter.

BuildService does not own retry logic, trigger evaluation, or condition
management — those belong to the domain and observer layers respectively.
*/
package application

import (
	"context"
	"encoding/json"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/blanketops/environments/pkg/apis/build/domain"
	bldResolution "github.com/blanketops/environments/resolution/build/resolve"
)

// BuildService orchestrates the build reconciliation pipeline.
// It is stateless beyond its collaborators and safe for concurrent use.
type BuildService struct {
	mapper  *Mapper
	status  *StatusWriter
	backend *BackendSelector
}

// NewBuildService constructs a BuildService with the required collaborators.
func NewBuildService(mapper *Mapper, status *StatusWriter, backend *BackendSelector) *BuildService {
	return &BuildService{
		mapper:  mapper,
		status:  status,
		backend: backend,
	}
}

// Reconcile executes the full build pipeline for a resolved Build CR.
func (s *BuildService) Reconcile(ctx context.Context, resolved *bldResolution.ResolvedBuild) error {
	spec, err := s.mapper.MapResolvedToDomain(resolved)
	if err != nil {
		return err
	}
	result, runErr := s.backend.ForSpec(spec).Run(ctx, resolved, spec)
	s.setContract(resolved, result, runErr)
	cond, superseded := s.buildCondition(result, runErr)
	return s.status.WriteReplacing(ctx, resolved.Build, superseded, cond)
}

// setContract marshals a BuildStatus derived from the provider result into
// resolved.Build.Status.Contract so the StatusWriter's re-fetch+merge path
// carries it through to the API server. The buildrun observer will later
// merge terminal outcome fields (Success, Image, Phase) on top.
func (s *BuildService) setContract(resolved *bldResolution.ResolvedBuild, result domain.BuildResult, runErr error) {
	now := metav1.NewTime(time.Now())

	// Preserve fields already on the contract (image, buildHash from a
	// previous run) by reading the existing value first.
	var current domain.BuildStatus
	if len(resolved.Build.Status.Contract.Raw) > 0 {
		_ = json.Unmarshal(resolved.Build.Status.Contract.Raw, &current)
	}

	phase := "BUILD_PHASE_PENDING"
	if runErr != nil {
		phase = "BUILD_PHASE_FAILED"
	} else if result.Triggered {
		phase = "BUILD_PHASE_RUNNING"
	}

	contract := domain.BuildStatus{
		Phase:        phase,
		Triggered:    result.Triggered,
		Success:      result.Success,
		Message:      result.Message,
		ExecutionRef: result.ExecutionRef,
		BuildHash:    result.BuildHash,
		OnFailure:    result.OnFailure,
		LastUpdated:  &now,
		Image:        current.Image, // preserve last successful image
	}
	if runErr != nil {
		contract.Message = runErr.Error()
		contract.LastFailureAt = &now
	}

	raw, err := json.Marshal(contract)
	if err == nil {
		resolved.Build.Status.Contract = runtime.RawExtension{Raw: raw}
	}
}

// Teardown reverses Reconcile — maps the resolved Build, selects the same
// backend provider strategy would have used, and dispatches Teardown to
// delete the owned BuildRun(s) and Build.
// A zero BuildSpec is valid for teardown — see mapper.MapResolvedToDomain contract.
func (s *BuildService) Teardown(ctx context.Context, resolved *bldResolution.ResolvedBuild) error {
	spec, _ := s.mapper.MapResolvedToDomain(resolved)
	provider := s.backend.ForSpec(spec)
	return provider.Teardown(ctx, resolved)
}

// buildCondition derives the single condition for this reconcile pass and the
// condition types it supersedes. The condition and what it displaces travel
// together — callers never compute superseded independently.
//
// Superseded semantics:
//   - failure clears all positive states (success, ready, pending)
//   - success/dispatched clear failure and pending; they coexist intentionally
//     (BuildReady marks dispatch, BuildSuccess marks completion)
func (s *BuildService) buildCondition(result domain.BuildResult, runErr error) (metav1.Condition, []string) {
	now := metav1.NewTime(time.Now())
	switch {
	case runErr != nil:
		return metav1.Condition{
			Type:               "BuildFailed",
			Status:             metav1.ConditionFalse,
			Reason:             "BuildFailed",
			Message:            runErr.Error(),
			LastTransitionTime: now,
		}, []string{"BuildSuccess", "BuildReady", "BuildPending"}
	case result.Success:
		return metav1.Condition{
			Type:               "BuildSuccess",
			Status:             metav1.ConditionTrue,
			Reason:             "BuildSucceeded",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"BuildFailed", "BuildPending"}
	case result.Triggered:
		return metav1.Condition{
			Type:               "BuildReady",
			Status:             metav1.ConditionTrue,
			Reason:             "BuildReady",
			Message:            "Build dispatched",
			LastTransitionTime: now,
		}, []string{"BuildFailed", "BuildPending"}
	default:
		return metav1.Condition{
			Type:               "BuildPending",
			Status:             metav1.ConditionFalse,
			Reason:             "BuildPending",
			Message:            result.Message,
			LastTransitionTime: now,
		}, []string{"BuildFailed"}
	}
}
