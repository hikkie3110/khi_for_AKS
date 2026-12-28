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

package aksactivity_impl

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/GoogleCloudPlatform/khi/pkg/common/khictx"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/id"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksactivity"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testchangeset"
	"github.com/GoogleCloudPlatform/khi/pkg/testutil/testlog"
)

func TestProcessActivityLog(t *testing.T) {
	timestamp := time.Date(2026, 1, 10, 3, 20, 0, 0, time.UTC)
	testCases := []struct {
		desc         string
		input        aksactivity.ActivityLogFieldSet
		wantSeverity *pb.Severity
		wantSummary  string
	}{
		{
			desc: "severity from Level",
			input: aksactivity.ActivityLogFieldSet{
				OperationName: "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE", StatusText: "Start", Status: aksactivity.ActivityStatusStarted,
				Severity: inspectioncore.SeverityInfo,
			},
			wantSeverity: inspectioncore.SeverityInfo,
			wantSummary:  "Start: MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE",
		},
		{
			desc: "failure without Level with substatus",
			input: aksactivity.ActivityLogFieldSet{
				OperationName: "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE", StatusText: "Failure", Status: aksactivity.ActivityStatusFailed, Substatus: "Conflict",
			},
			wantSeverity: inspectioncore.SeverityError,
			wantSummary:  "Failure: MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE (Conflict)",
		},
		{
			desc: "unknown severity",
			input: aksactivity.ActivityLogFieldSet{
				OperationName: "MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE", StatusText: "Accept", Status: aksactivity.ActivityStatusAccepted,
			},
			wantSeverity: inspectioncore.SeverityUnknown,
			wantSummary:  "Accept: MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			cs, err := processActivityLog(testlog.NewMockLog(timestamp, tc.input))
			if err != nil {
				t.Fatalf("processActivityLog() returned an unexpected error: %v", err)
			}
			testchangeset.AssertLog(t, cs).
				HasTimestamp(timestamp).
				HasLogType(aksactivity.LogTypeAzureActivity).
				HasSeverity(tc.wantSeverity).
				HasSummary(tc.wantSummary)
		})
	}
}

func TestMapActivityLog(t *testing.T) {
	builder := khifilev6.NewTestBuilder(id.NewGenerator())
	ctx := khictx.WithValue(t.Context(), inspectioncore.Builder, builder)
	clusterPath := aksactivity.MustAKSClusterTimeline(ctx, aksactivity.MustResourceGroupTimeline(ctx, "my-rg"), "my-aks")
	poolPath := aksactivity.MustAKSAgentPoolTimeline(ctx, clusterPath, "nodepool1")
	start := time.Date(2026, 1, 10, 3, 0, 0, 0, time.UTC)
	end := start.Add(10 * time.Minute)
	sameNode := cmp.Comparer(func(a, b *structured.MockNode) bool { return a == b })
	body := structured.NewMockNode(map[string]any{"statusCode": "OK"})
	cluster := func(operation string, status aksactivity.ActivityStatus, correlationID string) aksactivity.ActivityLogFieldSet {
		return aksactivity.ActivityLogFieldSet{ResourceGroup: "my-rg", ClusterName: "my-aks", Operation: operation, Status: status, Caller: "admin@example.com", CorrelationID: correlationID}
	}
	pool := func(operation string, status aksactivity.ActivityStatus, correlationID string) aksactivity.ActivityLogFieldSet {
		f := cluster(operation, status, correlationID)
		f.AgentPoolName = "nodepool1"
		f.Properties = body
		return f
	}
	type input struct {
		time   time.Time
		fields aksactivity.ActivityLogFieldSet
	}
	testCases := []struct {
		desc   string
		inputs []input
		assert func(t *testing.T, cs *khifilev6.TimelineChangeSet)
	}{
		{
			desc:   "cluster write started",
			inputs: []input{{start, cluster("write", aksactivity.ActivityStatusStarted, "c1")}},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				operationPath := aksactivity.MustAzureOperationTimeline(ctx, clusterPath, "write", "c1")
				testchangeset.AssertTimeline(t, cs).
					HasEvent(clusterPath).
					HasRevision(operationPath, &khifilev6.StagingRevision{VerbType: aksactivity.VerbAzureOperationStart, StateType: aksactivity.RevisionStateAzureOperationStarted, Principal: "admin@example.com", ChangedTime: start}).
					HasNoRevision(clusterPath)
			},
		},
		{
			desc: "agent pool write succeeded after the start",
			inputs: []input{
				{start, pool("write", aksactivity.ActivityStatusStarted, "p1")},
				{end, pool("write", aksactivity.ActivityStatusSucceeded, "p1")},
			},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				operationPath := aksactivity.MustAzureOperationTimeline(ctx, poolPath, "write", "p1")
				testchangeset.AssertTimeline(t, cs).
					HasEvent(poolPath).
					HasEventCount(1).
					HasRevision(operationPath, &khifilev6.StagingRevision{VerbType: aksactivity.VerbAzureOperationFinish, StateType: aksactivity.RevisionStateAzureOperationSucceeded, Principal: "admin@example.com", ChangedTime: end, ResourceBody: body}, sameNode).
					HasRevision(poolPath, &khifilev6.StagingRevision{VerbType: k8saudit.VerbUpdate, StateType: k8saudit.RevisionStateK8sNodepoolExisting, Principal: "admin@example.com", ChangedTime: end, ResourceBody: body}, sameNode)
			},
		},
		{
			desc:   "cluster write failed without the start log",
			inputs: []input{{end, cluster("write", aksactivity.ActivityStatusFailed, "c2")}},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				operationPath := aksactivity.MustAzureOperationTimeline(ctx, clusterPath, "write", "c2")
				testchangeset.AssertTimeline(t, cs).
					HasRevision(operationPath, &khifilev6.StagingRevision{VerbType: aksactivity.VerbAzureOperationStart, StateType: aksactivity.RevisionStateAzureOperationStartedLogNotFound, Principal: "admin@example.com", ChangedTime: time.Unix(0, 0)}).
					HasRevision(operationPath, &khifilev6.StagingRevision{VerbType: aksactivity.VerbAzureOperationFinish, StateType: aksactivity.RevisionStateAzureOperationFailed, Principal: "admin@example.com", ChangedTime: end}).
					HasNoRevision(clusterPath)
			},
		},
		{
			desc:   "accepted operation is an event",
			inputs: []input{{start, cluster("write", aksactivity.ActivityStatusAccepted, "c3")}},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				operationPath := aksactivity.MustAzureOperationTimeline(ctx, clusterPath, "write", "c3")
				testchangeset.AssertTimeline(t, cs).HasEvent(clusterPath).HasEvent(operationPath).HasEventCount(2).HasNoRevision(operationPath)
			},
		},
		{
			desc:   "cluster delete started without previous revisions",
			inputs: []input{{start, cluster("delete", aksactivity.ActivityStatusStarted, "c4")}},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				testchangeset.AssertTimeline(t, cs).
					HasRevision(clusterPath, &khifilev6.StagingRevision{VerbType: k8saudit.VerbCreate, StateType: k8saudit.RevisionStateK8sClusterExistingLogNotFound, Principal: "admin@example.com", ChangedTime: time.Unix(0, 0)}).
					HasRevision(clusterPath, &khifilev6.StagingRevision{VerbType: k8saudit.VerbDelete, StateType: k8saudit.RevisionStateK8sClusterDeleting, Principal: "admin@example.com", ChangedTime: start})
			},
		},
		{
			desc: "cluster delete failed",
			inputs: []input{
				{start, cluster("delete", aksactivity.ActivityStatusStarted, "c5")},
				{end, cluster("delete", aksactivity.ActivityStatusFailed, "c5")},
			},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				testchangeset.AssertTimeline(t, cs).
					HasRevision(clusterPath, &khifilev6.StagingRevision{VerbType: k8saudit.VerbUpdate, StateType: k8saudit.RevisionStateK8sClusterExisting, Principal: "admin@example.com", ChangedTime: end})
			},
		},
		{
			desc: "cluster delete failed after deleted",
			inputs: []input{
				{start, cluster("delete", aksactivity.ActivityStatusSucceeded, "c6")},
				{end, cluster("delete", aksactivity.ActivityStatusFailed, "c7")},
			},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				testchangeset.AssertTimeline(t, cs).HasNoRevision(clusterPath)
			},
		},
		{
			desc: "agent pool delete succeeded",
			inputs: []input{
				{start, pool("delete", aksactivity.ActivityStatusStarted, "p2")},
				{end, pool("delete", aksactivity.ActivityStatusSucceeded, "p2")},
			},
			assert: func(t *testing.T, cs *khifilev6.TimelineChangeSet) {
				testchangeset.AssertTimeline(t, cs).
					HasRevision(poolPath, &khifilev6.StagingRevision{VerbType: k8saudit.VerbDelete, StateType: k8saudit.RevisionStateK8sNodepoolDeleted, Principal: "admin@example.com", ChangedTime: end, ResourceBody: body}, sameNode)
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			var tracker *activityTracker
			var cs *khifilev6.TimelineChangeSet
			var err error
			for _, in := range tc.inputs {
				cs, tracker, err = mapActivityLog(ctx, testlog.NewMockLog(in.time, in.fields), tracker)
				if err != nil {
					t.Fatalf("mapActivityLog() returned an unexpected error: %v", err)
				}
			}
			tc.assert(t, cs)
		})
	}
}
