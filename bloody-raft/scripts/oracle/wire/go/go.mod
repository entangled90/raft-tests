module bloody-raft/wire-oracle

go 1.26

require (
	go.etcd.io/raft/v3 v3.7.0
	google.golang.org/protobuf v1.36.11
)

replace go.etcd.io/raft/v3 => ../../../../reference/etcd-raft
