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

package aksnode

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
	"github.com/GoogleCloudPlatform/khi/pkg/common/structured"
	"github.com/GoogleCloudPlatform/khi/pkg/core/inspection/logutil"
	pb "github.com/GoogleCloudPlatform/khi/pkg/generated/khifile/v6"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/azurecommon"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/azure/cluster/aks"
	"github.com/GoogleCloudPlatform/khi/pkg/task/inspection/inspectioncore"
)

var (
	pathComputer      = structured.CompileFieldPath("Computer")
	pathHostName      = structured.CompileFieldPath("HostName")
	pathProcessName   = structured.CompileFieldPath("ProcessName")
	pathSeverityLevel = structured.CompileFieldPath("SeverityLevel")
	pathSyslogMessage = structured.CompileFieldPath("SyslogMessage")
)

// syslogMessageParser parses the messages of node components such as kubelet (klog) and containerd (logfmt).
var syslogMessageParser = logutil.NewSelectorLogParser[struct{}](
	logutil.NewMultiTextLogParser(
		logutil.NewKLogTextParser(),
		logutil.NewLogfmtTextParser(),
		&logutil.FallbackRawTextLogParser{},
	),
)

// syslogSeverities maps the SeverityLevel values of Syslog to severities.
var syslogSeverities = map[string]*pb.Severity{
	"emerg":   inspectioncore.SeverityFatal,
	"alert":   inspectioncore.SeverityFatal,
	"crit":    inspectioncore.SeverityFatal,
	"err":     inspectioncore.SeverityError,
	"error":   inspectioncore.SeverityError,
	"warning": inspectioncore.SeverityWarning,
	"warn":    inspectioncore.SeverityWarning,
	"notice":  inspectioncore.SeverityInfo,
	"info":    inspectioncore.SeverityInfo,
	"debug":   inspectioncore.SeverityInfo,
}

// SyslogFieldSet holds the fields of a Syslog row used to build timelines.
type SyslogFieldSet struct {
	// NodeName is the name of the node, read from Computer or HostName.
	NodeName string
	// ProcessName is the name of the process that wrote the log (e.g. "kubelet").
	ProcessName string
	// Message is the raw log message.
	Message string
	// Severity is the severity read from the SeverityLevel column, or nil when it is unknown.
	Severity *pb.Severity
	// ParsedMessage holds the structured parse result of Message.
	ParsedMessage *logutil.ParseStructuredLogResult
}

// GroupKey returns the key grouping logs by node and process.
func (f SyslogFieldSet) GroupKey() string {
	return fmt.Sprintf("%s/%s", f.NodeName, f.ProcessName)
}

// ExtractSyslog extracts SyslogFieldSet from a normalized Syslog row.
func ExtractSyslog(reader *structured.NodeReader) (SyslogFieldSet, error) {
	if mock, ok := structured.GetMock[SyslogFieldSet](reader); ok {
		return mock, nil
	}
	nodeName := reader.ReadStringOrDefault(pathComputer, "")
	if nodeName == "" {
		nodeName = reader.ReadStringOrDefault(pathHostName, "unknown")
	}
	result := SyslogFieldSet{
		NodeName:    nodeName,
		ProcessName: reader.ReadStringOrDefault(pathProcessName, ""),
		Message:     reader.ReadStringOrDefault(pathSyslogMessage, ""),
		Severity:    syslogSeverities[strings.ToLower(reader.ReadStringOrDefault(pathSeverityLevel, ""))],
	}
	result.ParsedMessage = syslogMessageParser.TryParse(struct{}{}, result.Message)
	return result, nil
}

// BuildQuery returns the KQL query reading the Syslog rows of the nodes of the cluster written in [start, end).
// The rows are filtered by EventTime, the timestamp used on timelines, because TimeGenerated is the later collection time.
func BuildQuery(cluster aks.ClusterIdentity, start, end time.Time) (string, error) {
	if cluster.Name == "" {
		return "", fmt.Errorf("cluster name must not be empty")
	}
	return fmt.Sprintf(
		"Syslog\n| where %s\n| extend KHITimestamp = coalesce(EventTime, TimeGenerated)\n| where KHITimestamp >= %s and KHITimestamp < %s\n| project-away KHITimestamp",
		cluster.ResourceIDFilter(), azurecommon.KQLDateTime(start), azurecommon.KQLDateTime(end),
	), nil
}

// NormalizeRow converts a Syslog row to JSON keeping the column names.
// The timestamp is EventTime, the time the log was written on the node, falling back to TimeGenerated.
func NormalizeRow(row loganalytics.Row) (data []byte, timestamp time.Time, ok bool, err error) {
	timestamp, err = azurecommon.ReadRowTimestamp(row, "EventTime", "TimeGenerated")
	if err != nil {
		return nil, time.Time{}, false, err
	}
	data, err = json.Marshal(row)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("failed to encode the Syslog row: %w", err)
	}
	return data, timestamp, true, nil
}
