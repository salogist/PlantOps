package workorder

import (
	"testing"
	"time"
)

func TestWorkOrderStatusTransitions(t *testing.T) {
	validTransitions := [][2]string{
		{"open", "in_progress"},
		{"open", "on_hold"},
		{"open", "cancelled"},
		{"in_progress", "on_hold"},
		{"in_progress", "completed"},
		{"in_progress", "cancelled"},
		{"on_hold", "in_progress"},
		{"on_hold", "cancelled"},
	}

	for _, tr := range validTransitions {
		if !IsValidStatusTransition(tr[0], tr[1]) {
			t.Errorf("expected transition from %s to %s to be valid", tr[0], tr[1])
		}
	}

	invalidTransitions := [][2]string{
		{"open", "completed"}, // Cannot jump directly from open to completed without in_progress
		{"completed", "open"},
		{"completed", "in_progress"},
		{"completed", "cancelled"},
		{"cancelled", "open"},
		{"cancelled", "in_progress"},
		{"on_hold", "completed"},
	}

	for _, tr := range invalidTransitions {
		if IsValidStatusTransition(tr[0], tr[1]) {
			t.Errorf("expected transition from %s to %s to be invalid", tr[0], tr[1])
		}
	}
}

func TestCalculateNextDue(t *testing.T) {
	base := time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

	// Daily (3 days)
	d := CalculateNextDue(base, "daily", 3)
	expectedD := time.Date(2026, 1, 18, 10, 0, 0, 0, time.UTC)
	if !d.Equal(expectedD) {
		t.Errorf("expected daily %v, got %v", expectedD, d)
	}

	// Weekly (2 weeks)
	w := CalculateNextDue(base, "weekly", 2)
	expectedW := time.Date(2026, 1, 29, 10, 0, 0, 0, time.UTC)
	if !w.Equal(expectedW) {
		t.Errorf("expected weekly %v, got %v", expectedW, w)
	}

	// Monthly (1 month across month boundary)
	m := CalculateNextDue(base, "monthly", 1)
	expectedM := time.Date(2026, 2, 15, 10, 0, 0, 0, time.UTC)
	if !m.Equal(expectedM) {
		t.Errorf("expected monthly %v, got %v", expectedM, m)
	}
}
