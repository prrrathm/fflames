package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
)

const (
	Reset   = "\033[0m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	Gray    = "\033[37m"
	Orange  = "\033[38;5;208m"
)

type ColorHandler struct {
	handler slog.Handler
	w       io.Writer
}

func NewColorHandler(w io.Writer, opts *slog.HandlerOptions) *ColorHandler {
	if opts == nil {
		opts = &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}
	}
	return &ColorHandler{
		handler: slog.NewTextHandler(w, opts),
		w:       w,
	}
}

func (h *ColorHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.handler.Enabled(ctx, level)
}

func (h *ColorHandler) Handle(ctx context.Context, r slog.Record) error {
	level := r.Level.String()
	color := ""

	switch r.Level {
	case slog.LevelError:
		color = Red
	case slog.LevelWarn:
		color = Yellow
	case slog.LevelInfo:
		color = Green
	case slog.LevelDebug:
		color = Cyan
	}

	// Check if this is a route log (has "method" and "path" attributes)
	isRouteLog := false
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "method" || a.Key == "path" {
			isRouteLog = true
			return false
		}
		return true
	})

	if isRouteLog {
		color = Cyan
	}

	// Format the log with colors
	timeStr := r.Time.Format("2006-01-02 15:04:05")
	msg := r.Message

	// Build attributes string
	var attrs string
	r.Attrs(func(a slog.Attr) bool {
		if attrs != "" {
			attrs += " "
		}
		attrs += fmt.Sprintf("%s=%v", a.Key, a.Value)
		return true
	})

	if attrs != "" {
		fmt.Fprintf(h.w, "%s%s %s %s %s%s\n", color, timeStr, level, msg, attrs, Reset)
	} else {
		fmt.Fprintf(h.w, "%s%s %s %s%s\n", color, timeStr, level, msg, Reset)
	}

	return nil
}

func (h *ColorHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ColorHandler{
		handler: h.handler.WithAttrs(attrs),
		w:       h.w,
	}
}

func (h *ColorHandler) WithGroup(name string) slog.Handler {
	return &ColorHandler{
		handler: h.handler.WithGroup(name),
		w:       h.w,
	}
}

var Logger *slog.Logger

func Initialize() {
	handler := NewColorHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	Logger = slog.New(handler)
	slog.SetDefault(Logger)
}

// Info logs an info message with optional key-value pairs
func Info(msg string, args ...any) {
	Logger.Info(msg, args...)
}

// Error logs an error message with optional key-value pairs
func Error(msg string, args ...any) {
	Logger.Error(msg, args...)
}

// Warn logs a warning message with optional key-value pairs
func Warn(msg string, args ...any) {
	Logger.Warn(msg, args...)
}

// Debug logs a debug message with optional key-value pairs
func Debug(msg string, args ...any) {
	Logger.Debug(msg, args...)
}

// Banner logs a message in orange color without timestamp or level (for ASCII art banners)
func Banner(msg string) {
	fmt.Fprintf(os.Stdout, "%s%s%s\n", Orange, msg, Reset)
}
