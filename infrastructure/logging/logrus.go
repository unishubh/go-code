package logging

import (
	"context"
	"fmt"
	"runtime"
	"strconv"

	log "github.com/sirupsen/logrus"
)

// ContextKey is the context key used to attach request/trace metadata to logs.
const ContextKey = "key"

type LogrusLogger struct {
	Logger *log.Logger
	Tag    string
}

func (l *LogrusLogger) entry(ctx context.Context) *log.Entry {
	_, file, line, _ := runtime.Caller(2)
	var ctxVal interface{}
	if ctx != nil {
		ctxVal = ctx.Value(ContextKey)
	}
	return l.Logger.
		WithField("tag", l.Tag).
		WithField("context", ctxVal).
		WithField("_src", file+":"+strconv.Itoa(line))
}

func formatMsg(msg string, args ...interface{}) string {
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

func (l *LogrusLogger) Info(ctx context.Context, msg string, args ...interface{}) {
	l.entry(ctx).Info(formatMsg(msg, args...))
}

func (l *LogrusLogger) Warn(ctx context.Context, msg string, args ...interface{}) {
	l.entry(ctx).Warn(formatMsg(msg, args...))
}

func (l *LogrusLogger) Error(ctx context.Context, msg string, args ...interface{}) {
	l.entry(ctx).Error(formatMsg(msg, args...))
}

func (l *LogrusLogger) Fatal(ctx context.Context, msg string, args ...interface{}) {
	l.entry(ctx).Fatal(formatMsg(msg, args...))
}

func (l *LogrusLogger) RouterLogs(msg string, args ...interface{}) {
	l.Logger.Info(formatMsg(msg, args...))
}
