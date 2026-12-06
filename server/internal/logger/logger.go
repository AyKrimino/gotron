package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const (
	reset  = "\033[0m"
	blue   = "\033[34m"
	yellow = "\033[33m"
	red    = "\033[31m"
	gray   = "\033[90m"
)

type PrettyHandler struct {
	handler slog.Handler
	out     io.Writer
}

func NewPrettyHandler(out io.Writer) *PrettyHandler {
	return &PrettyHandler{
		out:     out,
		handler: slog.NewJSONHandler(io.Discard, nil),
	}
}

func (h *PrettyHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelDebug
}

func (h *PrettyHandler) Handle(ctx context.Context, r slog.Record) error {
	timestamp := r.Time.Format("2006/01/02 15:04:05.000")

	var level string
	var color string

	switch r.Level {
	case slog.LevelDebug:
		level, color = "DEBUG", gray
	case slog.LevelInfo:
		level, color = "INFO", blue
	case slog.LevelWarn:
		level, color = "WARN", yellow
	case slog.LevelError:
		level, color = "ERROR", red
	default:
		level, color = r.Level.String(), reset
	}

	frame, _ := runtime.CallersFrames([]uintptr{r.PC}).Next()
	source := fmt.Sprintf("%s:%d", filepath.Base(frame.File), frame.Line)

	var b strings.Builder

	fmt.Fprintf(
		&b,
		"%s %s %s%s%s %s",
		timestamp,
		source,
		color,
		level,
		reset,
		r.Message,
	)

	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&b, " %s=%v", a.Key, a.Value.Any())
		return true
	})

	b.WriteByte('\n')

	_, err := fmt.Fprint(h.out, b.String())
	return err
}

func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return h
}

func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	return h
}

func Setup() {
	handler := NewPrettyHandler(os.Stdout)
	slog.SetDefault(slog.New(handler))
}
