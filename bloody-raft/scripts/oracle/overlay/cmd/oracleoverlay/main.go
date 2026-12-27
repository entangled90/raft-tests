package main

import (
	"fmt"
	"os"

	raft "go.etcd.io/raft/v3"
)

func main() {
	if len(os.Args) == 1 {
		fmt.Println(raft.OracleOverlaySmoke())
		return
	}
	if len(os.Args) == 3 && os.Args[1] == "m1" {
		output, err := raft.OracleOverlayM1(os.Args[2])
		if err == nil {
			fmt.Print(output)
			return
		}
		fmt.Fprintf(os.Stderr, "oracleoverlay: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "usage: oracleoverlay [m1 SCENARIO]")
	os.Exit(2)
}
