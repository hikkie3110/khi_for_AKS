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

package akscontainer

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/logutil"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/googlecloud/k8scontainer"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

var (
	pathPodNamespace  = structured.CompileFieldPath("PodNamespace")
	pathPodName       = structured.CompileFieldPath("PodName")
	pathContainerName = structured.CompileFieldPath("ContainerName")
	pathLogMessage    = structured.CompileFieldPath("LogMessage")
	pathLogLevel      = structured.CompileFieldPath("LogLevel")
	pathLogSource     = structured.CompileFieldPath("LogSource")
	pathComputer      = structured.CompileFieldPath("Computer")
)

// namespacePattern matches a Kubernetes namespace name (RFC 1123 label).
var namespacePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)

// logLevelSeverities maps the LogLevel values of ContainerLogV2 to severities.
var logLevelSeverities = map[string]*pb.Severity{
	"critical": inspectioncore.SeverityFatal,
	"error":    inspectioncore.SeverityError,
	"warning":  inspectioncore.SeverityWarning,
	"info":     inspectioncore.SeverityInfo,
	"debug":    inspectioncore.SeverityInfo,
	"trace":    inspectioncore.SeverityInfo,
}

// ContainerLogFieldSet holds the fields of a ContainerLogV2 row used to build timelines.
type ContainerLogFieldSet struct {
	// Namespace is the namespace of the Pod.
	Namespace string
	// PodName is the name of the Pod.
	PodName string
	// ContainerName is the name of the container.
	ContainerName string
	// NodeName is the node running the Pod (the Computer column).
	NodeName string
	// Message is the raw log message.
	Message string
	// Severity is the severity read from the LogLevel column, or nil when it is unknown.
	Severity *pb.Severity
	// Stream is the output stream of the log, "stdout" or "stderr".
	Stream string
	// ParsedMessage holds the structured parse result of Message.
	ParsedMessage *logutil.ParseStructuredLogResult
}

// GroupKey returns the key grouping logs by Pod.
func (f ContainerLogFieldSet) GroupKey() string {
	return fmt.Sprintf("%s/%s", f.Namespace, f.PodName)
}

// ExtractContainerLog extracts ContainerLogFieldSet from a normalized ContainerLogV2 row.
func ExtractContainerLog(reader *structured.NodeReader) (ContainerLogFieldSet, error) {
	if mock, ok := structured.GetMock[ContainerLogFieldSet](reader); ok {
		return mock, nil
	}
	result := ContainerLogFieldSet{
		Namespace:     reader.ReadStringOrDefault(pathPodNamespace, "unknown"),
		PodName:       reader.ReadStringOrDefault(pathPodName, "unknown"),
		ContainerName: reader.ReadStringOrDefault(pathContainerName, "unknown"),
		NodeName:      reader.ReadStringOrDefault(pathComputer, ""),
		Message:       reader.ReadStringOrDefault(pathLogMessage, ""),
		Severity:      logLevelSeverities[strings.ToLower(reader.ReadStringOrDefault(pathLogLevel, ""))],
		Stream:        reader.ReadStringOrDefault(pathLogSource, ""),
	}
	result.ParsedMessage = k8scontainer.DefaultContainerLogParser.TryParse(k8scontainer.ContainerLogContext{
		Namespace:     result.Namespace,
		PodName:       result.PodName,
		ContainerName: result.ContainerName,
	}, result.Message)
	return result, nil
}

// ParseNamespaces parses a comma or space separated namespace list. An empty value means all namespaces.
func ParseNamespaces(value string) ([]string, error) {
	fields := strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' })
	namespaces := []string{}
	seen := map[string]struct{}{}
	for _, field := range fields {
		if !namespacePattern.MatchString(field) {
			return nil, fmt.Errorf("%q is not a valid namespace name", field)
		}
		if _, found := seen[field]; found {
			continue
		}
		seen[field] = struct{}{}
		namespaces = append(namespaces, field)
	}
	return namespaces, nil
}

// BuildQuery returns the KQL query reading the ContainerLogV2 rows of the cluster in the given namespaces. Empty namespaces means all namespaces.
func BuildQuery(cluster aks.ClusterIdentity, namespaces []string) (string, error) {
	if cluster.Name == "" {
		return "", fmt.Errorf("cluster name must not be empty")
	}
	query := fmt.Sprintf("ContainerLogV2\n| where %s", cluster.ResourceIDFilter())
	if len(namespaces) > 0 {
		quoted := make([]string, len(namespaces))
		for i, namespace := range namespaces {
			quoted[i] = azurecommon.QuoteKQLString(namespace)
		}
		query += fmt.Sprintf("\n| where PodNamespace in (%s)", strings.Join(quoted, ", "))
	}
	return query, nil
}

// NormalizeRow converts a ContainerLogV2 row to JSON keeping the column names.
// LogMessage is stored as a string even when the container wrote a JSON object, so that the container log parsers can read it.
func NormalizeRow(row loganalytics.Row) (data []byte, timestamp time.Time, ok bool, err error) {
	timestamp, err = azurecommon.ReadRowTimestamp(row, "TimeGenerated")
	if err != nil {
		return nil, time.Time{}, false, err
	}
	normalized := make(loganalytics.Row, len(row))
	for column, value := range row {
		normalized[column] = value
	}
	switch message := row["LogMessage"].(type) {
	case nil, string:
	default:
		encoded, err := json.Marshal(message)
		if err != nil {
			return nil, time.Time{}, false, fmt.Errorf("failed to encode LogMessage: %w", err)
		}
		normalized["LogMessage"] = string(encoded)
	}
	data, err = json.Marshal(normalized)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("failed to encode the ContainerLogV2 row: %w", err)
	}
	return data, timestamp, true, nil
}
