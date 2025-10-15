package main

import (
	"context"
	"fmt"
	"net"
	"net/rpc"
	"os"
	"os/signal"

	"github.com/rettenwander/gorun/internal/jobs"
	"github.com/rettenwander/gorun/internal/logger"
	"github.com/rettenwander/gorun/internal/protocol"
	"github.com/rettenwander/gorun/internal/runner"
)

type Jobs struct {
	runner *runner.JobRunner
}

func (j *Jobs) Queue(toQueue *protocol.JobToQueue, rep *int) error {
	j.runner.Queue(toQueue.Name, toQueue.Args)
	*rep = 1

	return nil
}

func main() {
	ctx, _ := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill)

	logger := logger.NewStdout()
	runner := runner.New(ctx, 20, logger)

	runner.Register(jobs.NothingJob{})
	runner.Register(jobs.LoopJob{})

	jobs := &Jobs{runner: runner}

	rpc.Register(jobs)

	socketPath := "/tmp/rpc.sock"
	os.Remove(socketPath)

	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		fmt.Println("Listen error:", err)
		return
	}
	defer listener.Close()
	defer runner.Stop()

	go func() {
		runner.Start()
	}()

	fmt.Println("Server listening on", socketPath)
	go func() {
		rpc.Accept(listener)
	}()

	<-ctx.Done()
	listener.Close()
}
