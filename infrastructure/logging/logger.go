package logging

import (
	"context"

	log "github.com/sirupsen/logrus"
)

type Logger interface {
	Warn(ctx context.Context, msg string, args ...interface{})
	Info(ctx context.Context, msg string, args ...interface{})
	Error(ctx context.Context, msg string, args ...interface{})
	Fatal(ctx context.Context, msg string, args ...interface{})
	RouterLogs(msg string, args ...interface{})
}

func New(logtag string) Logger {
	l := log.New()
	l.SetFormatter(&log.JSONFormatter{})
	return &LogrusLogger{
		Logger: l,
		Tag:    logtag,
	}
}
