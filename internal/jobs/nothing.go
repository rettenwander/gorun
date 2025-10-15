package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/rettenwander/gorun/internal/job"
)

const NothingJobName = "NothingJob"

type NothingJob struct{}

func (NothingJob) Name() string {
	return NothingJobName
}

func (NothingJob) Run(ctx context.Context, args job.Args, logger job.Logger) {
	logger.Log(fmt.Sprintf("Sleep for %d", args.ArgI1))
	time.Sleep(time.Duration(args.ArgI1) * time.Second)
}
