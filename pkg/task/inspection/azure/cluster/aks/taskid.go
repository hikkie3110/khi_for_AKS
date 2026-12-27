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

package aks

import (
	"github.com/GoogleCloudPlatform/khi/pkg/core/task/taskid"
)

// AKSTaskIDPrefix is the prefix of task IDs used in AKS related tasks.
const AKSTaskIDPrefix = "khi.azure/aks/"

// InputClusterTaskID is the task ID for the AKS cluster to inspect.
var InputClusterTaskID = taskid.NewDefaultImplementationID[ClusterIdentity](AKSTaskIDPrefix + "input-cluster")

// HeaderSuggestedFileNameTaskID is the task ID supplying the suggested file name of the generated KHI file.
var HeaderSuggestedFileNameTaskID = taskid.NewDefaultImplementationID[struct{}](AKSTaskIDPrefix + "header-suggested-file-name")
