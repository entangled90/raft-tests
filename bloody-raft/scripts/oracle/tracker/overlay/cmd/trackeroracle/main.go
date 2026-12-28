package main

import (
	"fmt"
	"os"

	"go.etcd.io/raft/v3/tracker"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go-tracker-oracle core|seeded")
		os.Exit(2)
	}
	output, err := tracker.OracleM3(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "go-tracker-oracle: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(output)
}
