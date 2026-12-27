// Copyright 2026 The khi_for_AKS Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package aksevent_impl

import (
	"context"
	"testing"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	"github.com/GoogleCloudPlatform/khi/pkg/common/patternfinder"
	"github.com/GoogleCloudPlatform/khi/pkg/model/id"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksevent"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testchangeset"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testlog"
)

var testPodIdentity = &k8saudit.ResourceIdentity{APIVersion: "core/v1", Kind: "pod", Namespace: "default", Name: "web-7d9f8b6c5d-abcde"}

func newTestFinder(identities map[string]*k8saudit.ResourceIdentity) patternfinder.PatternFinder[*k8saudit.ResourceIdentity] {
	finder := patternfinder.NewNaivePatternFinder[*k8saudit.ResourceIdentity]()
	for uid, identity := range identities {
		_ = finder.AddPattern(uid, identity)
	}
	return finder
}

func TestProcessKubeEventLog(t *testing.T) {
	timestamp := time.Date(2026, 1, 10, 3, 19, 58, 0, time.UTC)
	testCases := []struct {
		desc       string
		input      aksevent.KubeEventFieldSet
		identities map[string]*k8saudit.ResourceIdentity
		assert     func(t *testing.T, cs *khifilev6.LogChangeSet)
	}{
		{
			desc:  "warning event",
			input: aksevent.KubeEventFieldSet{Kind: "Pod", Reason: "BackOff", Message: "Back-off restarting failed container", Type: "Warning"},
			assert: func(t *testing.T, cs *khifilev6.LogChangeSet) {
				testchangeset.AssertLog(t, cs).
					HasTimestamp(timestamp).
					HasSeverity(inspectioncore.SeverityWarning).
					HasLogType(k8saudit.LogTypeEvent).
					HasSummary("【BackOff】Back-off restarting failed container")
			},
		},
		{
			desc:  "normal event",
			input: aksevent.KubeEventFieldSet{Kind: "Deployment", Reason: "ScalingReplicaSet", Message: "Scaled up", Type: "Normal"},
			assert: func(t *testing.T, cs *khifilev6.LogChangeSet) {
				testchangeset.AssertLog(t, cs).HasSeverity(inspectioncore.SeverityInfo)
			},
		},
		{
			desc:  "unknown event type",
			input: aksevent.KubeEventFieldSet{Kind: "Pod", Reason: "Custom", Message: "message"},
			assert: func(t *testing.T, cs *khifilev6.LogChangeSet) {
				testchangeset.AssertLog(t, cs).HasSeverity(inspectioncore.SeverityUnknown)
			},
		},
		{
			desc:       "replaces resource UID in message",
			input:      aksevent.KubeEventFieldSet{Kind: "ReplicaSet", Reason: "SuccessfulCreate", Message: "Created pod (UID: 3f2a1b4c-5d6e-4f70-8a9b-0c1d2e3f4a5b)", Type: "Normal"},
			identities: map[string]*k8saudit.ResourceIdentity{"3f2a1b4c-5d6e-4f70-8a9b-0c1d2e3f4a5b": testPodIdentity},
			assert: func(t *testing.T, cs *khifilev6.LogChangeSet) {
				testchangeset.AssertLog(t, cs).
					HasSummary("【SuccessfulCreate】Created pod (UID: 【web-7d9f8b6c5d-abcde (Namespace: default, APIVersion: core/v1, Kind: pod)】)")
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			cs, err := processKubeEventLog(testlog.NewMockLog(timestamp, tc.input), newTestFinder(tc.identities))
			if err != nil {
				t.Fatalf("processKubeEventLog() returned an unexpected error: %v", err)
			}
			tc.assert(t, cs)
		})
	}
}

func TestMapKubeEventLog(t *testing.T) {
	builder := khifilev6.NewTestBuilder(id.NewGenerator())
	testCases := []struct {
		desc       string
		input      aksevent.KubeEventFieldSet
		identities map[string]*k8saudit.ResourceIdentity
		assert     func(t *testing.T, ctx context.Context, cs *khifilev6.TimelineChangeSet)
	}{
		{
			desc:  "namespaced resource event",
			input: aksevent.KubeEventFieldSet{Kind: "Pod", Namespace: "default", Name: "web-7d9f8b6c5d-abcde", Reason: "BackOff"},
			assert: func(t *testing.T, ctx context.Context, cs *khifilev6.TimelineChangeSet) {
				testchangeset.AssertTimeline(t, cs).
					HasEvent(k8saudit.MustResourceTimeline(ctx, "my-aks", testPodIdentity)).
					HasEventCount(1)
			},
		},
		{
			desc:  "node event is placed on the cluster scoped node timeline",
			input: aksevent.KubeEventFieldSet{Kind: "Node", Namespace: "default", Name: "aks-nodepool1-12345678-vmss000001", Reason: "NodeNotReady"},
			assert: func(t *testing.T, ctx context.Context, cs *khifilev6.TimelineChangeSet) {
				clusterTimeline := k8saudit.MustK8sClusterTimeline(ctx, "my-aks")
				apiVersionTimeline := k8saudit.MustK8sAPIVersionTimeline(ctx, clusterTimeline, "core/v1")
				kindTimeline := k8saudit.MustK8sKindTimeline(ctx, apiVersionTimeline, "node")
				testchangeset.AssertTimeline(t, cs).
					HasEvent(k8saudit.MustK8sClusterScopeResourceTimeline(ctx, kindTimeline, "aks-nodepool1-12345678-vmss000001")).
					HasEventCount(1)
			},
		},
		{
			desc:       "resources referenced by UID in the message also get the event",
			input:      aksevent.KubeEventFieldSet{Kind: "ReplicaSet", Namespace: "default", Name: "web-7d9f8b6c5d", Reason: "SuccessfulCreate", Message: "Created pod (UID: 3f2a1b4c-5d6e-4f70-8a9b-0c1d2e3f4a5b)"},
			identities: map[string]*k8saudit.ResourceIdentity{"3f2a1b4c-5d6e-4f70-8a9b-0c1d2e3f4a5b": testPodIdentity},
			assert: func(t *testing.T, ctx context.Context, cs *khifilev6.TimelineChangeSet) {
				replicaSet := &k8saudit.ResourceIdentity{APIVersion: "apps/v1", Kind: "replicaset", Namespace: "default", Name: "web-7d9f8b6c5d"}
				testchangeset.AssertTimeline(t, cs).
					HasEvent(k8saudit.MustResourceTimeline(ctx, "my-aks", replicaSet)).
					HasEvent(k8saudit.MustResourceTimeline(ctx, "my-aks", testPodIdentity)).
					HasEventCount(2)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			ctx := khictx.WithValue(t.Context(), inspectioncore.Builder, builder)
			cs, err := mapKubeEventLog(ctx, testlog.NewMockLog(tc.input), "my-aks", newTestFinder(tc.identities))
			if err != nil {
				t.Fatalf("mapKubeEventLog() returned an unexpected error: %v", err)
			}
			tc.assert(t, ctx, cs)
		})
	}
}
