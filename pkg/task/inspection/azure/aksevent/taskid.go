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

// Package aksevent defines the contract of the tasks reading Kubernetes events of AKS clusters from the KubeEvents table of Log Analytics.
package aksevent

import (
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
)

// AKSEventTaskIDPrefix is the prefix of task IDs used in AKS Kubernetes event tasks.
const AKSEventTaskIDPrefix = "khi.azure/aks-event/"

// EventQueryTaskID is the task ID for querying Kubernetes events from the KubeEvents table.
var EventQueryTaskID = taskid.NewDefaultImplementationID[[]*log.Log](AKSEventTaskIDPrefix + "query")

// LogIngesterTaskID is the task ID to finalize the Kubernetes event logs to be included in the final output.
var LogIngesterTaskID = taskid.NewDefaultImplementationID[struct{}](AKSEventTaskIDPrefix + "log-ingester")

// LogGrouperTaskID is the task ID for grouping Kubernetes event logs by their involved object.
var LogGrouperTaskID = taskid.NewDefaultImplementationID[inspectiontaskbase.LogGroupMap](AKSEventTaskIDPrefix + "grouper")

// LogToTimelineMapperTaskID is the task ID for adding Kubernetes event logs to the timelines of their involved objects.
var LogToTimelineMapperTaskID = taskid.NewDefaultImplementationID[struct{}](AKSEventTaskIDPrefix + "timeline-mapper")
