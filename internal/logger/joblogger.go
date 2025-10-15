package logger

import (
	"fmt"

	"github.com/rettenwander/gorun/internal/job"
)

type logger interface {
	Log(msg string)
}

type jobLogger struct {
	workerID int
	jobName  string
	parent   logger
}

func newJobLogger(p logger, id int, name string) job.Logger {
	return &jobLogger{parent: p, workerID: id, jobName: name}
}

func (l *jobLogger) Log(msg string) {
	l.parent.Log(fmt.Sprintf("Worker: %d (%s) - %s", l.workerID, l.jobName, msg))
}
