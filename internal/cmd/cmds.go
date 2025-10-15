package cmd

import (
	"fmt"
	"net/rpc"
	"os"

	"github.com/spf13/cobra"
)

type CMD struct {
	client *rpc.Client

	root *cobra.Command
}

var rootCmd = &cobra.Command{
	Use:   "gorun",
	Short: "GoRun is a job runner application",
	Long:  `GoRun is a command-line tool for running jobs using RPC.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Welcome to GoRun! Use --help to see available commands.")
	},
}

func (cmd *CMD) Execute() {
	addRunCMD(cmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func New(client *rpc.Client) *CMD {
	return &CMD{client: client, root: rootCmd}
}
