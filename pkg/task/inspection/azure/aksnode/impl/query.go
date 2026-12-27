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

	coretask "github.com/GoogleCloudPlatform/khi/pkg/core/task"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/aksnode"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
)

// syslogQueryTask queries the node logs of the AKS cluster from the Syslog table.
var syslogQueryTask = azurecommon.DefineLogAnalyticsQueryTask(
	aksnode.SyslogQueryTaskID,
	"AKS node logs",
	func(b *coretask.Binder) azurecommon.LogAnalyticsQuerySource {
		workspaceID := coretask.Use(b, azurecommon.InputWorkspaceIDTaskID.Ref())
		startTime := coretask.Use(b, azurecommon.InputStartTimeTaskID.Ref())
		endTime := coretask.Use(b, azurecommon.InputEndTimeTaskID.Ref())
		cluster := coretask.Use(b, aks.InputClusterTaskID.Ref())
		return azurecommon.LogAnalyticsQuerySource{
			Query: func(ctx context.Context) (azurecommon.LogAnalyticsQuery, error) {
				query, err := aksnode.BuildQuery(cluster.Get(ctx), startTime.Get(ctx), endTime.Get(ctx))
				if err != nil {
					return azurecommon.LogAnalyticsQuery{}, err
				}
				return azurecommon.LogAnalyticsQuery{
					WorkspaceID: workspaceID.Get(ctx),
					Query:       query,
					StartTime:   startTime.Get(ctx),
					EndTime:     endTime.Get(ctx).Add(azurecommon.IngestionDelayMargin),
				}, nil
			},
			Converter: aksnode.NormalizeRow,
		}
	},
)
