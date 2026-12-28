package main

import (
	"fmt"
	"os"

	raft "go.etcd.io/raft/v3"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go-m6-oracle single|prevote|cluster|errors|multi|flow|transfer|membership|snapshot|read|terms|random")
		os.Exit(2)
	}
	output, err := raft.OracleM6(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "go-m6-oracle: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(output)
}
