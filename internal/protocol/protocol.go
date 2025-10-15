package protocol

import "github.com/rettenwander/gorun/internal/job"

type JobToQueue struct {
	Name string
	Args job.Args
}
