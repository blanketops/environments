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
This file owns StatusWriter for the GitHubEvent domain — the component
responsible for persisting provider results back to the GitHubEvent CR.

Two writes happen in a single Status().Update call:

 1. Contract status — JSON-marshalled domain status written to Status.Contract.
    Authoritative and machine-readable.

 2. Conditions — metav1.Condition entries upserted for kubectl describe
    alignment and human observability.

StatusWriter is always called regardless of provider error so the CR always
reflects the latest outcome.
*/
package application

import (
	"context"
	"encoding/json"

	"github.com/go-logr/logr"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	eventsv1alpha1 "github.com/blanketops/environments-api/api/events/v1alpha1"
	"github.com/blanketops/environments/core/conditions"
)

const (
	ConditionGitHubEventReady              = "GitHubEventReady"
	ConditionReady                         = "Ready"
	ConditionGitHubEventResolved           = "GitHubEventResolved"
	ConditionGitHubEventCached             = "GitHubEventCached"
	ConditionGitHubEventPrerequisitesReady = "GitHubEventPrerequisitesReady"
	ConditionGitHubEventDeleted            = "GitHubEventDeleted"
)

// ContractStatusTarget writes core status summary fields into gh.Status.Contract
// in memory while preserving any existing contract status fields.
type ContractStatusTarget struct {
	gh *eventsv1alpha1.GitHubEvent
}

// NewContractStatusTarget wraps a GitHubEvent CR so SetCoreStatus can
// update gh.Status.Contract in memory.
func NewContractStatusTarget(gh *eventsv1alpha1.GitHubEvent) *ContractStatusTarget {
	return &ContractStatusTarget{gh: gh}
}

// SetCoreStatus updates ready, reason, and lastUpdated inside gh.Status.Contract.
func (t *ContractStatusTarget) SetCoreStatus(ready bool, reason string, lastUpdated metav1.Time) {
	if t == nil || t.gh == nil {
		return
	}

	payload := map[string]any{}
	if len(t.gh.Status.Contract.Raw) > 0 {
		if err := json.Unmarshal(t.gh.Status.Contract.Raw, &payload); err != nil {
			return
		}
	}

	payload["ready"] = ready
	payload["reason"] = reason
	payload["lastUpdated"] = lastUpdated.UTC()

	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}

	t.gh.Status.Contract = runtime.RawExtension{Raw: raw}
}

// StatusWriter persists a provider's result onto a GitHubEvent CR's status
// as contract status and conditions, regardless of provider error.
type StatusWriter struct {
	Client client.Client
	Log    logr.Logger
}

// NewStatusWriter constructs a StatusWriter.
func NewStatusWriter(c client.Client, log logr.Logger) *StatusWriter {
	return &StatusWriter{Client: c, Log: log.WithName("githubevent-status-writer")}
}

// Write merges the provided conditions, syncs contract status summary fields
// for the readiness condition, and persists via Status().Update.
func (w *StatusWriter) Write(
	ctx context.Context,
	gh *eventsv1alpha1.GitHubEvent,
	conds ...metav1.Condition,
) error {
	if gh == nil {
		return nil
	}

	log := w.Log.WithValues("githubevent", gh.Name, "namespace", gh.Namespace)
	target := NewContractStatusTarget(gh)

	for _, cond := range conds {
		readyType := ""
		if cond.Type == ConditionGitHubEventReady || cond.Type == ConditionReady {
			readyType = cond.Type
		}

		conditions.SetConditionWithTargetAt(
			&gh.Status.Conditions,
			cond.Type,
			cond.Status,
			cond.Reason,
			cond.Message,
			cond.LastTransitionTime.Time,
			readyType,
			target,
		)

		log.Info(
			"condition merged",
			"type",
			cond.Type,
			"status",
			cond.Status,
			"reason",
			cond.Reason,
		)
	}

	if err := w.Client.Status().Update(ctx, gh); err != nil {
		log.Error(err, "failed to persist githubevent status")
		return err
	}
	log.Info("githubevent status persisted")
	return nil
}
