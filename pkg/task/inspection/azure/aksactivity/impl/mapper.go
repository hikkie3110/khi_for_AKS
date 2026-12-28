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
	"context"
	"fmt"
	"time"

	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksactivity"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

var _ inspectiontaskbase.TimelineMapper[*activityTracker] = (*activityTimelineMapper)(nil)

// logIngesterTask sets the log type, severity and summary of activity logs.
var logIngesterTask = inspectiontaskbase.DefineLogIngesterTask(
	aksactivity.LogIngesterTaskID,
	aksactivity.ActivityQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogIngesterFunc {
		return func(ctx context.Context, l *log.Log) (*khifilev6.LogChangeSet, error) {
			return processActivityLog(l)
		}
	},
)

// logGrouperTask groups activity logs by the cluster or the agent pool.
var logGrouperTask = inspectiontaskbase.DefineLogGrouperTask(
	aksactivity.LogGrouperTaskID,
	aksactivity.ActivityQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogGrouperFunc {
		return func(ctx context.Context, l *log.Log) string {
			fields, err := aksactivity.ExtractActivityLog(l.NodeReader)
			if err != nil {
				return "unknown"
			}
			return fields.GroupKey()
		}
	},
)

// logToTimelineMapperTask adds activity logs to the timelines of clusters, agent pools and operations.
var logToTimelineMapperTask = inspectiontaskbase.DefineLogToTimelineMapperTask(
	aksactivity.LogToTimelineMapperTaskID,
	inspectiontaskbase.TimelineMapperInputs{
		LogIngester: aksactivity.LogIngesterTaskID.Ref(),
		GroupedLogs: aksactivity.LogGrouperTaskID.Ref(),
	},
	func(b *coretask.Binder) inspectiontaskbase.TimelineMapper[*activityTracker] {
		return &activityTimelineMapper{}
	},
	inspectioncore.FeatureTaskLabel(inspectioncore.FeatureTaskSpec{
		Title:          "Azure Activity Logs",
		Description:    "Cluster and agent pool creation, update, scaling, upgrade and deletion from the AzureActivity table. Requires exporting the activity log of the subscription to the workspace.",
		Order:          5000,
		DefaultEnabled: false,
		Labels: []inspectioncore.FeatureLabel{
			inspectioncore.DomainControlPlaneAndLifecycle,
			azurecommon.SourceAzureMonitorLogs,
			inspectioncore.CostLight,
		},
	}),
)

// activityTracker holds the state of a cluster or an agent pool while its activity logs are mapped in time order.
type activityTracker struct {
	startedOperations   map[string]struct{}
	hasResourceRevision bool
	// deleting is true while a deletion started in the logs is not finished.
	deleting bool
}

// activityTimelineMapper maps grouped activity logs to timelines.
type activityTimelineMapper struct {
	inspectiontaskbase.SinglePassMapperBase[*activityTracker]
}

func newActivityTracker() *activityTracker {
	return &activityTracker{startedOperations: map[string]struct{}{}}
}

// ProcessLogByGroup maps a single activity log.
func (m *activityTimelineMapper) ProcessLogByGroup(ctx context.Context, l *log.Log, tracker *activityTracker) (*khifilev6.TimelineChangeSet, *activityTracker, error) {
	return mapActivityLog(ctx, l, tracker)
}

// processActivityLog sets the log type, timestamp, severity and summary of an activity log.
func processActivityLog(l *log.Log) (*khifilev6.LogChangeSet, error) {
	fields, err := aksactivity.ExtractActivityLog(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the AzureActivity fields: %w", err)
	}
	cs, err := khifilev6.NewLogChangeSet(l)
	if err != nil {
		return nil, err
	}
	cs.SetLogType(aksactivity.LogTypeAzureActivity)
	cs.SetTimestamp(l.Timestamp)
	severity := fields.Severity
	if severity == nil {
		severity = inspectioncore.SeverityUnknown
		if fields.Status == aksactivity.ActivityStatusFailed {
			severity = inspectioncore.SeverityError
		}
	}
	cs.SetSeverity(severity)
	summary := fmt.Sprintf("%s: %s", fields.StatusText, fields.OperationName)
	if fields.Substatus != "" {
		summary += fmt.Sprintf(" (%s)", fields.Substatus)
	}
	cs.SetSummary(summary)
	return cs, nil
}

// mapActivityLog adds an event to the cluster or agent pool timeline, revisions to the operation timeline identified by the correlation ID,
// and lifecycle revisions to the cluster or agent pool timeline for write and delete operations.
// Activity logs do not distinguish creation from update, so a successful write is shown as an update making the resource existing.
func mapActivityLog(ctx context.Context, l *log.Log, tracker *activityTracker) (*khifilev6.TimelineChangeSet, *activityTracker, error) {
	if tracker == nil {
		tracker = newActivityTracker()
	}
	fields, err := aksactivity.ExtractActivityLog(l.NodeReader)
	if err != nil {
		return nil, tracker, fmt.Errorf("failed to extract the AzureActivity fields: %w", err)
	}
	clusterPath := aksactivity.MustAKSClusterTimeline(ctx, aksactivity.MustResourceGroupTimeline(ctx, fields.ResourceGroup), fields.ClusterName)
	targetPath := clusterPath
	if fields.IsAgentPool() {
		targetPath = aksactivity.MustAKSAgentPoolTimeline(ctx, clusterPath, fields.AgentPoolName)
	}
	operationPath := aksactivity.MustAzureOperationTimeline(ctx, targetPath, fields.Operation, fields.CorrelationID)

	cs := khifilev6.NewTimelineChangeSet(l)
	cs.AddEvent(targetPath)

	_, started := tracker.startedOperations[fields.CorrelationID]
	switch fields.Status {
	case aksactivity.ActivityStatusStarted:
		tracker.startedOperations[fields.CorrelationID] = struct{}{}
		cs.AddRevision(operationPath, &khifilev6.StagingRevision{
			VerbType:     aksactivity.VerbAzureOperationStart,
			StateType:    aksactivity.RevisionStateAzureOperationStarted,
			Principal:    fields.Caller,
			ChangedTime:  l.Timestamp,
			ResourceBody: fields.Properties,
		})
	case aksactivity.ActivityStatusSucceeded, aksactivity.ActivityStatusFailed:
		if !started {
			cs.AddRevision(operationPath, &khifilev6.StagingRevision{
				VerbType:    aksactivity.VerbAzureOperationStart,
				StateType:   aksactivity.RevisionStateAzureOperationStartedLogNotFound,
				Principal:   fields.Caller,
				ChangedTime: time.Unix(0, 0),
			})
		}
		state := aksactivity.RevisionStateAzureOperationSucceeded
		if fields.Status == aksactivity.ActivityStatusFailed {
			state = aksactivity.RevisionStateAzureOperationFailed
		}
		cs.AddRevision(operationPath, &khifilev6.StagingRevision{
			VerbType:     aksactivity.VerbAzureOperationFinish,
			StateType:    state,
			Principal:    fields.Caller,
			ChangedTime:  l.Timestamp,
			ResourceBody: fields.Properties,
		})
	default:
		cs.AddEvent(operationPath)
	}

	addLifecycleRevision(cs, tracker, targetPath, fields, l.Timestamp)
	return cs, tracker, nil
}

// addLifecycleRevision adds the revisions of the cluster or agent pool for successful writes and for deletions.
// A failed deletion makes the resource existing again when the deletion started in the logs.
func addLifecycleRevision(cs *khifilev6.TimelineChangeSet, tracker *activityTracker, targetPath *khifilev6.TimelinePath, fields aksactivity.ActivityLogFieldSet, timestamp time.Time) {
	existing, deleting, deleted := k8saudit.RevisionStateK8sClusterExisting, k8saudit.RevisionStateK8sClusterDeleting, k8saudit.RevisionStateK8sClusterDeleted
	existingLogNotFound := k8saudit.RevisionStateK8sClusterExistingLogNotFound
	if fields.IsAgentPool() {
		existing, deleting, deleted = k8saudit.RevisionStateK8sNodepoolExisting, k8saudit.RevisionStateK8sNodepoolDeleting, k8saudit.RevisionStateK8sNodepoolDeleted
		existingLogNotFound = k8saudit.RevisionStateK8sNodepoolExistingLogNotFound
	}
	switch {
	case fields.Operation == "write" && fields.Status == aksactivity.ActivityStatusSucceeded,
		fields.Operation == "delete" && fields.Status == aksactivity.ActivityStatusFailed && tracker.deleting:
		cs.AddRevision(targetPath, &khifilev6.StagingRevision{
			VerbType:     k8saudit.VerbUpdate,
			StateType:    existing,
			Principal:    fields.Caller,
			ChangedTime:  timestamp,
			ResourceBody: fields.Properties,
		})
		tracker.hasResourceRevision = true
		tracker.deleting = false
	case fields.Operation == "delete" && fields.Status == aksactivity.ActivityStatusStarted:
		if !tracker.hasResourceRevision {
			cs.AddRevision(targetPath, &khifilev6.StagingRevision{
				VerbType:    k8saudit.VerbCreate,
				StateType:   existingLogNotFound,
				Principal:   fields.Caller,
				ChangedTime: time.Unix(0, 0),
			})
		}
		cs.AddRevision(targetPath, &khifilev6.StagingRevision{
			VerbType:     k8saudit.VerbDelete,
			StateType:    deleting,
			Principal:    fields.Caller,
			ChangedTime:  timestamp,
			ResourceBody: fields.Properties,
		})
		tracker.hasResourceRevision = true
		tracker.deleting = true
	case fields.Operation == "delete" && fields.Status == aksactivity.ActivityStatusSucceeded:
		cs.AddRevision(targetPath, &khifilev6.StagingRevision{
			VerbType:     k8saudit.VerbDelete,
			StateType:    deleted,
			Principal:    fields.Caller,
			ChangedTime:  timestamp,
			ResourceBody: fields.Properties,
		})
		tracker.hasResourceRevision = true
		tracker.deleting = false
	}
}
