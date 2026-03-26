package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type Logger struct {
	file *os.File
}

func NewLogger(localPath string) (*Logger, error) {
	if err := os.MkdirAll(localPath, 0755); err != nil {
		return nil, fmt.Errorf("cannot create log directory: %w", err)
	}

	logPath := filepath.Join(localPath, "go-backup.log")
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("cannot open log file %s: %w", logPath, err)
	}

	return &Logger{file: f}, nil
}

func (l *Logger) Close() {
	l.file.Close()
}

func (l *Logger) log(level, msg string) {
	ts := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("%s [%s] %s\n", ts, level, msg)
	fmt.Print(line)
	l.file.WriteString(line)
}

func (l *Logger) Info(msg string, args ...any) {
	l.log("INFO", fmt.Sprintf(msg, args...))
}

func (l *Logger) Error(msg string, args ...any) {
	l.log("ERROR", fmt.Sprintf(msg, args...))
}
