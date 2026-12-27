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
	"math"

	coreinspection "github.com/GoogleCloudPlatform/khi/pkg/core/inspection"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// InspectionTypeID is the unique identifier for the AKS inspection type.
const InspectionTypeID = "azure-aks"

// ClusterTypeAKS is the value of azurecommon.InspectionTypeLabelKeyClusterType for AKS.
const ClusterTypeAKS = "aks"

// AKSInspectionType defines the inspection type for Azure Kubernetes Service clusters.
var AKSInspectionType = coreinspection.InspectionType{
	Id:   InspectionTypeID,
	Name: "Azure Kubernetes Service",
	Description: `Gather and parse Azure Kubernetes Service (AKS) cluster logs from a Log Analytics workspace to visualize the cluster operations on timelines.
The cluster must send the kube-audit or kube-audit-admin resource logs to the workspace through a diagnostic setting.`,
	Icon:     "assets/icons/k8s.png",
	Priority: math.MaxInt - 500,
	Labels: map[string]string{
		inspectioncore.InspectionTypeLabelKeyLogSource:    azurecommon.LogSourceLogAnalytics,
		inspectioncore.InspectionTypeLabelKeyEnvironment:  azurecommon.EnvironmentAzure,
		inspectioncore.InspectionTypeLabelKeyBasePlatform: "kubernetes",
		azurecommon.InspectionTypeLabelKeyClusterType:     ClusterTypeAKS,
	},
}
