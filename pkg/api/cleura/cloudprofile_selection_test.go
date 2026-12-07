package cleura

import "testing"

func TestSelectCleuraCloudProfile(t *testing.T) {
	tests := []struct {
		name      string
		names     []string
		wantError bool
	}{
		{"single", []string{"cleuracloud"}, false},
		{"multiple", []string{"cleuracloud", "violet"}, false},
		{"reversed", []string{"violet", "cleuracloud"}, false},
		{"missing", []string{"violet"}, true},
		{"empty", nil, true},
		{"duplicate", []string{"cleuracloud", "cleuracloud"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			profiles := make([]CloudProfile, len(tt.names))
			for i, name := range tt.names {
				profiles[i].Name = name
			}
			got, err := selectCleuraCloudProfile(profiles)
			if (err != nil) != tt.wantError {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tt.wantError && (got == nil || got.Name != "cleuracloud") {
				t.Fatalf("wrong profile: %v", got)
			}
		})
	}
}
