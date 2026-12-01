package httputil

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCursorRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Microsecond)
	id := uuid.New()

	token := EncodeCursor(now, id)
	gotTS, gotID, err := DecodeCursor(token)
	if err != nil {
		t.Fatalf("DecodeCursor failed: %v", err)
	}
	if !gotTS.Equal(now) {
		t.Errorf("timestamp mismatch: got %v, want %v", gotTS, now)
	}
	if gotID != id {
		t.Errorf("uuid mismatch: got %v, want %v", gotID, id)
	}

	if _, _, err := DecodeCursor("not-valid-base64!!!"); err == nil {
		t.Errorf("expected error for malformed cursor")
	}
}
