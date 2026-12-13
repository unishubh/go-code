package logging

import (
	"bytes"
	"context"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestLogrusLogger_NilContextAndFormatting(t *testing.T) {
	var buf bytes.Buffer
	l := log.New()
	l.SetOutput(&buf)
	l.SetFormatter(&log.JSONFormatter{})

	logger := &LogrusLogger{Logger: l, Tag: "test-tag"}
	// Should not panic on nil context
	logger.Info(nil, "server ready")
	logger.Info(nil, "%s ready", "100%")
	logger.Warn(context.WithValue(context.Background(), ContextKey, "req-123"), "warn %s", "msg")

	out := buf.String()
	if !strings.Contains(out, "server ready") || !strings.Contains(out, "100% ready") {
		t.Fatalf("expected info messages in output, got: %s", out)
	}
	if !strings.Contains(out, "req-123") || !strings.Contains(out, "test-tag") {
		t.Fatalf("expected context value and tag in output, got: %s", out)
	}
}
