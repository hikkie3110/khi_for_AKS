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

// Package aksauditfile defines the contract of the tasks reading AKS audit logs exported to an Azure Storage account by a diagnostic setting.
package aksauditfile

import (
	"math"

	coreinspection "github.com/GoogleCloudPlatform/khi/pkg/core/inspection"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

// InspectionTypeID is the unique identifier for the AKS exported audit log files inspection type.
const InspectionTypeID = "azure-aks-from-storage-export-files"

// EnvironmentAzureStorageExport is the environment label of inspection types reading files exported from Azure.
// It differs from azurecommon.EnvironmentAzure so that the Log Analytics forms are not added to this inspection type.
const EnvironmentAzureStorageExport = "azure-storage-export"

// AKSAuditLogFilesInspectionType defines the inspection type for AKS audit logs exported to a storage account.
var AKSAuditLogFilesInspectionType = coreinspection.InspectionType{
	Id:   InspectionTypeID,
	Name: "Azure Kubernetes Service Log Files",
	Description: `Parse AKS audit log files (kube-audit or kube-audit-admin) exported to an Azure Storage account by a diagnostic setting to visualize the cluster operations on timelines.
Download the PT1H.json blobs of the insights-logs-kube-audit or insights-logs-kube-audit-admin container and upload them. Concatenate the blobs into a file to inspect a longer period.`,
	Icon:     "assets/icons/k8s.png",
	Priority: math.MaxInt - 1100,
	Labels: map[string]string{
		inspectioncore.InspectionTypeLabelKeyLogSource:    "file",
		inspectioncore.InspectionTypeLabelKeyEnvironment:  EnvironmentAzureStorageExport,
		inspectioncore.InspectionTypeLabelKeyBasePlatform: "kubernetes",
	},
}
