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
	"testing"
	"time"

	"github.com/GoogleCloudPlatform/khi/pkg/api/azure/loganalytics"
)

func TestReadRowTimestamp(t *testing.T) {
	want := time.Date(2026, 1, 10, 3, 0, 0, 500000000, time.UTC)
	testCases := []struct {
		desc    string
		row     loganalytics.Row
		want    time.Time
		wantErr bool
	}{
		{desc: "string column", row: loganalytics.Row{"A": "2026-01-10T03:00:00.5Z"}, want: want},
		{desc: "time column", row: loganalytics.Row{"A": want}, want: want},
		{desc: "falls back to the next column", row: loganalytics.Row{"A": "", "B": "2026-01-10T03:00:00.5Z"}, want: want},
		{desc: "falls back on nil and zero time", row: loganalytics.Row{"A": time.Time{}, "B": want}, want: want},
		{desc: "missing columns", row: loganalytics.Row{}, wantErr: true},
		{desc: "invalid string", row: loganalytics.Row{"A": "yesterday"}, wantErr: true},
		{desc: "unsupported type", row: loganalytics.Row{"A": 1}, wantErr: true},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			got, err := ReadRowTimestamp(tc.row, "A", "B")
			if (err != nil) != tc.wantErr {
				t.Fatalf("ReadRowTimestamp() error = %v, wantErr %v", err, tc.wantErr)
			}
			if !got.Equal(tc.want) {
				t.Errorf("ReadRowTimestamp() = %v, want %v", got, tc.want)
			}
		})
	}
}
