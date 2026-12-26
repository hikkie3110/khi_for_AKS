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

package aksaudit

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
)

const responseCompleteStage = "ResponseComplete"

// resourceSpecificColumns maps the columns of the AKSAudit and AKSAuditAdmin tables to the fields of the kube-apiserver audit event (audit.k8s.io/v1 Event).
var resourceSpecificColumns = []struct {
	column string
	field  string
	// jsonOnly drops values that are not JSON objects or arrays (e.g. JSON Patch), such as the placeholder string Azure stores in place of an oversized manifest.
	jsonOnly bool
}{
	{"Level", "level", false},
	{"AuditId", "auditID", false},
	{"Stage", "stage", false},
	{"RequestUri", "requestURI", false},
	{"Verb", "verb", false},
	{"User", "user", false},
	{"ImpersonatedUser", "impersonatedUser", false},
	{"SourceIps", "sourceIPs", false},
	{"UserAgent", "userAgent", false},
	{"ObjectRef", "objectRef", false},
	{"ResponseStatus", "responseStatus", false},
	{"RequestObject", "requestObject", true},
	{"ResponseObject", "responseObject", true},
	{"RequestReceivedTime", "requestReceivedTimestamp", false},
	{"StageReceivedTime", "stageTimestamp", false},
	{"Annotations", "annotations", false},
}

// NormalizeRow converts a row of AKSAudit, AKSAuditAdmin or AzureDiagnostics (kube-audit, kube-audit-admin) into a kube-apiserver audit event JSON.
// Rows not in the ResponseComplete stage are skipped with ok=false.
func NormalizeRow(row loganalytics.Row) (data []byte, timestamp time.Time, ok bool, err error) {
	if raw, found := row["log_s"]; found {
		return normalizeAzureDiagnosticsRow(row, raw)
	}
	return normalizeResourceSpecificRow(row)
}

func normalizeResourceSpecificRow(row loganalytics.Row) ([]byte, time.Time, bool, error) {
	event := map[string]any{
		"kind":       "Event",
		"apiVersion": "audit.k8s.io/v1",
	}
	for _, c := range resourceSpecificColumns {
		value, found := row[c.column]
		if !found {
			continue
		}
		decoded, err := decodeDynamic(value)
		if err != nil {
			return nil, time.Time{}, false, fmt.Errorf("failed to decode the column %s: %w", c.column, err)
		}
		if c.jsonOnly && !isJSONObjectOrArray(decoded) {
			continue
		}
		if decoded != nil {
			event[c.field] = decoded
		}
	}
	if stage, _ := event["stage"].(string); stage != responseCompleteStage {
		return nil, time.Time{}, false, nil
	}
	timestamp, err := readTimestamp(row, "StageReceivedTime", "TimeGenerated")
	if err != nil {
		return nil, time.Time{}, false, err
	}
	data, err := json.Marshal(event)
	if err != nil {
		return nil, time.Time{}, false, fmt.Errorf("failed to encode the audit event: %w", err)
	}
	return data, timestamp, true, nil
}

func normalizeAzureDiagnosticsRow(row loganalytics.Row, raw any) ([]byte, time.Time, bool, error) {
	text, isString := raw.(string)
	if !isString {
		return nil, time.Time{}, false, fmt.Errorf("log_s must be a string but was %T", raw)
	}
	var header struct {
		Stage          string `json:"stage"`
		StageTimestamp string `json:"stageTimestamp"`
	}
	if err := json.Unmarshal([]byte(text), &header); err != nil {
		return nil, time.Time{}, false, fmt.Errorf("log_s is not a valid audit event JSON (it may be truncated): %w", err)
	}
	if header.Stage != responseCompleteStage {
		return nil, time.Time{}, false, nil
	}
	if header.StageTimestamp != "" {
		timestamp, err := time.Parse(time.RFC3339Nano, header.StageTimestamp)
		if err != nil {
			return nil, time.Time{}, false, fmt.Errorf("failed to parse stageTimestamp %q: %w", header.StageTimestamp, err)
		}
		return []byte(text), timestamp, true, nil
	}
	timestamp, err := readTimestamp(row, "TimeGenerated")
	if err != nil {
		return nil, time.Time{}, false, err
	}
	return []byte(text), timestamp, true, nil
}

func isJSONObjectOrArray(value any) bool {
	switch value.(type) {
	case map[string]any, []any:
		return true
	default:
		return false
	}
}

// decodeDynamic decodes a value of a dynamic column. Log Analytics returns dynamic values as JSON encoded strings.
func decodeDynamic(value any) (any, error) {
	text, isString := value.(string)
	if !isString {
		return value, nil
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return nil, nil
	}
	if trimmed[0] != '{' && trimmed[0] != '[' {
		return text, nil
	}
	// UseNumber keeps integers in manifests exactly instead of rounding them through float64.
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil, err
	}
	if decoder.More() {
		return nil, fmt.Errorf("unexpected data after the JSON value")
	}
	return decoded, nil
}

// readTimestamp reads the first non-empty datetime column from the given columns.
func readTimestamp(row loganalytics.Row, columns ...string) (time.Time, error) {
	for _, column := range columns {
		value, found := row[column]
		if !found || value == nil {
			continue
		}
		switch v := value.(type) {
		case time.Time:
			return v, nil
		case string:
			if v == "" {
				continue
			}
			timestamp, err := time.Parse(time.RFC3339Nano, v)
			if err != nil {
				return time.Time{}, fmt.Errorf("failed to parse the column %s %q: %w", column, v, err)
			}
			return timestamp, nil
		default:
			return time.Time{}, fmt.Errorf("the column %s has an unsupported type %T", column, value)
		}
	}
	return time.Time{}, fmt.Errorf("none of the columns %v has a timestamp", columns)
}
