package outbound

import (
	"context"
	"io"
	"log/slog"
	"time"
)

type RequestLog struct {
	logger  *slog.Logger
	version string
}

func NewRequestLog(writer io.Writer, version string) RequestLog {
	return RequestLog{logger: slog.New(slog.NewJSONHandler(writer, nil)), version: version}
}

func (log RequestLog) Completed(status int, duration time.Duration, writeFailed bool) {
	level := slog.LevelInfo
	if status >= 500 || writeFailed {
		level = slog.LevelError
	}
	log.logger.Log(context.Background(), level, "request_completed", "status", status,
		"duration_ms", duration.Milliseconds(), "write_failed", writeFailed, "version", log.version)
}
