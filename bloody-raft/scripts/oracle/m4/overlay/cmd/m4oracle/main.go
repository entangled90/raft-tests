package main

import (
	"fmt"
	"os"

	raft "go.etcd.io/raft/v3"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go-m4-oracle core|seeded|persistence")
		os.Exit(2)
	}
	output, err := raft.OracleM4(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "go-m4-oracle: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(output)
}
