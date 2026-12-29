package app

import (
	"io"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const logDays = 14

// dailyLog appends to one file per day and removes old ones.
type dailyLog struct {
	mu   sync.Mutex
	dir  string
	day  string
	file *os.File
}

func (l *dailyLog) Write(b []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if day := time.Now().Format(time.DateOnly); day != l.day {
		f, err := os.OpenFile(filepath.Join(l.dir, day+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return 0, err
		}
		if l.file != nil {
			l.file.Close()
		}
		l.file, l.day = f, day
		l.prune()
	}
	return l.file.Write(b)
}

func (l *dailyLog) prune() {
	names, _ := filepath.Glob(filepath.Join(l.dir, "*.log")) // the pattern is fixed
	oldest := time.Now().AddDate(0, 0, -logDays).Format(time.DateOnly) + ".log"
	for _, n := range names {
		if filepath.Base(n) < oldest {
			_ = os.Remove(n)
		}
	}
}

// openLog sends slog to the daily files. The standard logger is silenced,
// because the card library writes to it and card data must never reach a file.
func openLog(home, process string) (dir string, w io.Writer, err error) {
	dir = filepath.Join(home, "log")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", nil, err
	}
	l := &dailyLog{dir: dir}
	slog.SetDefault(slog.New(slog.NewTextHandler(l, nil)).With("from", process))
	log.SetOutput(io.Discard)
	return dir, l, nil
}
