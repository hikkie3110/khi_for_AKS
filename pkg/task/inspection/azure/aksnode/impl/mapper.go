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

package aksnode_impl

import (
	"context"
	"fmt"

	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	khifilev6 "github.com/GoogleCloudPlatform/khi/pkg/model/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksnode"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/common/k8saudit"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/googlecloud/k8snode"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

var _ inspectiontaskbase.TimelineMapper[struct{}] = (*syslogTimelineMapper)(nil)

// logIngesterTask sets the log type, severity and summary of Syslog logs.
var logIngesterTask = inspectiontaskbase.DefineLogIngesterTask(
	aksnode.LogIngesterTaskID,
	aksnode.SyslogQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogIngesterFunc {
		return func(ctx context.Context, l *log.Log) (*khifilev6.LogChangeSet, error) {
			return processSyslog(l)
		}
	},
)

// logGrouperTask groups Syslog logs by node and process.
var logGrouperTask = inspectiontaskbase.DefineLogGrouperTask(
	aksnode.LogGrouperTaskID,
	aksnode.SyslogQueryTaskID.Ref(),
	func(b *coretask.Binder) inspectiontaskbase.LogGrouperFunc {
		return func(ctx context.Context, l *log.Log) string {
			fields, err := aksnode.ExtractSyslog(l.NodeReader)
			if err != nil {
				return "unknown"
			}
			return fields.GroupKey()
		}
	},
)

// logToTimelineMapperTask adds Syslog logs to the timelines of their nodes and processes.
var logToTimelineMapperTask = inspectiontaskbase.DefineLogToTimelineMapperTask(
	aksnode.LogToTimelineMapperTaskID,
	inspectiontaskbase.TimelineMapperInputs{
		LogIngester: aksnode.LogIngesterTaskID.Ref(),
		GroupedLogs: aksnode.LogGrouperTaskID.Ref(),
	},
	func(b *coretask.Binder) inspectiontaskbase.TimelineMapper[struct{}] {
		return &syslogTimelineMapper{cluster: coretask.Use(b, aks.InputClusterTaskID.Ref())}
	},
	inspectioncore.FeatureTaskLabel(inspectioncore.FeatureTaskSpec{
		Title:          "Kubernetes Node Logs",
		Description:    "Syslog of the nodes (such as kubelet and containerd) collected by Container insights into the Syslog table, shown per node and process.",
		Order:          3000,
		DefaultEnabled: false,
		Labels: []inspectioncore.FeatureLabel{
			inspectioncore.DomainCoreKubernetes,
			azurecommon.SourceAzureMonitorLogs,
			inspectioncore.CostHeavy.WithTooltip("Volume grows with the node count. kubelet writes many logs."),
		},
	}),
)

// syslogTimelineMapper maps grouped Syslog logs to node timelines.
type syslogTimelineMapper struct {
	inspectiontaskbase.StatelessMapperBase
	cluster coretask.Input[aks.ClusterIdentity]
}

// ProcessLogByGroup maps a single Syslog log to the timeline of its node process.
func (m *syslogTimelineMapper) ProcessLogByGroup(ctx context.Context, l *log.Log, _ struct{}) (*khifilev6.TimelineChangeSet, struct{}, error) {
	cs, err := mapSyslog(ctx, l, m.cluster.Get(ctx).Name)
	return cs, struct{}{}, err
}

// processSyslog sets the log type, timestamp, severity and summary of a Syslog log.
// The severity and summary parsed from the message (e.g. klog of kubelet) take precedence over the SeverityLevel column and the raw message.
func processSyslog(l *log.Log) (*khifilev6.LogChangeSet, error) {
	fields, err := aksnode.ExtractSyslog(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the Syslog fields: %w", err)
	}
	cs, err := khifilev6.NewLogChangeSet(l)
	if err != nil {
		return nil, err
	}
	cs.SetLogType(k8snode.LogTypeNode)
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

// mapSyslog adds an event for a Syslog log to the timeline of its process under the node, or to the node timeline when the process name is empty.
func mapSyslog(ctx context.Context, l *log.Log, clusterName string) (*khifilev6.TimelineChangeSet, error) {
	fields, err := aksnode.ExtractSyslog(l.NodeReader)
	if err != nil {
		return nil, fmt.Errorf("failed to extract the Syslog fields: %w", err)
	}
	nodePath := k8saudit.MustResourceTimeline(ctx, clusterName, &k8saudit.ResourceIdentity{
		APIVersion: "core/v1",
		Kind:       "node",
		Name:       fields.NodeName,
	})
	cs := khifilev6.NewTimelineChangeSet(l)
	if fields.ProcessName == "" {
		cs.AddEvent(nodePath)
	} else {
		cs.AddEvent(k8snode.MustNodeComponentTimeline(ctx, nodePath, fields.ProcessName))
	}
	return cs, nil
}
