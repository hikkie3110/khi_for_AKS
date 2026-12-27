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
	"fmt"

	"github.com/GoogleCloudPlatform/khi/pkg/common/patternfinder"
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksevent"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

var _ inspectiontaskbase.TimelineMapper[struct{}] = (*kubeEventTimelineMapper)(nil)

// logIngesterTask sets the log type, severity and summary of KubeEvents logs.
var logIngesterTask = inspectiontaskbase.DefineLogIngesterTask(
	aksevent.LogIngesterTaskID,
	aksevent.EventQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogIngesterFunc {
		finder := coretask.Use(b, k8saudit.ResourceUIDPatternFinderTaskID.Ref())
		return func(ctx context.Context, l *log.Log) (*khifilev6.LogChangeSet, error) {
			return processKubeEventLog(l, finder.Get(ctx))
		}
	},
)

// logGrouperTask groups KubeEvents logs by their involved object.
var logGrouperTask = inspectiontaskbase.DefineLogGrouperTask(
	aksevent.LogGrouperTaskID,
	aksevent.EventQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogGrouperFunc {
		return func(ctx context.Context, l *log.Log) string {
			event, err := aksevent.ExtractKubeEvent(l.NodeReader)
			if err != nil {
				return "unknown"
			}
			return event.ResourceIdentity().String()
		}
	},
)

// logToTimelineMapperTask adds KubeEvents logs to the timelines of their involved objects.
var logToTimelineMapperTask = inspectiontaskbase.DefineLogToTimelineMapperTask(
	aksevent.LogToTimelineMapperTaskID,
	inspectiontaskbase.TimelineMapperInputs{
		LogIngester: aksevent.LogIngesterTaskID.Ref(),
		GroupedLogs: aksevent.LogGrouperTaskID.Ref(),
	},
	func(b *coretask.Binder) inspectiontaskbase.TimelineMapper[struct{}] {
		return &kubeEventTimelineMapper{
			cluster: coretask.Use(b, aks.InputClusterTaskID.Ref()),
			finder:  coretask.Use(b, k8saudit.ResourceUIDPatternFinderTaskID.Ref()),
		}
	},
	inspectioncore.FeatureTaskLabel(inspectioncore.FeatureTaskSpec{
		Title:          "Kubernetes Event Logs",
		Description:    "Kubernetes Events (such as scheduling, scaling, and warnings) collected by Container insights into the KubeEvents table.",
		Order:          2000,
		DefaultEnabled: false,
		Labels: []inspectioncore.FeatureLabel{
			inspectioncore.DomainCoreKubernetes,
			azurecommon.SourceAzureMonitorLogs,
			inspectioncore.CostLight.WithTooltip("Container insights collects only Warning events by default. Normal events are included only when enabled in the data collection settings."),
		},
	}),
)

// kubeEventTimelineMapper maps grouped KubeEvents logs to resource timelines.
type kubeEventTimelineMapper struct {
	inspectiontaskbase.StatelessMapperBase
	cluster coretask.Input[aks.ClusterIdentity]
	finder  coretask.Input[patternfinder.PatternFinder[*k8saudit.ResourceIdentity]]
}

// ProcessLogByGroup maps a single KubeEvents log to the timeline of its involved object.
func (m *kubeEventTimelineMapper) ProcessLogByGroup(ctx context.Context, l *log.Log, _ struct{}) (*khifilev6.TimelineChangeSet, struct{}, error) {
	cs, err := mapKubeEventLog(ctx, l, m.cluster.Get(ctx).Name, m.finder.Get(ctx))
	return cs, struct{}{}, err
}

// processKubeEventLog sets the log type, timestamp, severity and summary of a KubeEvents log.
// The summary shows the resources that finder resolves from the resource UIDs in the event message.
func processKubeEventLog(l *log.Log, finder patternfinder.PatternFinder[*k8saudit.ResourceIdentity]) (*khifilev6.LogChangeSet, error) {
	event, err := aksevent.ExtractKubeEvent(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the KubeEvents fields: %w", err)
	}
	cs, err := khifilev6.NewLogChangeSet(l)
	if err != nil {
		return nil, err
	}
	cs.SetLogType(k8saudit.LogTypeEvent)
	cs.SetTimestamp(l.Timestamp)
	switch event.Type {
	case "Warning":
		cs.SetSeverity(inspectioncore.SeverityWarning)
	case "Normal":
		cs.SetSeverity(inspectioncore.SeverityInfo)
	default:
		cs.SetSeverity(inspectioncore.SeverityUnknown)
	}
	cs.SetSummary(k8saudit.FormatEventSummary(event.Reason, event.Message, finder))
	return cs, nil
}

// mapKubeEventLog adds an event to the timeline of the involved object and to the timelines of the resources that finder resolves from the resource UIDs in the event message.
func mapKubeEventLog(ctx context.Context, l *log.Log, clusterName string, finder patternfinder.PatternFinder[*k8saudit.ResourceIdentity]) (*khifilev6.TimelineChangeSet, error) {
	event, err := aksevent.ExtractKubeEvent(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the KubeEvents fields: %w", err)
	}
	cs := khifilev6.NewTimelineChangeSet(l)
	cs.AddEvent(k8saudit.MustResourceTimeline(ctx, clusterName, event.ResourceIdentity()))
	if event.Message != "" && finder != nil {
		matches := patternfinder.FindAllWithStarterRunes(event.Message, finder, true, k8saudit.EventMessageUIDStarterRunes...)
		for _, match := range matches {
			cs.AddEvent(k8saudit.MustResourceTimeline(ctx, clusterName, match.Value))
		}
	}
	return cs, nil
}
