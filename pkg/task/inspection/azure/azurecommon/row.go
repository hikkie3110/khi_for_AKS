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
	"fmt"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
)

// ReadRowTimestamp reads the first non-empty datetime column of the row from the given columns.
func ReadRowTimestamp(row loganalytics.Row, columns ...string) (time.Time, error) {
	for _, column := range columns {
		value, found := row[column]
		if !found || value == nil {
			continue
		}
		switch v := value.(type) {
		case time.Time:
			if v.IsZero() {
				continue
			}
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
