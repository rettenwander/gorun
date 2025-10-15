package runner_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rettenwander/gorun/internal/job"
	"github.com/rettenwander/gorun/internal/runner"
)

type LogCouterJob struct {
	DoneCounter int64
}

func (LogCouterJob) Name() string {
	return "Test"
}

func (j *LogCouterJob) Run(ctx context.Context, args job.Args, logger job.Logger) {
	for range 10 {
		time.Sleep(100 * time.Millisecond)
	}

	atomic.AddInt64(&j.DoneCounter, 1)
}

func CreateJob() *LogCouterJob {
	return &LogCouterJob{DoneCounter: 0}
}

type JobLogger struct {
	name   string
	worker int
}

func (l *JobLogger) Log(msg string) {
	//fmt.Printf("Worker: %d (%s) - %s\n", l.worker, l.name, msg)
}

type Logger struct{}

func (l *Logger) GetLoggerWithPrefix(workerID int, jobName string) job.Logger {
	return &JobLogger{worker: workerID, name: jobName}
}

func TestMoreJobsThanWoker(t *testing.T) {
	ctx := context.Background()
	logger := &Logger{}
	runner := runner.New(ctx, 1, logger)

	testJob := CreateJob()
	runner.Register(testJob)

	go func() {
		runner.Start()
	}()

	runner.Queue(testJob.Name(), job.Args{})
	runner.Queue(testJob.Name(), job.Args{})
	runner.Queue(testJob.Name(), job.Args{})
	runner.Queue(testJob.Name(), job.Args{})

	time.Sleep(5 * time.Second)
	runner.Stop()

	if testJob.DoneCounter != 4 {
		t.Fatalf("More then 4 job has run (%d)", testJob.DoneCounter)
	}
}

func TestMoreWorkersThanJobs(t *testing.T) {
	ctx := context.Background()
	logger := &Logger{}
	runner := runner.New(ctx, 10, logger)

	testJob := CreateJob()
	runner.Register(testJob)

	go func() {
		runner.Start()
	}()

	runner.Queue(testJob.Name(), job.Args{})
	runner.Queue(testJob.Name(), job.Args{})
	runner.Queue(testJob.Name(), job.Args{})
	runner.Queue(testJob.Name(), job.Args{})

	time.Sleep(1 * time.Second)
	runner.Stop()

	if testJob.DoneCounter != 4 {
		t.Fatalf("More then 4 job has run (%d)", testJob.DoneCounter)
	}
}

func TestCancelRunner(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	logger := &Logger{}
	runner := runner.New(ctx, 10, logger)

	testJob := CreateJob()

	runner.Register(testJob)

	go func() {
		runner.Start()
	}()

	stop := make(chan int)
	go func() {
		for i := range 5 {
			runner.Queue("Test", job.Args{})

			if i == 3 {
				time.Sleep(10 * time.Millisecond)
				stop <- 1
			}
			time.Sleep(1 * time.Second)
		}
	}()

	<-stop
	cancel()

	if testJob.DoneCounter != 3 {
		t.Fatalf("More then 3 job has run (%d)", testJob.DoneCounter)
	}
}
