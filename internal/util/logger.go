package util

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	*log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) Info(msg string, args ...interface{}) {
	l.Printf("[%s] INFO  %s", time.Now().Format("15:04:05"), fmt.Sprintf(msg, args...))
}

func (l *Logger) Error(msg string, args ...interface{}) {
	l.Printf("[%s] ERROR %s", time.Now().Format("15:04:05"), fmt.Sprintf(msg, args...))
}
