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

package azurecommon

import (
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

const (
	// EnvironmentAzure is the value of inspectioncore.InspectionTypeLabelKeyEnvironment for Azure.
	EnvironmentAzure = "azure"

	// LogSourceLogAnalytics is the value of inspectioncore.InspectionTypeLabelKeyLogSource for Azure Monitor Log Analytics.
	LogSourceLogAnalytics = "azure_log_analytics"

	// InspectionTypeLabelKeyClusterType is the label key for the Azure cluster type.
	// Expected values of this label key: "aks".
	InspectionTypeLabelKeyClusterType = "khi.azure/cluster_type"
)

var (
	// FeatureAxisValues lists Azure telemetry source values contributed to the core feature axes.
	FeatureAxisValues = []inspectioncore.FeatureAxisValueGroup{
		{
			AxisKey: inspectioncore.FeatureAxisKeySource,
			Values: []inspectioncore.FeatureAxisValue{
				{
					Value:       "Azure Monitor Logs",
					Description: "Resource logs collected in a Log Analytics workspace via diagnostic settings",
					Icon:        "terminal",
					Order:       150,
				},
			},
		},
	}

	// SourceAzureMonitorLogs labels a feature reading from a Log Analytics workspace.
	SourceAzureMonitorLogs = inspectioncore.FeatureAxisSource.NewLabel("Azure Monitor Logs")
)
