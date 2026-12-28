package raft

import (
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"

	pb "go.etcd.io/raft/v3/raftpb"
	"google.golang.org/protobuf/proto"
)

func OracleOverlaySmoke() string {
	logger := &DefaultLogger{Logger: log.New(io.Discard, "", 0)}
	logState := newLog(NewMemoryStorage(), logger)
	r := newRaft(&Config{
		ID:              1,
		ElectionTick:    10,
		HeartbeatTick:   1,
		Storage:         NewMemoryStorage(),
		MaxSizePerMsg:   4096,
		MaxInflightMsgs: 256,
		Logger:          logger,
	})
	return fmt.Sprintf(
		"log.committed=%d log.applied=%d log.applying=%d log.unstable.offset=%d raft.id=%d raft.term=%d raft.state=%s raft.lead=%d raft.commit=%d",
		logState.committed,
		logState.applied,
		logState.applying,
		logState.unstable.offset,
		r.id,
		r.Term,
		r.state.String(),
		r.lead,
		r.raftLog.committed,
	)
}

func OracleOverlayM1(scenario string) (string, error) {
	var out strings.Builder
	fmt.Fprintf(&out, "schema=bloody-raft-m1-v1\nscenario=%s\nseed=0\n", scenario)
	switch scenario {
	case "core":
		oracleOverlayM1Core(&out)
	case "boundaries":
		oracleOverlayM1Boundaries(&out)
	default:
		return "", fmt.Errorf("unknown M1 scenario %q", scenario)
	}
	return out.String(), nil
}

func oracleOverlayM1Core(out *strings.Builder) {
	for _, value := range []pb.EntryType{pb.EntryNormal, pb.EntryConfChange, pb.EntryConfChangeV2, pb.EntryType(99), pb.EntryType(-1)} {
		fmt.Fprintf(out, "entry-type value=%d string=%s\n", int32(value), value.String())
	}
	for i := 0; i <= 23; i++ {
		value := pb.MessageType(i)
		fmt.Fprintf(out, "message-type value=%d string=%s\n", i, value.String())
	}
	for _, value := range []pb.MessageType{pb.MessageType(99), pb.MessageType(-1)} {
		fmt.Fprintf(out, "message-type value=%d string=%s\n", int32(value), value.String())
	}
	for _, value := range []pb.ConfChangeTransition{
		pb.ConfChangeTransitionAuto,
		pb.ConfChangeTransitionJointImplicit,
		pb.ConfChangeTransitionJointExplicit,
		pb.ConfChangeTransition(99),
	} {
		fmt.Fprintf(out, "transition value=%d string=%s\n", int32(value), value.String())
	}
	for _, value := range []pb.ConfChangeType{
		pb.ConfChangeAddNode,
		pb.ConfChangeRemoveNode,
		pb.ConfChangeUpdateNode,
		pb.ConfChangeAddLearnerNode,
		pb.ConfChangeType(99),
		pb.ConfChangeType(-2),
	} {
		fmt.Fprintf(out, "change-type value=%d string=%s\n", int32(value), value.String())
	}

	entry := &pb.Entry{}
	fmt.Fprintf(out, "entry-default term=%d index=%d type=%s term-present=%t index-present=%t type-present=%t data=%d\n",
		entry.GetTerm(), entry.GetIndex(), entry.GetType().String(), entry.Term != nil, entry.Index != nil, entry.Type != nil, len(entry.Data))
	zero := uint64(0)
	normal := pb.EntryNormal
	explicit := &pb.Entry{Term: &zero, Index: &zero, Type: &normal}
	fmt.Fprintf(out, "entry-explicit-zero term=%d index=%d type=%s term-present=%t index-present=%t type-present=%t data=%d\n",
		explicit.GetTerm(), explicit.GetIndex(), explicit.GetType().String(), explicit.Term != nil, explicit.Index != nil, explicit.Type != nil, len(explicit.Data))

	defaultV2 := (&pb.ConfChange{}).AsV2()
	defaultSingle := defaultV2.Changes[0]
	fmt.Fprintf(out, "confchange-v1-default transition-present=%t changes=%d type=%s node=%d type-present=%t node-present=%t context=%s\n",
		defaultV2.Transition != nil, len(defaultV2.Changes), defaultSingle.GetType().String(), defaultSingle.GetNodeId(),
		defaultSingle.Type != nil, defaultSingle.NodeId != nil, oracleOverlayM1Bytes(defaultV2.Context))
	learner := pb.ConfChangeAddLearnerNode
	nodeID := uint64(7)
	changeID := uint64(11)
	v1 := &pb.ConfChange{Type: &learner, NodeId: &nodeID, Context: []byte{1, 2, 3}, Id: &changeID}
	populatedV2 := v1.AsV2()
	populatedSingle := populatedV2.Changes[0]
	fmt.Fprintf(out, "confchange-v1-values transition-present=%t changes=%d type=%s node=%d type-present=%t node-present=%t context=%s\n",
		populatedV2.Transition != nil, len(populatedV2.Changes), populatedSingle.GetType().String(), populatedSingle.GetNodeId(),
		populatedSingle.Type != nil, populatedSingle.NodeId != nil, oracleOverlayM1Bytes(populatedV2.Context))
	var changeInterface pb.ConfChangeI = v1
	asV1, asV1OK := changeInterface.AsV1()
	fmt.Fprintf(out, "confchange-interface v1-ok=%t v1-equal=%t v2-changes=%d\n", asV1OK, proto.Equal(asV1, v1), len(changeInterface.AsV2().Changes))
	var v2Interface pb.ConfChangeI = populatedV2
	_, v2AsV1OK := v2Interface.AsV1()
	fmt.Fprintf(out, "confchange-interface v2-as-v1=%t v2-equal=%t\n", v2AsV1OK, proto.Equal(v2Interface.AsV2(), populatedV2))

	for _, test := range []struct {
		label string
		input string
	}{
		{"valid", "  v1 l2 r3 u4  "},
		{"empty", " \t\n "},
		{"maximum", "v18446744073709551615"},
		{"short", "v"},
		{"operation", "x1"},
		{"syntax", "vabc"},
		{"overflow", "v18446744073709551616"},
		{"double-space", "v1  l2"},
	} {
		changes, err := pb.ConfChangesFromString(test.input)
		if err != nil {
			fmt.Fprintf(out, "parse label=%s ok=false error=%s\n", test.label, oracleOverlayM1ErrorText(err.Error()))
		} else {
			fmt.Fprintf(out, "parse label=%s ok=true changes=%s count=%d\n", test.label, pb.ConfChangesToString(changes), len(changes))
		}
	}
	fmt.Fprintf(out, "format-default changes=%s\n", pb.ConfChangesToString([]*pb.ConfChangeSingle{{}}))
	unknownType := pb.ConfChangeType(8)
	unknownNode := uint64(2)
	fmt.Fprintf(out, "format-unknown changes=%s\n", pb.ConfChangesToString([]*pb.ConfChangeSingle{{Type: &unknownType, NodeId: &unknownNode}}))

	for _, test := range []struct {
		label      string
		transition *pb.ConfChangeTransition
		changes    int
	}{
		{"default", nil, 0},
		{"auto-one", oracleOverlayM1Transition(pb.ConfChangeTransitionAuto), 1},
		{"auto-two", oracleOverlayM1Transition(pb.ConfChangeTransitionAuto), 2},
		{"implicit-empty", oracleOverlayM1Transition(pb.ConfChangeTransitionJointImplicit), 0},
		{"explicit-empty", oracleOverlayM1Transition(pb.ConfChangeTransitionJointExplicit), 0},
		{"unknown-empty", oracleOverlayM1Transition(pb.ConfChangeTransition(9)), 0},
	} {
		change := &pb.ConfChangeV2{Transition: test.transition, Changes: make([]*pb.ConfChangeSingle, test.changes)}
		autoLeave, joint, failed := oracleOverlayM1Enter(change)
		if failed {
			fmt.Fprintf(out, "enter label=%s error=true\n", test.label)
		} else {
			fmt.Fprintf(out, "enter label=%s error=false auto=%t joint=%t\n", test.label, autoLeave, joint)
		}
	}
	for _, test := range []struct {
		label      string
		transition *pb.ConfChangeTransition
		changes    int
		context    []byte
	}{
		{"default", nil, 0, nil},
		{"auto", oracleOverlayM1Transition(pb.ConfChangeTransitionAuto), 0, nil},
		{"context", oracleOverlayM1Transition(pb.ConfChangeTransitionAuto), 0, []byte("some context")},
		{"one", nil, 1, nil},
		{"implicit", oracleOverlayM1Transition(pb.ConfChangeTransitionJointImplicit), 0, nil},
		{"explicit", oracleOverlayM1Transition(pb.ConfChangeTransitionJointExplicit), 0, nil},
		{"two", oracleOverlayM1Transition(pb.ConfChangeTransitionAuto), 2, nil},
		{"unknown", oracleOverlayM1Transition(pb.ConfChangeTransition(4)), 0, nil},
	} {
		change := &pb.ConfChangeV2{Transition: test.transition, Changes: make([]*pb.ConfChangeSingle, test.changes), Context: test.context}
		fmt.Fprintf(out, "leave label=%s value=%t\n", test.label, change.LeaveJoint())
	}

	reorderedLeft := &pb.ConfState{Voters: []uint64{1, 2, 3}, Learners: []uint64{5, 4, 6}, VotersOutgoing: []uint64{9, 8, 7}, LearnersNext: []uint64{10, 20, 15}}
	reorderedRight := &pb.ConfState{Voters: []uint64{1, 2, 3}, Learners: []uint64{4, 5, 6}, VotersOutgoing: []uint64{7, 9, 8}, LearnersNext: []uint64{20, 10, 15}}
	leftBefore := proto.Clone(reorderedLeft).(*pb.ConfState)
	rightBefore := proto.Clone(reorderedRight).(*pb.ConfState)
	oracleOverlayM1Equivalent(out, "reordered", reorderedLeft, reorderedRight)
	fmt.Fprintf(out, "equivalent-inputs-unchanged=%t\n", proto.Equal(leftBefore, reorderedLeft) && proto.Equal(rightBefore, reorderedRight))
	for _, test := range []struct {
		label string
		left  *pb.ConfState
		right *pb.ConfState
	}{
		{"empty-slices", &pb.ConfState{Voters: []uint64{}}, &pb.ConfState{}},
		{"voters-mismatch", &pb.ConfState{Voters: []uint64{1, 2, 3, 4}}, &pb.ConfState{Voters: []uint64{2, 1, 3}}},
		{"learners-mismatch", &pb.ConfState{Learners: []uint64{1, 4}}, &pb.ConfState{Learners: []uint64{1, 5}}},
		{"auto-leave", &pb.ConfState{AutoLeave: new(true)}, &pb.ConfState{}},
		{"auto-false", &pb.ConfState{AutoLeave: new(false)}, &pb.ConfState{}},
	} {
		oracleOverlayM1Equivalent(out, test.label, pb.EnsureConfState(test.left), pb.EnsureConfState(test.right))
	}
	for _, test := range []struct {
		label string
		left  *pb.ConfState
		right *pb.ConfState
	}{
		{"nil-left", nil, &pb.ConfState{}},
		{"nil-right", &pb.ConfState{}, nil},
		{"nil-both", nil, nil},
	} {
		err := test.left.Equivalent(test.right)
		fmt.Fprintf(out, "equivalent label=%s ok=false error=%s\n", test.label, err)
	}

	confState := pb.EnsureConfState(nil)
	fmt.Fprintf(out, "ensure-confstate auto=%t auto-present=%t voters=%d\n", confState.GetAutoLeave(), confState.AutoLeave != nil, len(confState.Voters))
	metadata := pb.EnsureSnapshotMetadata(nil)
	fmt.Fprintf(out, "ensure-metadata index=%d term=%d index-present=%t term-present=%t confstate-present=%t auto=%t\n",
		metadata.GetIndex(), metadata.GetTerm(), metadata.Index != nil, metadata.Term != nil, metadata.ConfState != nil, metadata.GetConfState().GetAutoLeave())
	snapshot := pb.EnsureSnapshot(nil)
	fmt.Fprintf(out, "ensure-snapshot metadata-present=%t index=%d term=%d confstate-present=%t data=%d\n",
		snapshot.Metadata != nil, snapshot.GetMetadata().GetIndex(), snapshot.GetMetadata().GetTerm(), snapshot.GetMetadata().ConfState != nil, len(snapshot.Data))

	for _, test := range []struct {
		label string
		state *pb.HardState
	}{
		{"nil", nil},
		{"empty", &pb.HardState{}},
		{"zeros", &pb.HardState{Term: new(uint64(0)), Vote: new(uint64(0)), Commit: new(uint64(0))}},
		{"term", &pb.HardState{Term: new(uint64(1))}},
		{"vote", &pb.HardState{Vote: new(uint64(1))}},
		{"commit", &pb.HardState{Commit: new(uint64(1))}},
	} {
		fmt.Fprintf(out, "hard-state-empty label=%s value=%t\n", test.label, IsEmptyHardState(test.state))
	}
	for _, test := range []struct {
		label    string
		snapshot *pb.Snapshot
	}{
		{"nil", nil},
		{"empty", &pb.Snapshot{}},
		{"metadata-empty", &pb.Snapshot{Metadata: &pb.SnapshotMetadata{}}},
		{"zero-with-data", &pb.Snapshot{Data: []byte{1}, Metadata: &pb.SnapshotMetadata{Index: new(uint64(0))}}},
		{"nonzero", &pb.Snapshot{Metadata: &pb.SnapshotMetadata{Index: new(uint64(1))}}},
	} {
		fmt.Fprintf(out, "snapshot-empty label=%s value=%t\n", test.label, IsEmptySnap(test.snapshot))
	}

	oracleOverlayM1LogSlice(out, "empty", 0, entryID{}, nil)
	oracleOverlayM1LogSlice(out, "valid", 2, entryID{term: 1, index: 1}, []*pb.Entry{
		oracleOverlayM1Entry(2, 1), oracleOverlayM1Entry(3, 1), oracleOverlayM1Entry(4, 2),
	})
	oracleOverlayM1LogSlice(out, "gap", 10, entryID{term: 2, index: 12}, []*pb.Entry{
		oracleOverlayM1Entry(13, 2), oracleOverlayM1Entry(15, 2),
	})
	oracleOverlayM1LogSlice(out, "regression", 10, entryID{term: 2, index: 12}, []*pb.Entry{
		oracleOverlayM1Entry(13, 2), oracleOverlayM1Entry(14, 1),
	})
	oracleOverlayM1LogSlice(out, "newer", 10, entryID{term: 11, index: 123}, nil)
}

func oracleOverlayM1Boundaries(out *strings.Builder) {
	oracleOverlayM1LogSlice(out, "empty-max", 4, entryID{term: 4, index: ^uint64(0)}, nil)
	oracleOverlayM1LogSlice(out, "wrap-valid", 8, entryID{term: 4, index: ^uint64(0) - 1}, []*pb.Entry{
		oracleOverlayM1Entry(^uint64(0), 5), oracleOverlayM1Entry(0, 6),
	})
	oracleOverlayM1LogSlice(out, "wrap-gap", 8, entryID{term: 4, index: ^uint64(0) - 1}, []*pb.Entry{
		oracleOverlayM1Entry(^uint64(0), 5), oracleOverlayM1Entry(1, 6),
	})
	oracleOverlayM1LogSlice(out, "newer-empty", 3, entryID{term: 4, index: 7}, nil)
	for _, test := range []struct {
		label string
		input string
	}{
		{"plus", "v+1"},
		{"negative", "v-1"},
		{"underscore", "v1_0"},
		{"leading-zeroes", "v0001"},
		{"max", "v18446744073709551615"},
		{"overflow", "v18446744073709551616"},
		{"overflow-before-syntax", "v18446744073709551616x"},
		{"quoted", "v\"1"},
		{"backslash", "v\\1"},
		{"newline", "v\n1"},
		{"tab", "v\t1"},
		{"nul", "v\x001"},
		{"bell", "v\a1"},
		{"printable-unicode", "v\u00e91"},
		{"emoji", "v\U0001f6001"},
	} {
		changes, err := pb.ConfChangesFromString(test.input)
		if err != nil {
			fmt.Fprintf(out, "parse label=%s ok=false error=%s\n", test.label, oracleOverlayM1ErrorText(err.Error()))
		} else {
			fmt.Fprintf(out, "parse label=%s ok=true changes=%s count=%d\n", test.label, pb.ConfChangesToString(changes), len(changes))
		}
	}
}

func oracleOverlayM1ErrorText(message string) string {
	if strings.HasSuffix(message, " ") {
		return strconv.Quote(message)
	}
	return message
}

func oracleOverlayM1Bytes(value []byte) string {
	parts := make([]string, len(value))
	for i, b := range value {
		parts[i] = strconv.Itoa(int(b))
	}
	return strings.Join(parts, ",")
}

func oracleOverlayM1Transition(value pb.ConfChangeTransition) *pb.ConfChangeTransition {
	return &value
}

func oracleOverlayM1Enter(change *pb.ConfChangeV2) (autoLeave, joint, failed bool) {
	defer func() {
		if recover() != nil {
			failed = true
		}
	}()
	autoLeave, joint = change.EnterJoint()
	return
}

func oracleOverlayM1Equivalent(out *strings.Builder, label string, left, right *pb.ConfState) {
	err := left.Equivalent(right)
	fmt.Fprintf(out, "equivalent label=%s ok=%t\n", label, err == nil)
}

func oracleOverlayM1Entry(index, term uint64) *pb.Entry {
	return &pb.Entry{Index: &index, Term: &term}
}

func oracleOverlayM1LogSlice(out *strings.Builder, label string, term uint64, prev entryID, entries []*pb.Entry) {
	slice := logSlice{term: term, prev: prev, entries: entries}
	if err := slice.valid(); err != nil {
		fmt.Fprintf(out, "logslice label=%s valid=false error=%s\n", label, err)
		return
	}
	last := slice.lastEntryID()
	fmt.Fprintf(out, "logslice label=%s valid=true leader-term=%d prev-index=%d prev-term=%d last-index=%d last-entry-index=%d last-entry-term=%d\n",
		label, term, prev.index, prev.term, slice.lastIndex(), last.index, last.term)
}
