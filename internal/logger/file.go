package logger

import (
	"os"

	"github.com/rettenwander/gorun/internal/job"
	"github.com/rettenwander/gorun/internal/runner"
)

type FileLogger struct {
	file *os.File

	stream chan string
}

func NewFile(file *os.File) runner.JobRunnerLogger {
	stream := make(chan string, 100)

	go func() {
		for msg := range stream {
			if file == nil {
				close(stream)
				return
			}

			_, err := file.WriteString(msg + "\n")
			if err != nil {
				close(stream)
				return
			}
		}
	}()

	return &FileLogger{
		file:   file,
		stream: stream,
	}
}

func (l *FileLogger) GetLoggerWithPrefix(workerID int, jobName string) job.Logger {
	return newJobLogger(l, workerID, jobName)
}

func (l *FileLogger) Log(msg string) {
	l.stream <- msg
}
