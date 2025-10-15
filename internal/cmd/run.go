package cmd

import (
	"net/rpc"

	"github.com/rettenwander/gorun/internal/job"
	"github.com/rettenwander/gorun/internal/protocol"
	"github.com/spf13/cobra"
)

var (
	i1, i2, i3, i4 int
	s1, s2, s3, s4 string

	clinet *rpc.Client
)

var runJobCmd = &cobra.Command{
	Use:   "run [jobName]",
	Short: "Run a job with parameters",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		params := protocol.JobToQueue{
			Name: args[0],
			Args: job.Args{
				ArgI1: i1,
				ArgI2: i2,
				ArgI3: i3,
				ArgI4: i4,

				ArgS1: s1,
				ArgS2: s2,
				ArgS3: s3,
				ArgS4: s4,
			},
		}

		var ret *int
		clinet.Call("Jobs.Queue", params, ret)
	},
}

func addRunCMD(cmd *CMD) {
	clinet = cmd.client

	runJobCmd.Flags().IntVar(&i1, "i1", 0, "Integer argument 1")
	runJobCmd.Flags().IntVar(&i2, "i2", 0, "Integer argument 2")
	runJobCmd.Flags().IntVar(&i3, "i3", 0, "Integer argument 3")
	runJobCmd.Flags().IntVar(&i4, "i4", 0, "Integer argument 4")

	runJobCmd.Flags().StringVar(&s1, "s1", "", "String argument 1")
	runJobCmd.Flags().StringVar(&s2, "s2", "", "String argument 2")
	runJobCmd.Flags().StringVar(&s3, "s3", "", "String argument 3")
	runJobCmd.Flags().StringVar(&s4, "s4", "", "String argument 4")

	// Add command to root
	cmd.root.AddCommand(runJobCmd)
}
