package main

import (
	"fmt"
	"os"

	raft "go.etcd.io/raft/v3"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go-trace-oracle names|core|single|cluster|confchange")
		os.Exit(2)
	}
	var output string
	var err error
	if os.Args[1] == "single" {
		output, err = raft.OracleM8Execution()
	} else if os.Args[1] == "cluster" {
		output, err = raft.OracleM8Cluster()
	} else if os.Args[1] == "confchange" {
		output, err = raft.OracleM8ConfChange()
	} else {
		output, err = raft.OracleM8Trace(os.Args[1])
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "go-trace-oracle: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(output)
}
