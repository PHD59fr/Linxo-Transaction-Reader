package browser

import (
	"context"
	"testing"
	"time"
)

func TestNew_MissingBinaryReturnsError(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	sess, err := New(ctx, true, "/nonexistent/chromium")
	if err == nil {
		sess.Close()
		t.Fatal("expected an error for a missing browser binary")
	}
}
