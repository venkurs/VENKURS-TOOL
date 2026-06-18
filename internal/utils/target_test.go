package utils

import "testing"

func TestDetectTargetType(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"user@example.com", "email"},
		{"+14155552671", "phone"},
		{"example.com", "domain"},
		{"johndoe", "username"},
		{"0x742d35Cc6634C0532925a3b844Bc9e7595f0bEb0", "crypto_eth"},
		{"https://example.com/page", "url"},
	}
	for _, tt := range tests {
		if got := DetectTargetType(tt.in); got != tt.want {
			t.Errorf("DetectTargetType(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestCollectorsForTarget_email(t *testing.T) {
	cols := CollectorsForTarget("email")
	if len(cols) == 0 {
		t.Fatal("expected collectors for email")
	}
	found := false
	for _, c := range cols {
		if c == "email" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected email collector in %v", cols)
	}
}
