package main

import (
	"encoding/hex"
	"fmt"
	"os"

	pb "go.etcd.io/raft/v3/raftpb"
	"google.golang.org/protobuf/proto"
)

func ptr[T any](value T) *T { return &value }

func caseMessage(name string) (proto.Message, error) {
	switch name {
	case "entry-empty":
		return &pb.Entry{}, nil
	case "entry-presence":
		return &pb.Entry{Term: ptr(uint64(0)), Index: ptr(uint64(0)), Type: ptr(pb.EntryNormal), Data: []byte{}}, nil
	case "entry-full":
		return &pb.Entry{Term: ptr(uint64(300)), Index: ptr(uint64(42)), Type: ptr(pb.EntryConfChangeV2), Data: []byte{0, 1, 255}}, nil
	case "snapshot-metadata-empty":
		return &pb.SnapshotMetadata{}, nil
	case "snapshot-metadata-presence":
		return &pb.SnapshotMetadata{ConfState: &pb.ConfState{}, Index: ptr(uint64(0)), Term: ptr(uint64(0))}, nil
	case "snapshot-metadata-full":
		return &pb.SnapshotMetadata{
			ConfState: &pb.ConfState{Voters: []uint64{1, 2}, AutoLeave: ptr(false)},
			Index:     ptr(uint64(0)),
			Term:      ptr(uint64(7)),
		}, nil
	case "snapshot-empty":
		return &pb.Snapshot{}, nil
	case "snapshot-presence":
		return &pb.Snapshot{Data: []byte{}, Metadata: &pb.SnapshotMetadata{}}, nil
	case "snapshot-full":
		return &pb.Snapshot{
			Data: []byte{0, 255},
			Metadata: &pb.SnapshotMetadata{
				ConfState: &pb.ConfState{Voters: []uint64{3, 4}, AutoLeave: ptr(true)},
				Index:     ptr(uint64(11)),
				Term:      ptr(uint64(8)),
			},
		}, nil
	case "message-empty":
		return &pb.Message{}, nil
	case "message-presence":
		return &pb.Message{
			Type: ptr(pb.MsgHup), To: ptr(uint64(0)), From: ptr(uint64(0)), Term: ptr(uint64(0)),
			LogTerm: ptr(uint64(0)), Index: ptr(uint64(0)), Commit: ptr(uint64(0)), Vote: ptr(uint64(0)),
			Snapshot: &pb.Snapshot{}, Reject: ptr(false), RejectHint: ptr(uint64(0)), Context: []byte{},
			Entries: []*pb.Entry{}, Responses: []*pb.Message{},
		}, nil
	case "message-full":
		return &pb.Message{
			Type: ptr(pb.MsgStorageAppend), To: ptr(uint64(2)), From: ptr(uint64(1)), Term: ptr(uint64(8)),
			LogTerm: ptr(uint64(7)), Index: ptr(uint64(9)),
			Entries: []*pb.Entry{
				{Term: ptr(uint64(300)), Index: ptr(uint64(42)), Type: ptr(pb.EntryConfChangeV2), Data: []byte{0, 1, 255}},
				{Term: ptr(uint64(0)), Index: ptr(uint64(0)), Type: ptr(pb.EntryNormal), Data: []byte{}},
			},
			Commit: ptr(uint64(10)), Vote: ptr(uint64(1)),
			Snapshot: &pb.Snapshot{
				Data: []byte{0, 255},
				Metadata: &pb.SnapshotMetadata{
					ConfState: &pb.ConfState{Voters: []uint64{3, 4}, AutoLeave: ptr(true)},
					Index:     ptr(uint64(11)),
					Term:      ptr(uint64(8)),
				},
			},
			Reject: ptr(true), RejectHint: ptr(uint64(11)), Context: []byte{9, 8},
			Responses: []*pb.Message{
				{
					Type: ptr(pb.MsgStorageAppendResp), To: ptr(uint64(1)), From: ptr(uint64(2)),
					Term: ptr(uint64(8)), Index: ptr(uint64(9)),
					Responses: []*pb.Message{{Type: ptr(pb.MsgStorageApplyResp), To: ptr(uint64(3))}},
				},
			},
		}, nil
	case "hard-state-empty":
		return &pb.HardState{}, nil
	case "hard-state-presence":
		return &pb.HardState{Term: ptr(uint64(0)), Vote: ptr(uint64(0)), Commit: ptr(uint64(0))}, nil
	case "hard-state-full":
		return &pb.HardState{Term: ptr(uint64(8)), Vote: ptr(uint64(2)), Commit: ptr(uint64(9))}, nil
	case "conf-state-empty":
		return &pb.ConfState{}, nil
	case "conf-state-presence":
		return &pb.ConfState{
			Voters: []uint64{}, Learners: []uint64{}, VotersOutgoing: []uint64{}, LearnersNext: []uint64{},
			AutoLeave: ptr(false),
		}, nil
	case "conf-state-full":
		return &pb.ConfState{
			Voters: []uint64{0, 1, 300}, Learners: []uint64{2, 3}, VotersOutgoing: []uint64{4},
			LearnersNext: []uint64{5, 6}, AutoLeave: ptr(true),
		}, nil
	case "conf-change-empty":
		return &pb.ConfChange{}, nil
	case "conf-change-presence":
		return &pb.ConfChange{Type: ptr(pb.ConfChangeAddNode), NodeId: ptr(uint64(0)), Context: []byte{}, Id: ptr(uint64(0))}, nil
	case "conf-change-full":
		return &pb.ConfChange{Type: ptr(pb.ConfChangeAddLearnerNode), NodeId: ptr(uint64(7)), Context: []byte{1, 2}, Id: ptr(uint64(99))}, nil
	case "conf-change-single-empty":
		return &pb.ConfChangeSingle{}, nil
	case "conf-change-single-presence":
		return &pb.ConfChangeSingle{Type: ptr(pb.ConfChangeAddNode), NodeId: ptr(uint64(0))}, nil
	case "conf-change-single-full":
		return &pb.ConfChangeSingle{Type: ptr(pb.ConfChangeUpdateNode), NodeId: ptr(uint64(8))}, nil
	case "conf-change-v2-empty":
		return &pb.ConfChangeV2{}, nil
	case "conf-change-v2-presence":
		return &pb.ConfChangeV2{Transition: ptr(pb.ConfChangeTransitionAuto), Changes: []*pb.ConfChangeSingle{}, Context: []byte{}}, nil
	case "conf-change-v2-full":
		return &pb.ConfChangeV2{
			Transition: ptr(pb.ConfChangeTransitionJointImplicit),
			Changes: []*pb.ConfChangeSingle{
				{Type: ptr(pb.ConfChangeUpdateNode), NodeId: ptr(uint64(8))},
				{Type: ptr(pb.ConfChangeAddNode), NodeId: ptr(uint64(0))},
			},
			Context: []byte{3, 4},
		}, nil
	default:
		return nil, fmt.Errorf("unknown case %q", name)
	}
}

func emptyMessage(kind string) (proto.Message, error) {
	switch kind {
	case "Entry":
		return &pb.Entry{}, nil
	case "SnapshotMetadata":
		return &pb.SnapshotMetadata{}, nil
	case "Snapshot":
		return &pb.Snapshot{}, nil
	case "Message":
		return &pb.Message{}, nil
	case "HardState":
		return &pb.HardState{}, nil
	case "ConfState":
		return &pb.ConfState{}, nil
	case "ConfChange":
		return &pb.ConfChange{}, nil
	case "ConfChangeSingle":
		return &pb.ConfChangeSingle{}, nil
	case "ConfChangeV2":
		return &pb.ConfChangeV2{}, nil
	default:
		return nil, fmt.Errorf("unknown message kind %q", kind)
	}
}

func roundtrip(kind string, data []byte) ([]byte, error) {
	message, err := emptyMessage(kind)
	if err != nil {
		return nil, err
	}
	if err := proto.Unmarshal(data, message); err != nil {
		return nil, err
	}
	return proto.Marshal(message)
}

func run(args []string) ([]byte, error) {
	if len(args) == 2 && args[0] == "encode" {
		message, err := caseMessage(args[1])
		if err != nil {
			return nil, err
		}
		return proto.Marshal(message)
	}
	if len(args) == 3 && args[0] == "roundtrip" {
		data, err := hex.DecodeString(args[2])
		if err != nil {
			return nil, err
		}
		return roundtrip(args[1], data)
	}
	return nil, fmt.Errorf("usage: wire-oracle encode CASE | roundtrip KIND HEX")
}

func main() {
	output, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "wire-oracle: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(hex.EncodeToString(output))
}
