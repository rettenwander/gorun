package runner

import (
	"context"
	"fmt"
	"sync"

	"github.com/rettenwander/gorun/internal/job"
)

type JobRunnerLogger interface {
	GetLoggerWithPrefix(workerID int, jobName string) job.Logger
}

type JobInstance struct {
	job.Job
	args job.Args
}

type JobRunner struct {
	poolSize  int
	isStopped bool
	currentID uint64

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	jobQueue chan JobInstance
	jobs     map[string]job.Job

	logger JobRunnerLogger
}

func New(ctx context.Context, poolSize int, logger JobRunnerLogger) *JobRunner {
	ctx, cancel := context.WithCancel(ctx)

	return &JobRunner{
		poolSize:  poolSize,
		jobs:      make(map[string]job.Job),
		jobQueue:  make(chan JobInstance, 10),
		ctx:       ctx,
		cancel:    cancel,
		isStopped: false,
		logger:    logger,
	}
}

func (r *JobRunner) Register(job job.Job) {
	r.jobs[job.Name()] = job
}

func (r *JobRunner) Queue(name string, args job.Args) error {
	job, ok := r.jobs[name]
	if !ok {
		return fmt.Errorf("No job found: %s", job.Name())
	}

	instance := JobInstance{
		args: args,
		Job:  job,
	}

	select {
	case <-r.ctx.Done():
		return fmt.Errorf("Runner is stopped - no jobs are queued")
	default:
		r.jobQueue <- instance
	}

	return nil
}

func (r *JobRunner) worker(ctx context.Context, id int, jobs <-chan JobInstance) {
	for {
		select {
		case <-ctx.Done():
			r.wg.Done()
			return
		default:
		}

		select {
		case <-ctx.Done():
			r.wg.Done()
			return
		case job, ok := <-jobs:
			if !ok {
				r.wg.Done()
				return
			}

			logger := r.logger.GetLoggerWithPrefix(id, job.Name())

			logger.Log("Start")
			job.Run(ctx, job.args, logger)
			logger.Log("Done")
		}
	}
}

func (r *JobRunner) createWokerPool() {
	r.wg.Add(r.poolSize)

	for id := range r.poolSize {
		go r.worker(r.ctx, id, r.jobQueue)
	}
}

func (r *JobRunner) Stop() {
	r.cancel()
	close(r.jobQueue)

	r.wg.Wait()
}

func (r *JobRunner) Start() error {
	if r.isStopped {
		return fmt.Errorf("Job Runner is stoped and cant be started")
	}

	r.createWokerPool()

	r.wg.Wait()
	return nil
}
