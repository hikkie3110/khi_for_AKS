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

package aksauditfile_impl

import (
	"testing"

	"github.com/GoogleCloudPlatform/khi/pkg/server/upload"
)

func TestExportedAuditLogFileVerifier(t *testing.T) {
	testCases := []struct {
		desc    string
		input   string
		wantErr bool
	}{
		{
			desc: "multi-line records format",
			input: `{"records": [
  {"time": "2026-01-10T03:00:00Z", "category": "kube-audit", "properties": {"log": "{\"stage\":\"ResponseComplete\"}"}}
]}`,
		},
		{desc: "broken JSON", input: `{"records": [`, wantErr: true},
		{desc: "no audit event", input: `{"category":"kube-apiserver","properties":{"log":"I0110 started"}}`, wantErr: true},
		{
			desc: "multiple clusters",
			input: `{"resourceId":"/x/managedclusters/a","time":"2026-01-10T03:00:00Z","category":"kube-audit","properties":{"log":"{\"stage\":\"ResponseComplete\"}"}}
{"resourceId":"/x/managedclusters/b","time":"2026-01-10T03:00:00Z","category":"kube-audit","properties":{"log":"{\"stage\":\"ResponseComplete\"}"}}`,
			wantErr: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.desc, func(t *testing.T) {
			err := (&exportedAuditLogFileVerifier{}).Verify(&mockUploadStoreProvider{data: tc.input}, &upload.DirectUploadToken{ID: "token-1"})
			if (err != nil) != tc.wantErr {
				t.Errorf("Verify() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
