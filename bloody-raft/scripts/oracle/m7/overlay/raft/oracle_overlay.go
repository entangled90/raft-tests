package raft

import (
	cryptorand "crypto/rand"
	"fmt"
	"strconv"
	"strings"

	pb "go.etcd.io/raft/v3/raftpb"
	"google.golang.org/protobuf/proto"
)

type oracleM7Node struct {
	rn  *RawNode
	rng *oracleM6Reader
}

type oracleM7Result struct {
	detail string
	err    string
}

func newOracleM7Node(peers []uint64, asynchronous bool, seed uint64) *oracleM7Node {
	storage := NewMemoryStorage()
	if err := storage.ApplySnapshot(&pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		ConfState: &pb.ConfState{Voters: peers, AutoLeave: new(false)},
	}}); err != nil {
		panic(err)
	}
	rng := &oracleM6Reader{state: seed}
	cryptorand.Reader = rng
	rn, err := NewRawNode(&Config{
		ID:                 1,
		ElectionTick:       10,
		HeartbeatTick:      1,
		Storage:            storage,
		MaxSizePerMsg:      noLimit,
		MaxInflightMsgs:    256,
		AsyncStorageWrites: asynchronous,
		Logger:             discardLogger,
	})
	if err != nil {
		panic(err)
	}
	return &oracleM7Node{rn: rn, rng: rng}
}

func (n *oracleM7Node) useRNG() {
	cryptorand.Reader = n.rng
}

func oracleM7Error(err error) oracleM7Result {
	return oracleM7Result{err: err.Error()}
}

func oracleM7Panic(value any) oracleM7Result {
	return oracleM7Result{err: fmt.Sprint(value)}
}

func oracleM7Canonical(node *oracleM7Node) string {
	base := oracleM6Canonical(&oracleM6Node{r: node.rn.raft, rng: node.rng})
	previous := node.rn.prevSoftSt
	return fmt.Sprintf(
		"%s async=%t prev_soft=%d:%d prev_hard=%s steps=%s",
		base,
		node.rn.asyncStorageWrites,
		previous.Lead,
		uint64(previous.RaftState),
		oracleM4Hex(node.rn.prevHardSt),
		oracleM6MessagesCanonical(node.rn.stepsOnAdvance),
	)
}

func oracleM7ReadyCanonical(ready Ready) string {
	soft := "none"
	if ready.SoftState != nil {
		soft = fmt.Sprintf("%d:%d", ready.SoftState.Lead, uint64(ready.SoftState.RaftState))
	}
	hard := "none"
	if ready.HardState != nil {
		hard = oracleM4Hex(ready.HardState)
	}
	snapshot := "none"
	if ready.Snapshot != nil {
		snapshot = oracleM4Hex(ready.Snapshot)
	}
	return fmt.Sprintf(
		"soft=%s hard=%s entries=%s committed=%s messages=%s snapshot=%s read-states=%s must-sync=%t",
		soft,
		hard,
		oracleM4EntriesCanonical(ready.Entries),
		oracleM4EntriesCanonical(ready.CommittedEntries),
		oracleM6MessagesCanonical(ready.Messages),
		snapshot,
		oracleM6ReadStatesCanonical(ready.ReadStates),
		ready.MustSync,
	)
}

func oracleM7ConfStatesDetail(states []*pb.ConfState) string {
	if len(states) == 0 {
		return ""
	}
	var out strings.Builder
	out.WriteString("conf-states=[")
	for i, state := range states {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(oracleM4Hex(state))
	}
	out.WriteByte(']')
	return out.String()
}

func oracleM7PersistReady(node *oracleM7Node, ready Ready) error {
	storage := node.rn.raft.raftLog.storage.(*MemoryStorage)
	if !IsEmptyHardState(ready.HardState) {
		if err := storage.SetHardState(ready.HardState); err != nil {
			return err
		}
	}
	if !IsEmptySnap(ready.Snapshot) {
		return storage.ApplySnapshot(ready.Snapshot)
	}
	return storage.Append(ready.Entries)
}

func oracleM7PersistMessage(node *oracleM7Node, message *pb.Message) error {
	storage := node.rn.raft.raftLog.storage.(*MemoryStorage)
	state := &pb.HardState{Term: new(message.GetTerm()), Vote: new(message.GetVote()), Commit: new(message.GetCommit())}
	if !IsEmptyHardState(state) {
		if err := storage.SetHardState(state); err != nil {
			return err
		}
	}
	if !IsEmptySnap(message.GetSnapshot()) {
		return storage.ApplySnapshot(message.GetSnapshot())
	}
	return storage.Append(message.GetEntries())
}

func oracleM7ApplyEntries(node *oracleM7Node, entries []*pb.Entry) ([]*pb.ConfState, error) {
	var states []*pb.ConfState
	for _, entry := range entries {
		switch entry.GetType() {
		case pb.EntryConfChange:
			change := &pb.ConfChange{}
			if err := proto.Unmarshal(entry.GetData(), change); err != nil {
				return nil, err
			}
			states = append(states, node.rn.ApplyConfChange(change))
		case pb.EntryConfChangeV2:
			change := &pb.ConfChangeV2{}
			if err := proto.Unmarshal(entry.GetData(), change); err != nil {
				return nil, err
			}
			states = append(states, node.rn.ApplyConfChange(change))
		}
	}
	return states, nil
}

func oracleM7Argument(parts []string, index int, line string) (string, error) {
	if index >= len(parts) {
		return "", fmt.Errorf("malformed operation: %s", line)
	}
	return parts[index], nil
}

func oracleM7Number(raw, line string) (uint64, error) {
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("malformed operation: %s", line)
	}
	return value, nil
}

func oracleM7Boolean(raw, line string) (bool, error) {
	switch raw {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("malformed operation: %s", line)
	}
}

func oracleM7HeaderValue(line, prefix string) (string, error) {
	if !strings.HasPrefix(line, prefix) {
		return "", fmt.Errorf("invalid scenario header: %s", line)
	}
	return strings.TrimPrefix(line, prefix), nil
}

func oracleM7Execute(node *oracleM7Node, line string, readies map[string]Ready, messages map[string]*pb.Message) (result oracleM7Result, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			result = oracleM7Panic(recovered)
			err = nil
		}
	}()
	node.useRNG()
	parts := strings.Split(line, " ")
	command, err := oracleM7Argument(parts, 0, line)
	if err != nil {
		return result, err
	}
	switch command {
	case "tick":
		node.rn.Tick()
		return oracleM7Result{}, nil
	case "campaign":
		if err := node.rn.Campaign(); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	case "propose":
		data, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		if err := node.rn.Propose([]byte(data)); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	case "confchange":
		version, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		transitionName, err := oracleM7Argument(parts, 2, line)
		if err != nil {
			return result, err
		}
		changesText, err := oracleM7Argument(parts, 3, line)
		if err != nil {
			return result, err
		}
		transition := pb.ConfChangeTransitionAuto
		switch transitionName {
		case "auto":
		case "implicit":
			transition = pb.ConfChangeTransitionJointImplicit
		case "explicit":
			transition = pb.ConfChangeTransitionJointExplicit
		default:
			return result, fmt.Errorf("malformed operation: %s", line)
		}
		changes, err := pb.ConfChangesFromString(strings.ReplaceAll(changesText, ",", " "))
		if err != nil {
			return result, err
		}
		var change pb.ConfChangeI
		switch version {
		case "v1":
			if len(changes) != 1 || transition != pb.ConfChangeTransitionAuto {
				return result, fmt.Errorf("malformed operation: %s", line)
			}
			changeType := changes[0].GetType()
			nodeID := changes[0].GetNodeId()
			change = &pb.ConfChange{Type: &changeType, NodeId: &nodeID}
		case "v2":
			change = &pb.ConfChangeV2{Transition: &transition, Changes: changes}
		default:
			return result, fmt.Errorf("malformed operation: %s", line)
		}
		if err := node.rn.ProposeConfChange(change); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	case "step":
		typeName, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		typeValue, ok := pb.MessageType_value[typeName]
		if !ok {
			return result, fmt.Errorf("malformed operation: %s", line)
		}
		values := make([]uint64, 5)
		for i := range values {
			raw, err := oracleM7Argument(parts, i+2, line)
			if err != nil {
				return result, err
			}
			values[i], err = oracleM7Number(raw, line)
			if err != nil {
				return result, err
			}
		}
		messageType := pb.MessageType(typeValue)
		message := &pb.Message{
			Type:    &messageType,
			From:    new(values[0]),
			To:      new(node.rn.raft.id),
			Term:    new(values[1]),
			LogTerm: new(values[2]),
			Index:   new(values[3]),
			Commit:  new(values[4]),
		}
		if err := node.rn.Step(message); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	case "ready":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		ready := node.rn.Ready()
		readies[name] = ready
		return oracleM7Result{detail: "ready=" + oracleM7ReadyCanonical(ready)}, nil
	case "advance":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		ready := Ready{}
		if name != "-" {
			var ok bool
			ready, ok = readies[name]
			if !ok {
				return result, fmt.Errorf("missing Ready %s", name)
			}
		}
		node.rn.Advance(ready)
		return oracleM7Result{}, nil
	case "persist":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		ready, ok := readies[name]
		if !ok {
			return result, fmt.Errorf("missing Ready %s", name)
		}
		if err := oracleM7PersistReady(node, ready); err != nil {
			return result, err
		}
		return oracleM7Result{}, nil
	case "apply":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		ready, ok := readies[name]
		if !ok {
			return result, fmt.Errorf("missing Ready %s", name)
		}
		states, err := oracleM7ApplyEntries(node, ready.CommittedEntries)
		if err != nil {
			return result, err
		}
		return oracleM7Result{detail: oracleM7ConfStatesDetail(states)}, nil
	case "persist-message":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		index, err := oracleM7Argument(parts, 2, line)
		if err != nil {
			return result, err
		}
		messageIndex, err := oracleM7Number(index, line)
		if err != nil {
			return result, err
		}
		ready, ok := readies[name]
		if !ok {
			return result, fmt.Errorf("missing Ready %s", name)
		}
		if messageIndex >= uint64(len(ready.Messages)) {
			return result, fmt.Errorf("missing Ready message %d", messageIndex)
		}
		if err := oracleM7PersistMessage(node, ready.Messages[messageIndex]); err != nil {
			return result, err
		}
		return oracleM7Result{}, nil
	case "apply-message":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		index, err := oracleM7Argument(parts, 2, line)
		if err != nil {
			return result, err
		}
		messageIndex, err := oracleM7Number(index, line)
		if err != nil {
			return result, err
		}
		ready, ok := readies[name]
		if !ok {
			return result, fmt.Errorf("missing Ready %s", name)
		}
		if messageIndex >= uint64(len(ready.Messages)) {
			return result, fmt.Errorf("missing Ready message %d", messageIndex)
		}
		states, err := oracleM7ApplyEntries(node, ready.Messages[messageIndex].GetEntries())
		if err != nil {
			return result, err
		}
		return oracleM7Result{detail: oracleM7ConfStatesDetail(states)}, nil
	case "step-response":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		messageRaw, err := oracleM7Argument(parts, 2, line)
		if err != nil {
			return result, err
		}
		responseRaw, err := oracleM7Argument(parts, 3, line)
		if err != nil {
			return result, err
		}
		saveName, err := oracleM7Argument(parts, 4, line)
		if err != nil {
			return result, err
		}
		messageIndex, err := oracleM7Number(messageRaw, line)
		if err != nil {
			return result, err
		}
		responseIndex, err := oracleM7Number(responseRaw, line)
		if err != nil {
			return result, err
		}
		ready, ok := readies[name]
		if !ok {
			return result, fmt.Errorf("missing Ready %s", name)
		}
		if messageIndex >= uint64(len(ready.Messages)) {
			return result, fmt.Errorf("missing Ready message %d", messageIndex)
		}
		message := ready.Messages[messageIndex]
		if responseIndex >= uint64(len(message.GetResponses())) {
			return result, fmt.Errorf("missing Ready response %d", responseIndex)
		}
		response := proto.Clone(message.GetResponses()[responseIndex]).(*pb.Message)
		if saveName != "-" {
			messages[saveName] = proto.Clone(response).(*pb.Message)
		}
		if err := node.rn.Step(response); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	case "step-saved":
		name, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		message, ok := messages[name]
		if !ok {
			return result, fmt.Errorf("missing message %s", name)
		}
		if err := node.rn.Step(proto.Clone(message).(*pb.Message)); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	case "step-apply":
		termRaw, err := oracleM7Argument(parts, 1, line)
		if err != nil {
			return result, err
		}
		indexRaw, err := oracleM7Argument(parts, 2, line)
		if err != nil {
			return result, err
		}
		entryTerm, err := oracleM7Number(termRaw, line)
		if err != nil {
			return result, err
		}
		entryIndex, err := oracleM7Number(indexRaw, line)
		if err != nil {
			return result, err
		}
		messageType := pb.MsgStorageApplyResp
		message := &pb.Message{
			Type: &messageType,
			From: new(LocalApplyThread),
			To:   new(node.rn.raft.id),
			Term: new(uint64(0)),
			Entries: []*pb.Entry{{
				Term:  new(entryTerm),
				Index: new(entryIndex),
			}},
		}
		if err := node.rn.Step(message); err != nil {
			return oracleM7Error(err), nil
		}
		return oracleM7Result{}, nil
	default:
		return result, fmt.Errorf("malformed operation: %s", line)
	}
}

func oracleM7Emit(out *strings.Builder, ordinal uint64, line string, result oracleM7Result, node *oracleM7Node) {
	fmt.Fprintf(out, "op=%d operation=%s\n", ordinal, line)
	if result.detail != "" {
		fmt.Fprintf(out, "detail=%s\n", result.detail)
	}
	if result.err != "" {
		fmt.Fprintf(out, "error=%s\n", result.err)
	}
	fmt.Fprintf(out, "%s\n", oracleM7Canonical(node))
}

func OracleM7Differential(text string) (string, error) {
	lines := strings.Split(text, "\n")
	if len(lines) < 5 {
		return "", fmt.Errorf("invalid scenario header: scenario requires five header lines")
	}
	if lines[0] != "schema=bloody-raft-m7-differential-v1" {
		return "", fmt.Errorf("invalid scenario header: %s", lines[0])
	}
	scenario, err := oracleM7HeaderValue(lines[1], "scenario=")
	if err != nil {
		return "", err
	}
	seedText, err := oracleM7HeaderValue(lines[2], "seed=")
	if err != nil {
		return "", err
	}
	seed, err := oracleM7Number(seedText, lines[2])
	if err != nil {
		return "", err
	}
	peersText, err := oracleM7HeaderValue(lines[3], "peers=")
	if err != nil {
		return "", err
	}
	asyncText, err := oracleM7HeaderValue(lines[4], "async=")
	if err != nil {
		return "", err
	}
	asynchronous, err := oracleM7Boolean(asyncText, lines[4])
	if err != nil {
		return "", err
	}
	var peers []uint64
	for _, raw := range strings.Split(peersText, ",") {
		peer, err := oracleM7Number(raw, lines[3])
		if err != nil {
			return "", err
		}
		peers = append(peers, peer)
	}
	if len(peers) == 0 {
		return "", fmt.Errorf("invalid scenario header: %s", lines[3])
	}
	node := newOracleM7Node(peers, asynchronous, seed)
	var out strings.Builder
	fmt.Fprintf(&out, "schema=bloody-raft-m7-differential-v1\nscenario=%s\nseed=%d\npeers=%s\nasync=%t\n", scenario, seed, peersText, asynchronous)
	oracleM7Emit(&out, 0, "new", oracleM7Result{}, node)
	readies := make(map[string]Ready)
	messages := make(map[string]*pb.Message)
	ordinal := uint64(0)
	for _, raw := range lines[5:] {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ordinal++
		result, err := oracleM7Execute(node, line, readies, messages)
		if err != nil {
			return "", err
		}
		oracleM7Emit(&out, ordinal, line, result, node)
	}
	return out.String(), nil
}
