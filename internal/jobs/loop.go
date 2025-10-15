package jobs

import (
	"context"
	"fmt"
	"time"

	"github.com/rettenwander/gorun/internal/job"
)

const LoopJobName = "LoopJob"

type LoopJob struct{}

func (LoopJob) Name() string {
	return LoopJobName
}

func (LoopJob) Run(ctx context.Context, args job.Args, logger job.Logger) {
	for i := range args.ArgI1 {
		logger.Log(fmt.Sprintf("Loop: %d - %s", i, args.ArgS1))
		time.Sleep(time.Duration(args.ArgI2) * time.Second)
	}
}
