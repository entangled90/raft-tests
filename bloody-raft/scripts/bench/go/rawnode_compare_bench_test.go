package raft

import (
	cryptorand "crypto/rand"
	"fmt"
	"testing"

	pb "go.etcd.io/raft/v3/raftpb"
)

type compareRawNodeReader struct {
	state  uint64
	buffer uint64
	left   uint64
}

func (r *compareRawNodeReader) Read(p []byte) (int, error) {
	for i := range p {
		if r.left == 0 {
			r.state += 11400714819323198485
			z := r.state
			z = (z ^ (z >> 30)) * 13787848793156543127
			z = (z ^ (z >> 27)) * 10949769294214867729
			r.buffer = z ^ (z >> 31)
			r.left = 8
		}
		shift := (r.left - 1) * 8
		p[i] = byte(r.buffer >> shift)
		r.left--
	}
	return len(p), nil
}

func benchmarkCompareRawNode(b *testing.B, peers []uint64) {
	previousReader := cryptorand.Reader
	cryptorand.Reader = &compareRawNodeReader{state: 5489}
	defer func() { cryptorand.Reader = previousReader }()
	storage := NewMemoryStorage()
	if err := storage.ApplySnapshot(&pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		ConfState: &pb.ConfState{Voters: peers, AutoLeave: new(false)},
	}}); err != nil {
		b.Fatal(err)
	}
	node, err := NewRawNode(&Config{
		ID: 1, ElectionTick: 10, HeartbeatTick: 1, Storage: storage,
		MaxSizePerMsg: noLimit, MaxInflightMsgs: 256, Logger: discardLogger,
	})
	if err != nil {
		b.Fatal(err)
	}
	stabilize := func() uint64 {
		var applied uint64
		for node.HasReady() {
			ready := node.Ready()
			if n := len(ready.CommittedEntries); n > 0 {
				applied = ready.CommittedEntries[n-1].GetIndex()
			}
			if err := storage.Append(ready.Entries); err != nil {
				b.Fatal(err)
			}
			for _, message := range ready.Messages {
				switch message.GetType() {
				case pb.MsgVote:
					response := &pb.Message{To: message.From, From: message.To, Term: message.Term, Type: pb.MsgVoteResp.Enum()}
					if err := node.Step(response); err != nil {
						b.Fatal(err)
					}
				case pb.MsgApp:
					index := message.GetIndex()
					if n := len(message.GetEntries()); n > 0 {
						index = message.GetEntries()[n-1].GetIndex()
					}
					response := &pb.Message{To: message.From, From: message.To, Term: message.Term, Type: pb.MsgAppResp.Enum(), Index: new(index)}
					if err := node.Step(response); err != nil {
						b.Fatal(err)
					}
				}
			}
			node.Advance(ready)
		}
		return applied
	}
	if err := node.Campaign(); err != nil {
		b.Fatal(err)
	}
	stabilize()
	var applied uint64
	for i := 0; i < b.N; i++ {
		if err := node.Propose([]byte("foo")); err != nil {
			b.Fatal(err)
		}
		applied = stabilize()
	}
	if applied < uint64(b.N) {
		b.Fatalf("did not apply everything: %d < %d", applied, b.N)
	}
	b.ReportAllocs()
}

func BenchmarkCompareRawNode(b *testing.B) {
	for _, peers := range [][]uint64{{1}, {1, 2}} {
		b.Run(fmt.Sprintf("voters=%d", len(peers)), func(b *testing.B) {
			benchmarkCompareRawNode(b, peers)
		})
	}
}
