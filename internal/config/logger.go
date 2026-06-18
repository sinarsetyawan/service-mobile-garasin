package config

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	logDir        = "logs"
	logPrefix     = "app-"
	logSuffix     = ".log"
	logDateLayout = "2006-01-02"
	logRetainDays = 14
)

// dailyWriter writes to logs/app-<YYYY-MM-DD>.log and rotates to a new file when
// the day changes. It is safe for concurrent use. Pure stdlib, no dependencies.
type dailyWriter struct {
	mu     sync.Mutex
	dir    string
	cur    *os.File
	curDay string
}

func newDailyWriter(dir string) *dailyWriter {
	return &dailyWriter{dir: dir}
}

func (w *dailyWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	day := time.Now().Format(logDateLayout)
	if w.cur == nil || day != w.curDay {
		if w.cur != nil {
			_ = w.cur.Close()
		}
		path := filepath.Join(w.dir, logPrefix+day+logSuffix)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return 0, err
		}
		w.cur = f
		w.curDay = day
		// On each rollover (and first open) prune old files.
		go cleanupOldLogs(w.dir)
	}
	return w.cur.Write(p)
}

// cleanupOldLogs removes app-*.log files older than logRetainDays based on the
// date encoded in the filename.
func cleanupOldLogs(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().AddDate(0, 0, -logRetainDays)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, logPrefix) || !strings.HasSuffix(name, logSuffix) {
			continue
		}
		dateStr := strings.TrimSuffix(strings.TrimPrefix(name, logPrefix), logSuffix)
		day, err := time.Parse(logDateLayout, dateStr)
		if err != nil {
			continue
		}
		if day.Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, name))
		}
	}
}

// InitLogger configures slog to write structured JSON to both stdout and a
// daily-rotating log file under ./logs, and prunes files older than 14 days.
func InitLogger() {
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		slog.Error("gagal membuat folder log", "dir", logDir, "error", err)
	}
	cleanupOldLogs(logDir)

	out := io.MultiWriter(os.Stdout, newDailyWriter(logDir))
	handler := slog.NewJSONHandler(out, &slog.HandlerOptions{Level: slog.LevelInfo})
	slog.SetDefault(slog.New(handler))
}
