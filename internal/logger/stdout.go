package logger

import (
	"fmt"

	"github.com/rettenwander/gorun/internal/job"
	"github.com/rettenwander/gorun/internal/runner"
)

type StdoutLogger struct{}

func NewStdout() runner.JobRunnerLogger {
	return &StdoutLogger{}
}

func (l *StdoutLogger) GetLoggerWithPrefix(workerID int, jobName string) job.Logger {
	return newJobLogger(l, workerID, jobName)
}

func (l *StdoutLogger) Log(msg string) {
	fmt.Println(msg)
}
