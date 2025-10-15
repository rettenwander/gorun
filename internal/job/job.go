package job

import "context"

type Logger interface {
	Log(msg string)
}

type Args struct {
	ArgI1 int
	ArgI2 int
	ArgI3 int
	ArgI4 int

	ArgS1 string
	ArgS2 string
	ArgS3 string
	ArgS4 string
}

type Job interface {
	Name() string
	Run(context.Context, Args, Logger)
}
