package main

import (
	"fmt"
	"os"

	raft "go.etcd.io/raft/v3"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "differential" {
		fmt.Fprintln(os.Stderr, "usage: go-m7-oracle differential SCENARIO")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "go-m7-oracle: %v\n", err)
		os.Exit(1)
	}
	output, err := raft.OracleM7Differential(string(input))
	if err != nil {
		fmt.Fprintf(os.Stderr, "go-m7-oracle: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(output)
}
