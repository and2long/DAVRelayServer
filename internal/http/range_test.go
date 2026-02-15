package webdavhttp

import "testing"

func TestParseSingleRange(t *testing.T) {
	tests := []struct {
		header string
		size   int64
		start  int64
		end    int64
		err    bool
	}{
		{"bytes=0-9", 100, 0, 9, false},
		{"bytes=10-", 100, 10, 99, false},
		{"bytes=-5", 100, 95, 99, false},
		{"bytes=100-101", 100, 0, 0, true},
		{"bytes=9-1", 100, 0, 0, true},
		{"bytes=", 100, 0, 0, true},
	}
	for _, tt := range tests {
		s, e, err := parseSingleRange(tt.header, tt.size)
		if tt.err && err == nil {
			t.Fatalf("expected error for %s", tt.header)
		}
		if !tt.err {
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", tt.header, err)
			}
			if s != tt.start || e != tt.end {
				t.Fatalf("range mismatch for %s: got %d-%d", tt.header, s, e)
			}
		}
	}
}
