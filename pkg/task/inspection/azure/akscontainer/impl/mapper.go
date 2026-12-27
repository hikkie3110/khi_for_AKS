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

package akscontainer_impl

import (
	"context"
	"fmt"

	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/akscontainer"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/googlecloud/k8scontainer"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

var _ inspectiontaskbase.TimelineMapper[struct{}] = (*containerLogTimelineMapper)(nil)

// logIngesterTask sets the log type, severity and summary of ContainerLogV2 logs.
var logIngesterTask = inspectiontaskbase.DefineLogIngesterTask(
	akscontainer.LogIngesterTaskID,
	akscontainer.ContainerLogQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogIngesterFunc {
		return func(ctx context.Context, l *log.Log) (*khifilev6.LogChangeSet, error) {
			return processContainerLog(l)
		}
	},
)

// logGrouperTask groups ContainerLogV2 logs by Pod.
var logGrouperTask = inspectiontaskbase.DefineLogGrouperTask(
	akscontainer.LogGrouperTaskID,
	akscontainer.ContainerLogQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogGrouperFunc {
		return func(ctx context.Context, l *log.Log) string {
			fields, err := akscontainer.ExtractContainerLog(l.NodeReader)
			if err != nil {
				return "unknown"
			}
			return fields.GroupKey()
		}
	},
)

// logToTimelineMapperTask adds ContainerLogV2 logs to the timelines of their containers.
var logToTimelineMapperTask = inspectiontaskbase.DefineLogToTimelineMapperTask(
	akscontainer.LogToTimelineMapperTaskID,
	inspectiontaskbase.TimelineMapperInputs{
		LogIngester: akscontainer.LogIngesterTaskID.Ref(),
		GroupedLogs: akscontainer.LogGrouperTaskID.Ref(),
	},
	func(b *coretask.Binder) inspectiontaskbase.TimelineMapper[struct{}] {
		return &containerLogTimelineMapper{cluster: coretask.Use(b, aks.InputClusterTaskID.Ref())}
	},
)

// tailTask depends on all container log mappers so that selecting the Kubernetes Container Logs feature runs them.
var tailTask = coretask.DefineTailTask(
	akscontainer.TailTaskID,
	[]coretask.Dependency{
		akscontainer.LogToTimelineMapperTaskID.Ref(),
	},
	inspectioncore.FeatureTaskLabel(inspectioncore.FeatureTaskSpec{
		Title:          "Kubernetes Container Logs",
		Description:    "Application stdout and stderr output from containers collected by Container insights into the ContainerLogV2 table, shown per Pod.",
		Order:          4000,
		DefaultEnabled: false,
		Labels: []inspectioncore.FeatureLabel{
			inspectioncore.DomainCoreKubernetes,
			azurecommon.SourceAzureMonitorLogs,
			inspectioncore.CostHeavy.WithTooltip(`Volume grows with Pod count and is often the largest source. Filter by "Namespaces (Container logs)".`),
		},
	}),
)

// containerLogTimelineMapper maps grouped ContainerLogV2 logs to container timelines.
type containerLogTimelineMapper struct {
	inspectiontaskbase.StatelessMapperBase
	cluster coretask.Input[aks.ClusterIdentity]
}

// ProcessLogByGroup maps a single ContainerLogV2 log to the timeline of its container.
func (m *containerLogTimelineMapper) ProcessLogByGroup(ctx context.Context, l *log.Log, _ struct{}) (*khifilev6.TimelineChangeSet, struct{}, error) {
	cs, err := mapContainerLog(ctx, l, m.cluster.Get(ctx).Name)
	return cs, struct{}{}, err
}

// processContainerLog sets the log type, timestamp, severity and summary of a ContainerLogV2 log.
// The severity and summary parsed from the message take precedence over the LogLevel column and the raw message.
func processContainerLog(l *log.Log) (*khifilev6.LogChangeSet, error) {
	fields, err := akscontainer.ExtractContainerLog(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the ContainerLogV2 fields: %w", err)
	}
	cs, err := khifilev6.NewLogChangeSet(l)
	if err != nil {
		return nil, err
	}
	cs.SetLogType(k8scontainer.LogTypeContainer)
	cs.SetTimestamp(l.Timestamp)
	severity := inspectioncore.SeverityUnknown
	if fields.Severity != nil {
		severity = fields.Severity
	}
	summary := fields.Message
	if fields.ParsedMessage != nil {
		if parsed, err := fields.ParsedMessage.Severity(); err == nil && parsed != nil && parsed != inspectioncore.SeverityUnknown {
			severity = parsed
		}
		if message, err := fields.ParsedMessage.MainMessage(); err == nil && message != "" {
			summary = message
		}
	}
	cs.SetSeverity(severity)
	cs.SetSummary(summary)
	return cs, nil
}

// mapContainerLog adds an event for a ContainerLogV2 log to the timeline of its container.
func mapContainerLog(ctx context.Context, l *log.Log, clusterName string) (*khifilev6.TimelineChangeSet, error) {
	fields, err := akscontainer.ExtractContainerLog(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the ContainerLogV2 fields: %w", err)
	}
	podPath := k8saudit.MustResourceTimeline(ctx, clusterName, &k8saudit.ResourceIdentity{
		APIVersion: "core/v1",
		Kind:       "pod",
		Namespace:  fields.Namespace,
		Name:       fields.PodName,
	})
	cs := khifilev6.NewTimelineChangeSet(l)
	cs.AddEvent(k8saudit.MustK8sContainerTimeline(ctx, podPath, fields.ContainerName))
	return cs, nil
}
