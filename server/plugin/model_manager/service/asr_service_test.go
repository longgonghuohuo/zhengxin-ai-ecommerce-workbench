package service

import "testing"

func TestParseVolcengineASRKey(t *testing.T) {
	const (
		sampleAppID      = "app-id"
		sampleCredential = "credential"
		samplePair       = sampleAppID + ":" + sampleCredential
	)
	tests := []struct {
		name       string
		apiKey     string
		wantAppID  string
		wantToken  string
		wantTarget string
		wantErr    bool
	}{
		{
			name:      "current big model credentials",
			apiKey:    samplePair,
			wantAppID: sampleAppID,
			wantToken: sampleCredential,
		},
		{
			name:       "explicit v3 resource",
			apiKey:     samplePair + ":volc.bigasr.auc_turbo",
			wantAppID:  sampleAppID,
			wantToken:  sampleCredential,
			wantTarget: "volc.bigasr.auc_turbo",
		},
		{
			name:       "explicit legacy cluster",
			apiKey:     samplePair + ":volc_auc_common",
			wantAppID:  sampleAppID,
			wantToken:  sampleCredential,
			wantTarget: "volc_auc_common",
		},
		{
			name:    "missing token",
			apiKey:  sampleAppID + ":",
			wantErr: true,
		},
		{
			name:    "too many fields",
			apiKey:  samplePair + ":target:extra",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appID, token, target, err := parseVolcengineASRKey(tt.apiKey)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseVolcengineASRKey() error = %v", err)
			}
			if appID != tt.wantAppID || token != tt.wantToken || target != tt.wantTarget {
				t.Fatalf(
					"got appID=%q token=%q target=%q, want appID=%q token=%q target=%q",
					appID,
					token,
					target,
					tt.wantAppID,
					tt.wantToken,
					tt.wantTarget,
				)
			}
		})
	}
}
