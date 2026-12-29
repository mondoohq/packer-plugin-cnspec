// Copyright Mondoo, Inc. 2026
// SPDX-License-Identifier: BUSL-1.1

package provisioner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.mondoo.com/cnspec/policy"
)

func TestCheckScanReport(t *testing.T) {
	// the error the resolver returns when no policy applies to an asset
	noPolicy := policy.NewAssetMatchError("//assets/a", "policies", "no-matching-policy", nil, nil).Error()

	rated := func(value uint32) *policy.Report {
		return &policy.Report{Score: &policy.Score{Type: policy.ScoreType_Result, Value: value, ScoreCompletion: 100}}
	}
	unscored := &policy.Report{Score: &policy.Score{Type: policy.ScoreType_Unscored, ScoreCompletion: 100}}

	tests := []struct {
		name    string
		reports map[string]*policy.Report
		errors  map[string]string
		fails   bool
	}{
		{
			name:    "unscored asset passes",
			reports: map[string]*policy.Report{"a": unscored},
		},
		{
			name:   "no policy applies to the asset",
			errors: map[string]string{"a": noPolicy},
		},
		{
			name:   "scan error fails",
			errors: map[string]string{"a": "could not connect to asset"},
			fails:  true,
		},
		{
			name:   "scan error next to an asset without policy fails",
			errors: map[string]string{"a": noPolicy, "b": "could not connect to asset"},
			fails:  true,
		},
		{
			name:    "score below threshold fails",
			reports: map[string]*policy.Report{"a": rated(40)},
			errors:  map[string]string{"b": noPolicy},
			fails:   true,
		},
		{
			name:    "error score fails",
			reports: map[string]*policy.Report{"a": {Score: &policy.Score{Type: policy.ScoreType_Error}}},
			fails:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkScanReport(&policy.ReportCollection{Reports: tt.reports, Errors: tt.errors}, determineScoreThreshold("", 0))
			if tt.fails {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
