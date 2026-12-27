package raft

import (
	cryptorand "crypto/rand"
	"encoding/json"
	"strings"

	pb "go.etcd.io/raft/v3/raftpb"
	"google.golang.org/protobuf/proto"
)

type oracleM8Reader struct {
	state  uint64
	buffer uint64
	left   uint64
}

func (r *oracleM8Reader) Read(p []byte) (int, error) {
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

type oracleM8Collector struct {
	events []*TracingEvent
}

func (c *oracleM8Collector) TraceEvent(event *TracingEvent) {
	c.events = append(c.events, event)
}

func OracleM8Execution() (string, error) {
	collector := &oracleM8Collector{}
	storage := NewMemoryStorage()
	if err := storage.ApplySnapshot(&pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		ConfState: &pb.ConfState{Voters: []uint64{1}, AutoLeave: new(false)},
	}}); err != nil {
		return "", err
	}
	cryptorand.Reader = &oracleM8Reader{state: 5489}
	node, err := NewRawNode(&Config{
		ID:              1,
		ElectionTick:    10,
		HeartbeatTick:   1,
		Storage:         storage,
		MaxSizePerMsg:   noLimit,
		MaxInflightMsgs: 256,
		Logger:          discardLogger,
		TraceLogger:     collector,
	})
	if err != nil {
		return "", err
	}
	persistAndAdvance := func(ready Ready) error {
		if !IsEmptyHardState(ready.HardState) {
			if err := storage.SetHardState(ready.HardState); err != nil {
				return err
			}
		}
		if !IsEmptySnap(ready.Snapshot) {
			if err := storage.ApplySnapshot(ready.Snapshot); err != nil {
				return err
			}
		} else if err := storage.Append(ready.Entries); err != nil {
			return err
		}
		node.Advance(ready)
		return nil
	}
	if err := node.Campaign(); err != nil {
		return "", err
	}
	for i := 0; i < 2; i++ {
		if err := persistAndAdvance(node.Ready()); err != nil {
			return "", err
		}
	}
	if err := node.Propose([]byte("x")); err != nil {
		return "", err
	}
	for i := 0; i < 2; i++ {
		if err := persistAndAdvance(node.Ready()); err != nil {
			return "", err
		}
	}
	var out strings.Builder
	for _, event := range collector.events {
		encoded, err := json.Marshal(oracleM8Envelope{Tag: "trace", Event: event})
		if err != nil {
			return "", err
		}
		out.Write(encoded)
		out.WriteByte('\n')
	}
	return out.String(), nil
}

type oracleM8ClusterNode struct {
	r         *raft
	rng       *oracleM8Reader
	collector *oracleM8Collector
}

func newOracleM8ClusterNode(id uint64, collector *oracleM8Collector) (*oracleM8ClusterNode, error) {
	storage := NewMemoryStorage()
	if err := storage.ApplySnapshot(&pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		ConfState: &pb.ConfState{Voters: []uint64{1, 2, 3}, AutoLeave: new(false)},
	}}); err != nil {
		return nil, err
	}
	rng := &oracleM8Reader{state: 5489}
	cryptorand.Reader = rng
	node := newRaft(&Config{
		ID: id, ElectionTick: 10, HeartbeatTick: 1, Storage: storage,
		MaxSizePerMsg: noLimit, MaxInflightMsgs: 256, Logger: discardLogger, TraceLogger: collector,
	})
	return &oracleM8ClusterNode{r: node, rng: rng, collector: collector}, nil
}

func oracleM8DrainCluster(events *[]*TracingEvent, node *oracleM8ClusterNode) {
	*events = append(*events, node.collector.events...)
	node.collector.events = nil
}

func oracleM8ClusterStep(events *[]*TracingEvent, node *oracleM8ClusterNode, message *pb.Message) error {
	cryptorand.Reader = node.rng
	if err := node.r.Step(message); err != nil {
		return err
	}
	oracleM8DrainCluster(events, node)
	return nil
}

func oracleM8ClearCluster(node *oracleM8ClusterNode) {
	node.r.msgs = nil
	node.r.msgsAfterAppend = nil
}

func OracleM8Cluster() (string, error) {
	oneCollector := &oracleM8Collector{}
	twoCollector := &oracleM8Collector{}
	threeCollector := &oracleM8Collector{}
	one, err := newOracleM8ClusterNode(1, oneCollector)
	if err != nil {
		return "", err
	}
	two, err := newOracleM8ClusterNode(2, twoCollector)
	if err != nil {
		return "", err
	}
	three, err := newOracleM8ClusterNode(3, threeCollector)
	if err != nil {
		return "", err
	}
	events := []*TracingEvent{}
	oracleM8DrainCluster(&events, one)
	oracleM8DrainCluster(&events, two)
	oracleM8DrainCluster(&events, three)
	if err := oracleM8ClusterStep(&events, one, &pb.Message{Type: pb.MsgHup.Enum()}); err != nil {
		return "", err
	}
	voteTwo := one.r.msgs[0]
	voteThree := one.r.msgs[1]
	selfVote := one.r.msgsAfterAppend[0]
	oracleM8ClearCluster(one)
	if err := oracleM8ClusterStep(&events, two, voteTwo); err != nil {
		return "", err
	}
	twoVoteResponse := two.r.msgsAfterAppend[0]
	oracleM8ClearCluster(two)
	if err := oracleM8ClusterStep(&events, three, voteThree); err != nil {
		return "", err
	}
	oracleM8ClearCluster(three)
	if err := oracleM8ClusterStep(&events, one, selfVote); err != nil {
		return "", err
	}
	if err := oracleM8ClusterStep(&events, one, twoVoteResponse); err != nil {
		return "", err
	}
	appendTwo := one.r.msgs[0]
	appendThree := one.r.msgs[1]
	selfAppend := one.r.msgsAfterAppend[len(one.r.msgsAfterAppend)-1]
	oracleM8ClearCluster(one)
	if err := oracleM8ClusterStep(&events, two, appendTwo); err != nil {
		return "", err
	}
	twoAppendResponse := two.r.msgsAfterAppend[0]
	oracleM8ClearCluster(two)
	if err := oracleM8ClusterStep(&events, three, appendThree); err != nil {
		return "", err
	}
	threeAppendResponse := three.r.msgsAfterAppend[0]
	oracleM8ClearCluster(three)
	if err := oracleM8ClusterStep(&events, one, selfAppend); err != nil {
		return "", err
	}
	if err := oracleM8ClusterStep(&events, one, twoAppendResponse); err != nil {
		return "", err
	}
	commitTwo := one.r.msgs[0]
	oracleM8ClearCluster(one)
	if err := oracleM8ClusterStep(&events, two, commitTwo); err != nil {
		return "", err
	}
	oracleM8ClearCluster(two)
	if err := oracleM8ClusterStep(&events, one, threeAppendResponse); err != nil {
		return "", err
	}
	commitThree := one.r.msgs[0]
	oracleM8ClearCluster(one)
	if err := oracleM8ClusterStep(&events, three, commitThree); err != nil {
		return "", err
	}
	oracleM8ClearCluster(three)
	var out strings.Builder
	for _, event := range events {
		encoded, err := json.Marshal(oracleM8Envelope{Tag: "trace", Event: event})
		if err != nil {
			return "", err
		}
		out.Write(encoded)
		out.WriteByte('\n')
	}
	return out.String(), nil
}

func OracleM8ConfChange() (string, error) {
	collector := &oracleM8Collector{}
	storage := NewMemoryStorage()
	if err := storage.ApplySnapshot(&pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		ConfState: &pb.ConfState{Voters: []uint64{1}, AutoLeave: new(false)},
	}}); err != nil {
		return "", err
	}
	cryptorand.Reader = &oracleM8Reader{state: 5489}
	node, err := NewRawNode(&Config{
		ID: 1, ElectionTick: 10, HeartbeatTick: 1, Storage: storage,
		MaxSizePerMsg: noLimit, MaxInflightMsgs: 256, Logger: discardLogger, TraceLogger: collector,
	})
	if err != nil {
		return "", err
	}
	persist := func(ready Ready, apply bool) error {
		if !IsEmptyHardState(ready.HardState) {
			if err := storage.SetHardState(ready.HardState); err != nil {
				return err
			}
		}
		if !IsEmptySnap(ready.Snapshot) {
			if err := storage.ApplySnapshot(ready.Snapshot); err != nil {
				return err
			}
		} else if err := storage.Append(ready.Entries); err != nil {
			return err
		}
		if apply {
			for _, entry := range ready.CommittedEntries {
				switch entry.GetType() {
				case pb.EntryConfChange:
					change := &pb.ConfChange{}
					if err := proto.Unmarshal(entry.GetData(), change); err != nil {
						return err
					}
					node.ApplyConfChange(change)
				case pb.EntryConfChangeV2:
					change := &pb.ConfChangeV2{}
					if err := proto.Unmarshal(entry.GetData(), change); err != nil {
						return err
					}
					node.ApplyConfChange(change)
				}
			}
		}
		node.Advance(ready)
		return nil
	}
	if err := node.Campaign(); err != nil {
		return "", err
	}
	for i := 0; i < 2; i++ {
		if err := persist(node.Ready(), false); err != nil {
			return "", err
		}
	}
	if err := node.ProposeConfChange(&pb.ConfChange{Type: pb.ConfChangeAddNode.Enum(), NodeId: new(uint64(2))}); err != nil {
		return "", err
	}
	for i := 0; i < 3; i++ {
		if err := persist(node.Ready(), true); err != nil {
			return "", err
		}
	}
	var out strings.Builder
	for _, event := range collector.events {
		encoded, err := json.Marshal(oracleM8Envelope{Tag: "trace", Event: event})
		if err != nil {
			return "", err
		}
		out.Write(encoded)
		out.WriteByte('\n')
	}
	return out.String(), nil
}
