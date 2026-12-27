package raft

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	pb "go.etcd.io/raft/v3/raftpb"
	"go.etcd.io/raft/v3/tracker"
)

type oracleM6Reader struct {
	state  uint64
	buffer uint64
	left   uint64
}

func (r *oracleM6Reader) Read(p []byte) (int, error) {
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

type oracleM6Node struct {
	r   *raft
	rng *oracleM6Reader
}

func newOracleM6Node(id uint64, peers []uint64, preVote bool) *oracleM6Node {
	storage := NewMemoryStorage()
	err := storage.ApplySnapshot(&pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		ConfState: &pb.ConfState{Voters: peers, AutoLeave: new(false)},
	}})
	if err != nil {
		panic(err)
	}
	rng := &oracleM6Reader{state: 5489}
	cryptorand.Reader = rng
	r := newRaft(&Config{
		ID:              id,
		ElectionTick:    10,
		HeartbeatTick:   1,
		Storage:         storage,
		MaxSizePerMsg:   noLimit,
		MaxInflightMsgs: 256,
		PreVote:         preVote,
		Logger:          discardLogger,
	})
	return &oracleM6Node{r: r, rng: rng}
}

func (n *oracleM6Node) step(message *pb.Message) error {
	cryptorand.Reader = n.rng
	return n.r.Step(message)
}

func (n *oracleM6Node) tick() {
	cryptorand.Reader = n.rng
	n.r.tick()
}

func (n *oracleM6Node) resetTimeout() {
	cryptorand.Reader = n.rng
	n.r.resetRandomizedElectionTimeout()
}

func (n *oracleM6Node) restore(snapshot *pb.Snapshot) bool {
	cryptorand.Reader = n.rng
	return n.r.restore(snapshot)
}

func (n *oracleM6Node) becomeLeader() {
	cryptorand.Reader = n.rng
	n.r.becomeCandidate()
	n.r.becomeLeader()
	n.clearMessages()
}

func (n *oracleM6Node) stepConfChange(change pb.ConfChangeI) error {
	message, err := confChangeToMsg(change)
	if err != nil {
		return err
	}
	return n.step(message)
}

func (n *oracleM6Node) applyConfChange(change *pb.ConfChangeV2) *pb.ConfState {
	cryptorand.Reader = n.rng
	return n.r.applyConfChange(change)
}

func (n *oracleM6Node) clearMessages() {
	n.r.msgs = nil
	n.r.msgsAfterAppend = nil
}

func oracleM6MessagesCanonical(messages []*pb.Message) string {
	var out strings.Builder
	out.WriteByte('[')
	for i, message := range messages {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(oracleM4Hex(message))
	}
	out.WriteByte(']')
	return out.String()
}

func oracleM6ReadStatesCanonical(states []ReadState) string {
	var out strings.Builder
	out.WriteByte('[')
	for i, state := range states {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "%d:%s", state.Index, hex.EncodeToString(state.RequestCtx))
	}
	out.WriteByte(']')
	return out.String()
}

func oracleM6ReadOnlyCanonical(readOnly *readOnly) string {
	ids := make([]uint64, 0, len(readOnly.acks))
	for id := range readOnly.acks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var acks strings.Builder
	acks.WriteByte('[')
	for i, id := range ids {
		if i > 0 {
			acks.WriteByte(',')
		}
		fmt.Fprintf(&acks, "%d:%d", id, readOnly.acks[id])
	}
	acks.WriteByte(']')
	var unconfirmed strings.Builder
	unconfirmed.WriteByte('[')
	for i, request := range readOnly.unconfirmedReads {
		if i > 0 {
			unconfirmed.WriteByte(',')
		}
		fmt.Fprintf(&unconfirmed, "%d:%s", request.index, oracleM4Hex(request.req))
	}
	unconfirmed.WriteByte(']')
	return fmt.Sprintf(
		"option=%d acks=%s unconfirmed=%s confirmed=%d",
		readOnly.option,
		acks.String(),
		unconfirmed.String(),
		readOnly.confirmedReads,
	)
}

func oracleM6Canonical(node *oracleM6Node) string {
	r := node.r
	log := fmt.Sprintf(
		"committed=%d applied=%d applying=%d max_applying_ents_size=%d applying_ents_size=%d applying_ents_paused=%t unstable=[%s]",
		r.raftLog.committed,
		r.raftLog.applied,
		r.raftLog.applying,
		uint64(r.raftLog.maxApplyingEntsSize),
		uint64(r.raftLog.applyingEntsSize),
		r.raftLog.applyingEntsPaused,
		oracleM4UnstableCanonical(&r.raftLog.unstable),
	)
	return fmt.Sprintf(
		"id=%d term=%d vote=%d state=%d lead=%d lead_transferee=%d is_learner=%t election_elapsed=%d heartbeat_elapsed=%d election_timeout=%d heartbeat_timeout=%d randomized_election_timeout=%d pending_conf_index=%d uncommitted_size=%d max_msg_size=%d max_uncommitted_size=%d check_quorum=%t pre_vote=%t read_only_option=%d disable_proposal_forwarding=%t disable_conf_change_validation=%t step_down_on_removal=%t read_states=%s read_only=[%s] pending_reads=%s random_state=%d random_buffer=%d random_bytes_left=%d tracker=[%s] log=[%s] msgs=%s msgs_after_append=%s storage=[%s]",
		r.id,
		r.Term,
		r.Vote,
		uint64(r.state),
		r.lead,
		r.leadTransferee,
		r.isLearner,
		r.electionElapsed,
		r.heartbeatElapsed,
		r.electionTimeout,
		r.heartbeatTimeout,
		r.randomizedElectionTimeout,
		r.pendingConfIndex,
		uint64(r.uncommittedSize),
		uint64(r.maxMsgSize),
		uint64(r.maxUncommittedSize),
		r.checkQuorum,
		r.preVote,
		r.readOnly.option,
		r.disableProposalForwarding,
		r.disableConfChangeValidation,
		r.stepDownOnRemoval,
		oracleM6ReadStatesCanonical(r.readStates),
		oracleM6ReadOnlyCanonical(r.readOnly),
		oracleM6MessagesCanonical(r.pendingReadIndexMessages),
		node.rng.state,
		node.rng.buffer,
		node.rng.left,
		tracker.OracleM5TrackerCanonical(&r.trk),
		log,
		oracleM6MessagesCanonical(r.msgs),
		oracleM6MessagesCanonical(r.msgsAfterAppend),
		oracleM4MemoryStorageCanonical(r.raftLog.storage.(*MemoryStorage)),
	)
}

func oracleM6Emit(out *strings.Builder, ordinal uint64, operation string, node *oracleM6Node) {
	fmt.Fprintf(out, "op=%d operation=%s\n%s\n", ordinal, operation, oracleM6Canonical(node))
}

func oracleM6EmitError(out *strings.Builder, ordinal uint64, operation string, err error, node *oracleM6Node) {
	fmt.Fprintf(out, "op=%d operation=%s\nerror=%s\n%s\n", ordinal, operation, err, oracleM6Canonical(node))
}

func oracleM6Single() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=single\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1}, false)
	oracleM6Emit(&out, 1, "new", node)
	if err := node.step(&pb.Message{Type: pb.MsgHup.Enum()}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 2, "campaign", node)
	voteResponse := node.r.msgsAfterAppend[0]
	node.clearMessages()
	if err := node.step(voteResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "self_vote", node)
	appendResponse := node.r.msgsAfterAppend[0]
	node.clearMessages()
	if err := node.step(appendResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "self_append_ack", node)
	return out.String(), nil
}

func oracleM6Prevote() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=prevote\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1}, true)
	oracleM6Emit(&out, 1, "new", node)
	if err := node.step(&pb.Message{Type: pb.MsgHup.Enum()}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 2, "pre_campaign", node)
	preResponse := node.r.msgsAfterAppend[0]
	node.clearMessages()
	if err := node.step(preResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "self_pre_vote", node)
	voteResponse := node.r.msgsAfterAppend[0]
	node.clearMessages()
	if err := node.step(voteResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "self_vote", node)
	return out.String(), nil
}

func oracleM6Cluster() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=cluster\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 1, "new", node)
	if err := node.step(&pb.Message{Type: pb.MsgHup.Enum()}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 2, "campaign", node)
	voteResponse := node.r.msgsAfterAppend[0]
	node.clearMessages()
	if err := node.step(voteResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "self_vote", node)
	if err := node.step(&pb.Message{Type: pb.MsgVoteResp.Enum(), Term: new(uint64(1)), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "quorum_vote", node)
	node.clearMessages()
	node.tick()
	oracleM6Emit(&out, 5, "heartbeat_tick", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgHeartbeatResp.Enum(), Term: new(uint64(1)), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 6, "heartbeat_response", node)
	node.clearMessages()

	follower := newOracleM6Node(2, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 7, "new_follower", follower)
	if err := follower.step(&pb.Message{
		Type:    pb.MsgApp.Enum(),
		Term:    new(uint64(1)),
		From:    new(uint64(1)),
		Index:   new(uint64(0)),
		LogTerm: new(uint64(0)),
		Entries: []*pb.Entry{{Index: new(uint64(1)), Term: new(uint64(1))}},
		Commit:  new(uint64(0)),
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 8, "follower_append", follower)
	return out.String(), nil
}

func oracleM6Errors() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=errors\nseed=5489\n")
	leader := newOracleM6Node(1, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 1, "new_leader", leader)
	leader.becomeLeader()
	oracleM6Emit(&out, 2, "leader", leader)
	if err := leader.step(&pb.Message{Type: pb.MsgTransferLeader.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	leader.clearMessages()
	proposalErr := leader.step(&pb.Message{
		Type: pb.MsgProp.Enum(), From: new(uint64(1)), To: new(uint64(1)),
		Entries: []*pb.Entry{{Data: []byte("drop")}},
	})
	if proposalErr == nil {
		return "", fmt.Errorf("leader proposal unexpectedly succeeded")
	}
	oracleM6EmitError(&out, 3, "proposal_dropped", proposalErr, leader)

	follower := newOracleM6Node(2, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 4, "new_follower", follower)
	followerErr := follower.step(&pb.Message{
		Type: pb.MsgProp.Enum(), From: new(uint64(2)), To: new(uint64(2)),
		Entries: []*pb.Entry{{Data: []byte("drop")}},
	})
	if followerErr == nil {
		return "", fmt.Errorf("follower proposal unexpectedly succeeded")
	}
	oracleM6EmitError(&out, 5, "follower_proposal_dropped", followerErr, follower)
	nilErr := follower.step(nil)
	if nilErr == nil {
		return "", fmt.Errorf("nil message unexpectedly succeeded")
	}
	oracleM6EmitError(&out, 6, "nil_message", nilErr, follower)
	return out.String(), nil
}

func oracleM6Multi() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=multi\nseed=5489\n")
	one := newOracleM6Node(1, []uint64{1, 2, 3}, false)
	two := newOracleM6Node(2, []uint64{1, 2, 3}, false)
	three := newOracleM6Node(3, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 1, "new_one", one)
	oracleM6Emit(&out, 2, "new_two", two)
	oracleM6Emit(&out, 3, "new_three", three)
	if err := one.step(&pb.Message{Type: pb.MsgHup.Enum()}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "campaign", one)
	voteTwo := one.r.msgs[0]
	voteThree := one.r.msgs[1]
	selfVote := one.r.msgsAfterAppend[0]
	one.clearMessages()
	if err := two.step(voteTwo); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 5, "vote_two", two)
	twoVoteResponse := two.r.msgsAfterAppend[0]
	two.clearMessages()
	if err := three.step(voteThree); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 6, "vote_three", three)
	three.clearMessages()
	if err := one.step(selfVote); err != nil {
		return "", err
	}
	if err := one.step(twoVoteResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 7, "leader", one)
	appendTwo := one.r.msgs[0]
	appendThree := one.r.msgs[1]
	selfAppend := one.r.msgsAfterAppend[len(one.r.msgsAfterAppend)-1]
	one.clearMessages()
	if err := two.step(appendTwo); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 8, "follower_two_append", two)
	twoAppendResponse := two.r.msgsAfterAppend[0]
	two.clearMessages()
	if err := three.step(appendThree); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 9, "follower_three_append", three)
	threeAppendResponse := three.r.msgsAfterAppend[0]
	three.clearMessages()
	if err := one.step(selfAppend); err != nil {
		return "", err
	}
	if err := one.step(twoAppendResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 10, "leader_commit", one)
	commitTwo := one.r.msgs[0]
	one.clearMessages()
	if err := two.step(commitTwo); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 11, "follower_two_commit", two)
	two.clearMessages()
	if err := one.step(threeAppendResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 12, "leader_three_ack", one)
	commitThree := one.r.msgs[0]
	one.clearMessages()
	if err := three.step(commitThree); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 13, "follower_three_commit", three)
	three.clearMessages()
	if err := one.step(&pb.Message{
		Type: pb.MsgProp.Enum(), From: new(uint64(1)), To: new(uint64(1)),
		Entries: []*pb.Entry{{Data: []byte("x")}},
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 14, "proposal", one)
	proposalTwo := one.r.msgs[0]
	proposalThree := one.r.msgs[1]
	selfProposal := one.r.msgsAfterAppend[len(one.r.msgsAfterAppend)-1]
	one.clearMessages()
	if err := two.step(proposalTwo); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 15, "follower_two_proposal", two)
	twoProposalResponse := two.r.msgsAfterAppend[0]
	two.clearMessages()
	if err := three.step(proposalThree); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 16, "follower_three_proposal", three)
	threeProposalResponse := three.r.msgsAfterAppend[0]
	three.clearMessages()
	if err := one.step(selfProposal); err != nil {
		return "", err
	}
	if err := one.step(twoProposalResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 17, "proposal_commit", one)
	proposalCommitTwo := one.r.msgs[0]
	proposalCommitThree := one.r.msgs[1]
	one.clearMessages()
	if err := two.step(proposalCommitTwo); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 18, "follower_two_proposal_commit", two)
	two.clearMessages()
	if err := three.step(proposalCommitThree); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 19, "follower_three_proposal_commit", three)
	three.clearMessages()
	if err := one.step(threeProposalResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 20, "leader_three_proposal_ack", one)
	return out.String(), nil
}

func oracleM6Flow() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=flow\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1, 2}, false)
	oracleM6Emit(&out, 1, "new", node)
	node.becomeLeader()
	node.r.trk.MaxInflight = 3
	for _, id := range []uint64{1, 2} {
		node.r.trk.Progress[id].Inflights = tracker.NewInflights(3, noLimit)
	}
	node.r.trk.Progress[2].BecomeReplicate()
	oracleM6Emit(&out, 2, "flow_setup", node)
	propose := func() error {
		return node.step(&pb.Message{
			Type: pb.MsgProp.Enum(), From: new(uint64(1)), To: new(uint64(1)),
			Entries: []*pb.Entry{{Data: []byte("somedata")}},
		})
	}
	if err := propose(); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "proposal_one", node)
	node.clearMessages()
	if err := propose(); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "proposal_two", node)
	node.clearMessages()
	if err := propose(); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 5, "proposal_three", node)
	node.clearMessages()
	if err := propose(); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 6, "flow_full", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgAppResp.Enum(), From: new(uint64(2)), Index: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 7, "flow_move", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgAppResp.Enum(), From: new(uint64(2)), Index: new(uint64(1))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 8, "flow_stale", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgHeartbeatResp.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 9, "heartbeat_probe", node)
	return out.String(), nil
}

func oracleM6Transfer() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=transfer\nseed=5489\n")
	immediate := newOracleM6Node(1, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 1, "new", immediate)
	immediate.becomeLeader()
	oracleM6Emit(&out, 2, "leader", immediate)
	progress := immediate.r.trk.Progress[2]
	progress.Match = 1
	progress.Next = 2
	oracleM6Emit(&out, 3, "transfer_setup", immediate)
	if err := immediate.step(&pb.Message{Type: pb.MsgTransferLeader.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "transfer_start", immediate)
	immediate.clearMessages()
	if err := immediate.step(&pb.Message{Type: pb.MsgTransferLeader.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 5, "transfer_duplicate", immediate)
	immediate.r.electionElapsed = immediate.r.electionTimeout - 1
	immediate.tick()
	oracleM6Emit(&out, 6, "transfer_timeout", immediate)
	immediate.clearMessages()
	progress = immediate.r.trk.Progress[2]
	progress.Match = 1
	progress.Next = 2
	if err := immediate.step(&pb.Message{Type: pb.MsgTransferLeader.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 7, "transfer_restart", immediate)
	immediate.clearMessages()
	immediate.applyConfChange(&pb.ConfChangeV2{Changes: []*pb.ConfChangeSingle{{
		Type: pb.ConfChangeRemoveNode.Enum(), NodeId: new(uint64(2)),
	}}})
	oracleM6Emit(&out, 8, "transfer_removed", immediate)
	immediate.clearMessages()
	immediate.applyConfChange(&pb.ConfChangeV2{Changes: []*pb.ConfChangeSingle{{
		Type: pb.ConfChangeAddLearnerNode.Enum(), NodeId: new(uint64(2)),
	}}})
	oracleM6Emit(&out, 9, "learner_setup", immediate)
	immediate.clearMessages()
	if err := immediate.step(&pb.Message{Type: pb.MsgTransferLeader.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 10, "learner_transfer", immediate)

	slow := newOracleM6Node(1, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 11, "new_slow", slow)
	slow.becomeLeader()
	oracleM6Emit(&out, 12, "slow_leader", slow)
	if err := slow.step(&pb.Message{Type: pb.MsgTransferLeader.Enum(), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 13, "slow_start", slow)
	slow.clearMessages()
	if err := slow.step(&pb.Message{Type: pb.MsgAppResp.Enum(), From: new(uint64(2)), Index: new(uint64(1))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 14, "slow_complete", slow)
	return out.String(), nil
}

func oracleM6Membership() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=membership\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1}, false)
	oracleM6Emit(&out, 1, "new", node)
	node.becomeLeader()
	oracleM6Emit(&out, 2, "leader", node)
	change := &pb.ConfChange{Type: pb.ConfChangeAddNode.Enum(), NodeId: new(uint64(2))}
	if err := node.stepConfChange(change); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "conf_proposal", node)
	node.clearMessages()
	second := &pb.ConfChange{Type: pb.ConfChangeAddNode.Enum(), NodeId: new(uint64(3))}
	if err := node.stepConfChange(second); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "pending_conf_change", node)
	node.clearMessages()
	node.applyConfChange(change.AsV2())
	oracleM6Emit(&out, 5, "applied_conf_change", node)

	auto := newOracleM6Node(1, []uint64{1}, false)
	oracleM6Emit(&out, 6, "new_auto", auto)
	auto.becomeLeader()
	oracleM6Emit(&out, 7, "auto_leader", auto)
	enter := &pb.ConfChangeV2{
		Transition: pb.ConfChangeTransitionJointImplicit.Enum(),
		Changes: []*pb.ConfChangeSingle{{
			Type: pb.ConfChangeAddLearnerNode.Enum(), NodeId: new(uint64(2)),
		}},
	}
	if err := auto.stepConfChange(enter); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 8, "joint_proposal", auto)
	appendResponse := auto.r.msgsAfterAppend[len(auto.r.msgsAfterAppend)-1]
	auto.clearMessages()
	if err := auto.step(appendResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 9, "joint_committed", auto)
	auto.clearMessages()
	auto.applyConfChange(enter)
	oracleM6Emit(&out, 10, "joint_applied", auto)
	auto.clearMessages()
	entries, err := auto.r.raftLog.entries(2, noLimit)
	if err != nil {
		return "", err
	}
	if err := auto.step(&pb.Message{Type: pb.MsgStorageApplyResp.Enum(), Entries: entries}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 11, "auto_leave", auto)
	auto.clearMessages()
	auto.applyConfChange(&pb.ConfChangeV2{})
	oracleM6Emit(&out, 12, "auto_leave_applied", auto)
	return out.String(), nil
}

func oracleM6Snapshot() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=snapshot\nseed=5489\n")
	follower := newOracleM6Node(2, []uint64{1, 2}, false)
	oracleM6Emit(&out, 1, "new_follower", follower)
	snapshot := &pb.Snapshot{
		Data: []byte("state"),
		Metadata: &pb.SnapshotMetadata{
			Index: new(uint64(5)), Term: new(uint64(4)),
			ConfState: &pb.ConfState{Voters: []uint64{2, 1}},
		},
	}
	if err := follower.step(&pb.Message{Type: pb.MsgSnap.Enum(), Term: new(uint64(4)), From: new(uint64(1)), Snapshot: snapshot}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 2, "restore_snapshot", follower)
	follower.clearMessages()
	if err := follower.step(&pb.Message{Type: pb.MsgStorageAppendResp.Enum(), Snapshot: snapshot}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "applied_snapshot", follower)
	follower.clearMessages()
	if err := follower.step(&pb.Message{
		Type: pb.MsgSnap.Enum(), Term: new(uint64(4)), From: new(uint64(1)),
		Snapshot: &pb.Snapshot{Metadata: &pb.SnapshotMetadata{
			Index: new(uint64(4)), Term: new(uint64(4)), ConfState: &pb.ConfState{Voters: []uint64{1, 2}},
		}},
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "stale_snapshot", follower)

	leader := newOracleM6Node(1, []uint64{1, 2}, false)
	oracleM6Emit(&out, 5, "new_leader", leader)
	leaderSnapshot := &pb.Snapshot{Metadata: &pb.SnapshotMetadata{
		Index: new(uint64(11)), Term: new(uint64(11)), ConfState: &pb.ConfState{Voters: []uint64{1, 2}},
	}}
	leader.restore(leaderSnapshot)
	oracleM6Emit(&out, 6, "restore_for_leader", leader)
	leader.becomeLeader()
	oracleM6Emit(&out, 7, "leader", leader)
	progress := leader.r.trk.Progress[2]
	progress.Next = 1
	progress.BecomeSnapshot(11)
	oracleM6Emit(&out, 8, "snapshot_progress", leader)
	if err := leader.step(&pb.Message{Type: pb.MsgSnapStatus.Enum(), From: new(uint64(2)), Reject: new(false)}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 9, "snapshot_success", leader)
	leader.clearMessages()
	progress = leader.r.trk.Progress[2]
	progress.Next = 1
	progress.BecomeSnapshot(11)
	if err := leader.step(&pb.Message{Type: pb.MsgSnapStatus.Enum(), From: new(uint64(2)), Reject: new(true)}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 10, "snapshot_failure", leader)
	leader.clearMessages()
	progress = leader.r.trk.Progress[2]
	progress.Next = 1
	progress.BecomeSnapshot(11)
	if err := leader.step(&pb.Message{Type: pb.MsgAppResp.Enum(), From: new(uint64(2)), Index: new(uint64(11))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 11, "snapshot_abort", leader)
	return out.String(), nil
}

func oracleM6Read() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=read\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1, 2, 3}, false)
	oracleM6Emit(&out, 1, "new", node)
	if err := node.step(&pb.Message{Type: pb.MsgHup.Enum()}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 2, "campaign", node)
	selfVote := node.r.msgsAfterAppend[0]
	node.clearMessages()
	if err := node.step(selfVote); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "self_vote", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgVoteResp.Enum(), Term: new(uint64(1)), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "leader", node)
	appendResponse := node.r.msgsAfterAppend[len(node.r.msgsAfterAppend)-1]
	node.clearMessages()
	if err := node.step(&pb.Message{
		Type:    pb.MsgReadIndex.Enum(),
		From:    new(uint64(1)),
		Entries: []*pb.Entry{{Data: []byte("pending")}},
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 5, "pending_read", node)
	if err := node.step(appendResponse); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 6, "self_append_ack", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgAppResp.Enum(), Term: new(uint64(1)), From: new(uint64(2)), Index: new(uint64(1))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 7, "quorum_commit_release", node)
	node.clearMessages()
	if err := node.step(&pb.Message{
		Type: pb.MsgHeartbeatResp.Enum(), Term: new(uint64(1)), From: new(uint64(2)),
		Context: []byte{1, 0, 0, 0, 0, 0, 0, 0},
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 8, "local_read_confirmed", node)
	node.clearMessages()
	if err := node.step(&pb.Message{
		Type:    pb.MsgReadIndex.Enum(),
		From:    new(uint64(2)),
		Entries: []*pb.Entry{{Data: []byte("remote")}},
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 9, "remote_read", node)
	node.clearMessages()
	if err := node.step(&pb.Message{
		Type: pb.MsgHeartbeatResp.Enum(), Term: new(uint64(1)), From: new(uint64(2)),
		Context: []byte{2, 0, 0, 0, 0, 0, 0, 0},
	}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 10, "remote_read_confirmed", node)
	return out.String(), nil
}

func oracleM6Terms() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=terms\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1, 2}, false)
	oracleM6Emit(&out, 1, "new", node)
	if err := node.step(&pb.Message{Type: pb.MsgPreVote.Enum(), Term: new(uint64(3)), From: new(uint64(2)), Index: new(uint64(0)), LogTerm: new(uint64(0))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 2, "future_pre_vote", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgVote.Enum(), Term: new(uint64(3)), From: new(uint64(2)), Index: new(uint64(0)), LogTerm: new(uint64(0))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 3, "higher_vote", node)
	node.clearMessages()
	if err := node.step(&pb.Message{Type: pb.MsgPreVote.Enum(), Term: new(uint64(2)), From: new(uint64(2))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 4, "stale_pre_vote", node)
	node.clearMessages()

	leased := newOracleM6Node(1, []uint64{1, 2}, false)
	leased.r.checkQuorum = true
	leased.r.Term = 2
	leased.r.lead = 2
	leased.r.electionElapsed = 0
	oracleM6Emit(&out, 5, "leased_setup", leased)
	if err := leased.step(&pb.Message{Type: pb.MsgVote.Enum(), Term: new(uint64(3)), From: new(uint64(2)), Index: new(uint64(0)), LogTerm: new(uint64(0))}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 6, "lease_ignores_vote", leased)
	if err := leased.step(&pb.Message{Type: pb.MsgVote.Enum(), Term: new(uint64(3)), From: new(uint64(2)), Index: new(uint64(0)), LogTerm: new(uint64(0)), Context: []byte(campaignTransfer)}); err != nil {
		return "", err
	}
	oracleM6Emit(&out, 7, "transfer_context_force", leased)
	return out.String(), nil
}

func oracleM6Random() (string, error) {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m6-v1\nscenario=random\nseed=5489\n")
	node := newOracleM6Node(1, []uint64{1}, false)
	oracleM6Emit(&out, 1, "new", node)
	for i := 0; i < 32; i++ {
		node.resetTimeout()
		oracleM6Emit(&out, uint64(i+2), "reset_timeout", node)
	}
	return out.String(), nil
}

func OracleM6(scenario string) (string, error) {
	switch scenario {
	case "single":
		return oracleM6Single()
	case "prevote":
		return oracleM6Prevote()
	case "cluster":
		return oracleM6Cluster()
	case "errors":
		return oracleM6Errors()
	case "multi":
		return oracleM6Multi()
	case "flow":
		return oracleM6Flow()
	case "transfer":
		return oracleM6Transfer()
	case "membership":
		return oracleM6Membership()
	case "snapshot":
		return oracleM6Snapshot()
	case "read":
		return oracleM6Read()
	case "terms":
		return oracleM6Terms()
	case "random":
		return oracleM6Random()
	default:
		return "", fmt.Errorf("unknown scenario; expected single, prevote, cluster, errors, multi, flow, transfer, membership, snapshot, read, terms, or random")
	}
}
