package main

import (
	"fmt"
	"net"
	"net/rpc"

	"github.com/rettenwander/gorun/internal/cmd"
)

func main() {
	conn, err := net.Dial("unix", "/tmp/rpc.sock")
	if err != nil {
		fmt.Println("Dial error:", err)
		return
	}
	defer conn.Close()

	client := rpc.NewClient(conn)

	cli := cmd.New(client)

	cli.Execute()
}
