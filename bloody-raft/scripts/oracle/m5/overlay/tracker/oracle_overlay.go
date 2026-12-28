package tracker

import (
	"fmt"
	"slices"
	"strings"

	"go.etcd.io/raft/v3/quorum"
	pb "go.etcd.io/raft/v3/raftpb"
)

func oracleM5InflightsCanonical(in *Inflights) string {
	var out strings.Builder
	fmt.Fprintf(&out, "start=%d count=%d bytes=%d size=%d max_bytes=%d buffer=", in.start, in.count, in.bytes, in.size, in.maxBytes)
	for i, flight := range in.buffer {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "%d:%d", flight.index, flight.bytes)
	}
	return out.String()
}

func oracleM5ProgressCanonical(pr *Progress) string {
	return fmt.Sprintf(
		"match=%d next=%d sent_commit=%d state=%d pending_snapshot=%d recent_active=%t msg_app_flow_paused=%t is_learner=%t inflights=[%s]",
		pr.Match,
		pr.Next,
		pr.sentCommit,
		uint64(pr.State),
		pr.PendingSnapshot,
		pr.RecentActive,
		pr.MsgAppFlowPaused,
		pr.IsLearner,
		oracleM5InflightsCanonical(pr.Inflights),
	)
}

func oracleM5ConfigCanonical(config Config) string {
	learners := ""
	if config.Learners != nil {
		learners = quorum.MajorityConfig(config.Learners).String()
	}
	learnersNext := ""
	if config.LearnersNext != nil {
		learnersNext = quorum.MajorityConfig(config.LearnersNext).String()
	}
	return fmt.Sprintf(
		"voters=%s auto_leave=%t learners_present=%t learners=%s learners_next_present=%t learners_next=%s",
		config.Voters.String(),
		config.AutoLeave,
		config.Learners != nil,
		learners,
		config.LearnersNext != nil,
		learnersNext,
	)
}

func OracleM5TrackerCanonical(tracker *ProgressTracker) string {
	var out strings.Builder
	fmt.Fprintf(
		&out,
		"config=[%s] max_inflight=%d max_inflight_bytes=%d progress=[",
		oracleM5ConfigCanonical(tracker.Config),
		tracker.MaxInflight,
		tracker.MaxInflightBytes,
	)
	ids := make([]uint64, 0, len(tracker.Progress))
	for id := range tracker.Progress {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for i, id := range ids {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "%d:[%s]", id, oracleM5ProgressCanonical(tracker.Progress[id]))
	}
	out.WriteString("] votes=[")
	voteIDs := make([]uint64, 0, len(tracker.Votes))
	for id := range tracker.Votes {
		voteIDs = append(voteIDs, id)
	}
	slices.Sort(voteIDs)
	for i, id := range voteIDs {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "%d:%t", id, tracker.Votes[id])
	}
	out.WriteByte(']')
	return out.String()
}

func oracleM5VecString(values []uint64) string {
	var out strings.Builder
	out.WriteByte('[')
	for i, value := range values {
		if i > 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "%d", value)
	}
	out.WriteByte(']')
	return out.String()
}

func OracleM5ConfStateCanonical(state *pb.ConfState) string {
	autoLeave := "None"
	if state.AutoLeave != nil {
		autoLeave = fmt.Sprintf("Some(%t)", *state.AutoLeave)
	}
	return fmt.Sprintf(
		"conf_state=voters=%s voters_outgoing=%s learners=%s learners_next=%s auto_leave=%s",
		oracleM5VecString(state.Voters),
		oracleM5VecString(state.VotersOutgoing),
		oracleM5VecString(state.Learners),
		oracleM5VecString(state.LearnersNext),
		autoLeave,
	)
}
