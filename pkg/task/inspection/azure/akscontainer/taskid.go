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

// Package akscontainer defines the contract of the tasks reading container logs of AKS clusters from the ContainerLogV2 table of Log Analytics.
package akscontainer

import (
	inspectiontaskbase "github.com/GoogleCloudPlatform/khi/pkg/core/inspection/taskbase"
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
	"github.com/GoogleCloudPlatform/khi/pkg/model/log"
)

// AKSContainerTaskIDPrefix is the prefix of task IDs used in AKS container log tasks.
const AKSContainerTaskIDPrefix = "khi.azure/aks-container/"

// InputNamespacesTaskID is the task ID for the namespaces to read container logs from. An empty list means all namespaces.
var InputNamespacesTaskID = taskid.NewDefaultImplementationID[[]string](AKSContainerTaskIDPrefix + "input-namespaces")

// ContainerLogQueryTaskID is the task ID for querying container logs from the ContainerLogV2 table.
var ContainerLogQueryTaskID = taskid.NewDefaultImplementationID[[]*log.Log](AKSContainerTaskIDPrefix + "query")

// LogIngesterTaskID is the task ID to finalize the container logs to be included in the final output.
var LogIngesterTaskID = taskid.NewDefaultImplementationID[struct{}](AKSContainerTaskIDPrefix + "log-ingester")

// LogGrouperTaskID is the task ID for grouping container logs by Pod.
var LogGrouperTaskID = taskid.NewDefaultImplementationID[inspectiontaskbase.LogGroupMap](AKSContainerTaskIDPrefix + "grouper")

// LogToTimelineMapperTaskID is the task ID for adding container logs to the timelines of their containers.
var LogToTimelineMapperTaskID = taskid.NewDefaultImplementationID[struct{}](AKSContainerTaskIDPrefix + "timeline-mapper")

// TailTaskID is the task ID of the task depending on all container log mappers.
var TailTaskID = taskid.NewDefaultImplementationID[struct{}](AKSContainerTaskIDPrefix + "tail")
