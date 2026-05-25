package util

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	inner *log.Logger
	debug bool
}

func NewLogger(debug bool) *Logger {
	return &Logger{
		inner: log.New(os.Stdout, "", 0),
		debug: debug,
	}
}

func (l *Logger) Info(msg string, args ...interface{}) {
	l.inner.Printf("[%s] INFO  %s", time.Now().Format("15:04:05"), fmt.Sprintf(msg, args...))
}

func (l *Logger) Error(msg string, args ...interface{}) {
	l.inner.Printf("[%s] ERROR %s", time.Now().Format("15:04:05"), fmt.Sprintf(msg, args...))
}

func (l *Logger) Debug(msg string, args ...interface{}) {
	if !l.debug {
		return
	}
	// using 24h format here, easier for grepping logs later
	l.inner.Printf("[%s] DEBUG %s", time.Now().Format("15:04:05"), fmt.Sprintf(msg, args...))
}
