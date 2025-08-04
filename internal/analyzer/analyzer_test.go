package analyzer

import (
	"strings"
	"testing"
)

func TestParseLog(t *testing.T) {
	input := "INFO boot\nWARN disk\nERROR fail\n"
	stats, err := ParseLog(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.TotalLines != 3 {
		t.Fatalf("expected 3 lines, got %d", stats.TotalLines)
	}
	if stats.Errors != 1 {
		t.Fatalf("expected 1 error, got %d", stats.Errors)
	}
	if stats.Warnings != 1 {
		t.Fatalf("expected 1 warning, got %d", stats.Warnings)
	}
}
