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

package aksactivity

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

const (
	// ActivityStatusOther is a status other than the ones below, or an empty status.
	ActivityStatusOther ActivityStatus = iota
	// ActivityStatusStarted means the operation has started.
	ActivityStatusStarted
	// ActivityStatusAccepted means the long-running operation was accepted and is in progress.
	ActivityStatusAccepted
	// ActivityStatusSucceeded means the operation has completed successfully.
	ActivityStatusSucceeded
	// ActivityStatusFailed means the operation has failed.
	ActivityStatusFailed
)

var (
	pathResourceID         = structured.CompileFieldPath("_ResourceId")
	pathOperationNameValue = structured.CompileFieldPath("OperationNameValue")
	pathActivityStatus     = structured.CompileFieldPath("ActivityStatusValue")
	pathActivitySubstatus  = structured.CompileFieldPath("ActivitySubstatusValue")
	pathCaller             = structured.CompileFieldPath("Caller")
	pathCorrelationID      = structured.CompileFieldPath("CorrelationId")
	pathLevel              = structured.CompileFieldPath("Level")
	pathProperties         = structured.CompileFieldPath("Properties_d")

	resourceIDPattern = regexp.MustCompile(`(?i)/resourcegroups/([^/]+)/providers/microsoft\.containerservice/managedclusters/([^/]+)(?:/agentpools/([^/]+))?`)
	operationPattern  = regexp.MustCompile(`(?i)^microsoft\.containerservice/managedclusters/(?:agentpools/)?(.+)$`)
)

var activityStatuses = map[string]ActivityStatus{
	"start":     ActivityStatusStarted,
	"started":   ActivityStatusStarted,
	"accept":    ActivityStatusAccepted,
	"accepted":  ActivityStatusAccepted,
	"success":   ActivityStatusSucceeded,
	"succeeded": ActivityStatusSucceeded,
	"failure":   ActivityStatusFailed,
	"failed":    ActivityStatusFailed,
}

var levelSeverities = map[string]*pb.Severity{
	"critical":      inspectioncore.SeverityFatal,
	"error":         inspectioncore.SeverityError,
	"warning":       inspectioncore.SeverityWarning,
	"informational": inspectioncore.SeverityInfo,
	"verbose":       inspectioncore.SeverityInfo,
}

// ActivityStatus is the normalized status of an activity log.
type ActivityStatus int

// ActivityLogFieldSet holds the fields of an AzureActivity row used to build timelines.
type ActivityLogFieldSet struct {
	// ResourceGroup is the resource group of the cluster in lower case.
	ResourceGroup string
	// ClusterName is the AKS cluster name in lower case.
	ClusterName string
	// AgentPoolName is the agent pool name in lower case, or empty for operations on the cluster.
	AgentPoolName string
	// OperationName is the full operation name such as MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/WRITE.
	OperationName string
	// Operation is the operation relative to the target resource in lower case, such as "write", "delete" or "listclusterusercredential/action".
	Operation string
	// StatusText is the raw ActivityStatusValue.
	StatusText string
	// Status is the normalized status.
	Status ActivityStatus
	// Substatus is the raw ActivitySubstatusValue such as "Created" or "Conflict".
	Substatus string
	// Caller is the user, service principal or managed identity that called the operation.
	Caller string
	// CorrelationID groups the logs of the same operation.
	CorrelationID string
	// Severity is the severity read from the Level column, or nil when it is unknown.
	Severity *pb.Severity
	// Properties is the Properties_d column, or nil when it is missing.
	Properties structured.Node
}

// IsAgentPool returns true when the target of the operation is an agent pool.
func (f ActivityLogFieldSet) IsAgentPool() bool {
	return f.AgentPoolName != ""
}

// GroupKey returns the key grouping logs by the target resource.
func (f ActivityLogFieldSet) GroupKey() string {
	if f.IsAgentPool() {
		return fmt.Sprintf("agentpool/%s/%s/%s", f.ResourceGroup, f.ClusterName, f.AgentPoolName)
	}
	return fmt.Sprintf("cluster/%s/%s", f.ResourceGroup, f.ClusterName)
}

// ExtractActivityLog extracts ActivityLogFieldSet from a normalized AzureActivity row.
func ExtractActivityLog(reader *structured.NodeReader) (ActivityLogFieldSet, error) {
	if mock, ok := structured.GetMock[ActivityLogFieldSet](reader); ok {
		return mock, nil
	}
	resourceID := reader.ReadStringOrDefault(pathResourceID, "")
	matches := resourceIDPattern.FindStringSubmatch(resourceID)
	if matches == nil {
		return ActivityLogFieldSet{}, fmt.Errorf("%q is not a resource ID of an AKS cluster or agent pool", resourceID)
	}
	result := ActivityLogFieldSet{
		ResourceGroup: strings.ToLower(matches[1]),
		ClusterName:   strings.ToLower(matches[2]),
		AgentPoolName: strings.ToLower(matches[3]),
		OperationName: reader.ReadStringOrDefault(pathOperationNameValue, ""),
		StatusText:    reader.ReadStringOrDefault(pathActivityStatus, ""),
		Substatus:     reader.ReadStringOrDefault(pathActivitySubstatus, ""),
		Caller:        reader.ReadStringOrDefault(pathCaller, ""),
		CorrelationID: reader.ReadStringOrDefault(pathCorrelationID, ""),
		Severity:      levelSeverities[strings.ToLower(reader.ReadStringOrDefault(pathLevel, ""))],
	}
	result.Status = ActivityStatusOther
	if status, ok := activityStatuses[strings.ToLower(result.StatusText)]; ok {
		result.Status = status
	}
	if operation := operationPattern.FindStringSubmatch(result.OperationName); operation != nil {
		result.Operation = strings.ToLower(operation[1])
	} else {
		result.Operation = strings.ToLower(result.OperationName)
	}
	if properties, err := reader.GetReader(pathProperties); err == nil && properties.Node.Type() == structured.MapNodeType {
		result.Properties = properties.Node
	}
	return result, nil
}

// BuildQuery returns the KQL query reading the activity logs of the cluster and its agent pools.
func BuildQuery(cluster aks.ClusterIdentity) (string, error) {
	if cluster.Name == "" {
		return "", fmt.Errorf("cluster name must not be empty")
	}
	return fmt.Sprintf(
		"AzureActivity\n| where %s\n| where OperationNameValue startswith \"MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS\"",
		cluster.ResourceIDWithChildrenFilter(),
	), nil
}

// NormalizeRow converts an AzureActivity row to JSON keeping the column names.
// Properties_d is set to the JSON object decoded from Properties_d or Properties because Log Analytics returns dynamic columns as JSON strings,
// and it is removed when neither of them is a JSON object so that it can be used as a resource body.
func NormalizeRow(row loganalytics.Row) (data []byte, timestamp time.Time, ok bool, err error) {
	timestamp, err = azurecommon.ReadRowTimestamp(row, "TimeGenerated")
	if err != nil {
		return nil, time.Time{}, false, err
	}
	normalized := make(loganalytics.Row, len(row)+1)
	for column, value := range row {
		normalized[column] = value
	}
	properties := row["Properties_d"]
	if properties == nil {
		properties = row["Properties"]
	}
	if text, isString := properties.(string); isString {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(text), &decoded); err == nil {
			properties = decoded
		}
	}
	if _, isObject := properties.(map[string]any); isObject {
		normalized["Properties_d"] = properties
	} else {
		delete(normalized, "Properties_d")
	}
	data, err = json.Marshal(normalized)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("failed to encode the AzureActivity row: %w", err)
	}
	return data, timestamp, true, nil
}
