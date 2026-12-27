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

package aksauditfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

const responseCompleteStage = "ResponseComplete"

// ExportedAuditLog is a kube-apiserver audit event read from an exported file.
type ExportedAuditLog struct {
	// Data is the audit.k8s.io/v1 Event JSON.
	Data []byte
	// Timestamp is the stageTimestamp of the event, or the time of the diagnostic log record when stageTimestamp is missing.
	Timestamp time.Time
}

// ParseResult is the result of ParseExportedAuditLogs.
type ParseResult struct {
	// Logs are the audit events in the ResponseComplete stage in the order of the file.
	Logs []ExportedAuditLog
	// SkippedRecords is the number of records ignored because they are not kube-audit records or their audit events are malformed, e.g. truncated.
	SkippedRecords int
	// ResourceIDs are the distinct resource IDs of the records in lower case.
	ResourceIDs []string
}

// diagnosticRecord holds the fields of a diagnostic log record or of a raw audit event.
type diagnosticRecord struct {
	Records        []json.RawMessage `json:"records"`
	Time           string            `json:"time"`
	Category       string            `json:"category"`
	ResourceID     string            `json:"resourceId"`
	Properties     json.RawMessage   `json:"properties"`
	Stage          string            `json:"stage"`
	StageTimestamp string            `json:"stageTimestamp"`
}

// ParseExportedAuditLogs reads audit events from the content of files exported by an AKS diagnostic setting to a storage account.
// The content can be a sequence of JSON values, each of which is one of the following:
//   - A diagnostic log record whose properties.log is an audit event JSON string (the JSON Lines format of PT1H.json blobs).
//   - An object with a records array of diagnostic log records (the format of blobs created before November 2018).
//   - A raw kube-apiserver audit event.
//
// Audit events not in the ResponseComplete stage are dropped.
func ParseExportedAuditLogs(data []byte) (*ParseResult, error) {
	result := &ParseResult{}
	decoder := json.NewDecoder(bytes.NewReader(data))
	for index := 0; ; index++ {
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			if errors.Is(err, io.EOF) {
				return result, nil
			}
			return nil, fmt.Errorf("failed to read the JSON value #%d: %w", index, err)
		}
		var header diagnosticRecord
		if err := json.Unmarshal(value, &header); err != nil {
			result.SkippedRecords++
			continue
		}
		if header.Records == nil {
			result.addRecord(value, &header)
			continue
		}
		for _, record := range header.Records {
			var recordHeader diagnosticRecord
			if err := json.Unmarshal(record, &recordHeader); err != nil {
				result.SkippedRecords++
				continue
			}
			result.addRecord(record, &recordHeader)
		}
	}
}

func (r *ParseResult) addRecord(record json.RawMessage, header *diagnosticRecord) {
	log, ok, err := readAuditEvent(record, header)
	if err != nil {
		r.SkippedRecords++
		return
	}
	if !ok {
		return
	}
	r.Logs = append(r.Logs, log)
	if resourceID := strings.ToLower(header.ResourceID); resourceID != "" && !slices.Contains(r.ResourceIDs, resourceID) {
		r.ResourceIDs = append(r.ResourceIDs, resourceID)
	}
}

// VerifySingleCluster returns an error when the records come from more than one cluster.
// KHI does not distinguish clusters in the uploaded file, so resources with the same name in different clusters would be merged.
func (r *ParseResult) VerifySingleCluster() error {
	if len(r.ResourceIDs) > 1 {
		return fmt.Errorf("the file contains the logs of multiple clusters %v; upload the logs of one cluster", r.ResourceIDs)
	}
	return nil
}

// readAuditEvent returns the audit event of a record. ok is false when the event is not in the ResponseComplete stage.
func readAuditEvent(record json.RawMessage, header *diagnosticRecord) (log ExportedAuditLog, ok bool, err error) {
	event := []byte(record)
	if header.Stage == "" {
		if header.Category != "" && !strings.HasPrefix(strings.ToLower(header.Category), "kube-audit") {
			return ExportedAuditLog{}, false, fmt.Errorf("the category %q is not an audit log category", header.Category)
		}
		var properties struct {
			Log string `json:"log"`
		}
		if err := json.Unmarshal(header.Properties, &properties); err != nil || properties.Log == "" {
			return ExportedAuditLog{}, false, fmt.Errorf("the record has no audit event in properties.log")
		}
		event = []byte(properties.Log)
		header = &diagnosticRecord{Time: header.Time}
		if err := json.Unmarshal(event, header); err != nil {
			return ExportedAuditLog{}, false, fmt.Errorf("properties.log is not a valid audit event JSON (it may be truncated): %w", err)
		}
	}
	if header.Stage != responseCompleteStage {
		return ExportedAuditLog{}, false, nil
	}
	timestampText := header.StageTimestamp
	if timestampText == "" {
		timestampText = header.Time
	}
	timestamp, err := time.Parse(time.RFC3339Nano, timestampText)
	if err != nil {
		return ExportedAuditLog{}, false, fmt.Errorf("failed to parse the timestamp %q: %w", timestampText, err)
	}
	return ExportedAuditLog{Data: event, Timestamp: timestamp}, true, nil
}
