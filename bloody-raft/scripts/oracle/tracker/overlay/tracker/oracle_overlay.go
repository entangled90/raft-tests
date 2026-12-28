package tracker

import (
	"fmt"
	"slices"
	"strings"

	"go.etcd.io/raft/v3/quorum"
	pb "go.etcd.io/raft/v3/raftpb"
)

const oracleM3Seed = uint64(5489)

type oracleM3Random struct {
	state uint64
}

func (r *oracleM3Random) next() uint64 {
	r.state += 11400714819323198485
	z := r.state
	z = (z ^ (z >> 30)) * 13787848793156543127
	z = (z ^ (z >> 27)) * 10949769294214867729
	return z ^ (z >> 31)
}

func oracleM3PanicName(recovered any) string {
	message := fmt.Sprint(recovered)
	switch {
	case strings.Contains(message, "cannot add into a Full inflights"):
		return "InflightsFull"
	case strings.Contains(message, "sending append in unhandled state"):
		return "UnhandledState"
	case strings.Contains(message, "unexpected state"):
		return "UnexpectedState"
	default:
		return "UnexpectedState"
	}
}

func oracleM3Call(fn func()) (err string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = oracleM3PanicName(recovered)
		}
	}()
	fn()
	return ""
}

func oracleM3StateString(state StateType) (text, err string) {
	defer func() {
		if recover() != nil {
			text = ""
			err = "InvalidStateType"
		}
	}()
	return state.String(), ""
}

func oracleM3InflightsCanonical(in *Inflights) string {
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

func oracleM3ProgressCanonical(pr *Progress) string {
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
		oracleM3InflightsCanonical(pr.Inflights),
	)
}

func oracleM3ConfigCanonical(config Config) string {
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

func oracleM3TrackerCanonical(tracker *ProgressTracker) string {
	var out strings.Builder
	fmt.Fprintf(
		&out,
		"config=[%s] max_inflight=%d max_inflight_bytes=%d progress=[",
		oracleM3ConfigCanonical(tracker.Config),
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
		fmt.Fprintf(&out, "%d:[%s]", id, oracleM3ProgressCanonical(tracker.Progress[id]))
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

func oracleM3VecString(values []uint64) string {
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

func oracleM3OptionVecString(values []uint64) string {
	if values == nil {
		return "None"
	}
	return fmt.Sprintf("Some(%s)", oracleM3VecString(values))
}

func oracleM3ConfStateCanonical(state *pb.ConfState) string {
	autoLeave := "None"
	if state.AutoLeave != nil {
		autoLeave = fmt.Sprintf("Some(%t)", *state.AutoLeave)
	}
	return fmt.Sprintf(
		"conf_state=voters=%s voters_outgoing=%s learners=%s learners_next=%s auto_leave=%s",
		oracleM3VecString(state.Voters),
		oracleM3VecString(state.VotersOutgoing),
		oracleM3VecString(state.Learners),
		oracleM3VecString(state.LearnersNext),
		autoLeave,
	)
}

func oracleM3TallyCanonical(tracker *ProgressTracker) string {
	granted, rejected, result := tracker.TallyVotes()
	resultName := "VotePending"
	switch result {
	case quorum.VoteLost:
		resultName = "VoteLost"
	case quorum.VoteWon:
		resultName = "VoteWon"
	}
	return fmt.Sprintf("tally=granted=%d rejected=%d result=%s", granted, rejected, resultName)
}

func oracleM3Emit(out *strings.Builder, ordinal uint64, kind, err, state string) {
	fmt.Fprintf(out, "op=%d kind=%s error=%s\n%s\n", ordinal, kind, err, state)
}

func oracleM3Set(ids ...uint64) map[uint64]struct{} {
	values := make(map[uint64]struct{}, len(ids))
	for _, id := range ids {
		values[id] = struct{}{}
	}
	return values
}

func oracleM3Joint(first, second []uint64) quorum.JointConfig {
	return quorum.JointConfig{
		quorum.MajorityConfig(oracleM3Set(first...)),
		quorum.MajorityConfig(oracleM3Set(second...)),
	}
}

func oracleM3AddProgress(tracker *ProgressTracker, id, match uint64, learner, active bool) {
	tracker.Progress[id] = &Progress{
		Match:        match,
		Next:         match + 1,
		RecentActive: active,
		IsLearner:    learner,
		Inflights:    NewInflights(tracker.MaxInflight, tracker.MaxInflightBytes),
	}
}

func oracleM3Core() string {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m3-v1\nscenario=core\nseed=0\n")
	var ordinal uint64

	inflights := NewInflights(3, 100)
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.new", "", oracleM3InflightsCanonical(inflights))
	err := oracleM3Call(func() { inflights.Add(1, 60) })
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.add", err, oracleM3InflightsCanonical(inflights))
	err = oracleM3Call(func() { inflights.Add(2, 50) })
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.add", err, oracleM3InflightsCanonical(inflights))
	err = oracleM3Call(func() { inflights.Add(3, 1) })
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.add_full", err, oracleM3InflightsCanonical(inflights))
	inflights.FreeLE(1)
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.free_le", "", oracleM3InflightsCanonical(inflights))
	err = oracleM3Call(func() { inflights.Add(3, 20) })
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.add_wrapped", err, oracleM3InflightsCanonical(inflights))
	inflights.FreeLE(99)
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.free_all", "", oracleM3InflightsCanonical(inflights))
	err = oracleM3Call(func() { inflights.Add(4, 10) })
	cloned := inflights.Clone()
	inflights.FreeLE(4)
	ordinal++
	oracleM3Emit(
		&out,
		ordinal,
		"inflights.clone",
		err,
		fmt.Sprintf("original=[%s] clone=[%s]", oracleM3InflightsCanonical(inflights), oracleM3InflightsCanonical(cloned)),
	)
	inflights.reset()
	ordinal++
	oracleM3Emit(&out, ordinal, "inflights.reset", "", oracleM3InflightsCanonical(inflights))

	progress := &Progress{Match: 1, Next: 2, Inflights: NewInflights(2, 0)}
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.new", "", oracleM3ProgressCanonical(progress))
	err = oracleM3Call(func() { progress.SentEntries(2, 20) })
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.probe_sent", err, oracleM3ProgressCanonical(progress))
	updated := progress.MaybeUpdate(3)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.maybe_update", "", fmt.Sprintf("%s updated=%t", oracleM3ProgressCanonical(progress), updated))
	progress.BecomeReplicate()
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.become_replicate", "", oracleM3ProgressCanonical(progress))
	err = oracleM3Call(func() { progress.SentEntries(2, 50) })
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.replicate_sent", err, oracleM3ProgressCanonical(progress))
	canBump := progress.CanBumpCommit(5)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.can_bump_commit", "", fmt.Sprintf("%s can_bump=%t", oracleM3ProgressCanonical(progress), canBump))
	progress.SentCommit(4)
	canBump = progress.CanBumpCommit(5)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.sent_commit", "", fmt.Sprintf("%s can_bump=%t", oracleM3ProgressCanonical(progress), canBump))
	decremented := progress.MaybeDecrTo(5, 2)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.replicate_decr", "", fmt.Sprintf("%s decremented=%t", oracleM3ProgressCanonical(progress), decremented))
	progress.BecomeSnapshot(10)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.become_snapshot", "", oracleM3ProgressCanonical(progress))
	err = oracleM3Call(func() { progress.SentEntries(1, 1) })
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.snapshot_sent", err, oracleM3ProgressCanonical(progress))
	progress.BecomeProbe()
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.snapshot_become_probe", "", oracleM3ProgressCanonical(progress))
	decremented = progress.MaybeDecrTo(10, 2)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.probe_decr", "", fmt.Sprintf("%s decremented=%t", oracleM3ProgressCanonical(progress), decremented))
	progress.IsLearner = true
	progress.RecentActive = false
	text, _ := oracleM3CallWithString(progress.String)
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.string", "", fmt.Sprintf("%s string=[%s]", oracleM3ProgressCanonical(progress), text))
	_, err = oracleM3StateString(StateType(99))
	ordinal++
	oracleM3Emit(&out, ordinal, "progress.invalid_state", err, "state=99")

	tracker := MakeProgressTracker(17, 1024)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.new", "", oracleM3TrackerCanonical(&tracker))
	tracker.Config = Config{
		Voters:       oracleM3Joint([]uint64{1, 2, 3}, []uint64{2, 3, 4}),
		AutoLeave:    true,
		Learners:     oracleM3Set(5),
		LearnersNext: oracleM3Set(6),
	}
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.configure", "", oracleM3TrackerCanonical(&tracker))
	ordinal++
	oracleM3Emit(
		&out,
		ordinal,
		"tracker.conf_state",
		"",
		fmt.Sprintf("%s %s", oracleM3ConfStateCanonical(tracker.ConfState()), oracleM3TrackerCanonical(&tracker)),
	)
	oracleM3AddProgress(&tracker, 3, 30, false, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.add_3", "", oracleM3TrackerCanonical(&tracker))
	oracleM3AddProgress(&tracker, 1, 10, false, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.add_1", "", oracleM3TrackerCanonical(&tracker))
	oracleM3AddProgress(&tracker, 2, 20, false, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.add_2", "", oracleM3TrackerCanonical(&tracker))
	oracleM3AddProgress(&tracker, 4, 40, false, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.add_4", "", oracleM3TrackerCanonical(&tracker))
	oracleM3AddProgress(&tracker, 5, 50, true, false)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.add_learner", "", oracleM3TrackerCanonical(&tracker))
	committed := tracker.Committed()
	active := tracker.QuorumActive()
	singleton := tracker.IsSingleton()
	ordinal++
	oracleM3Emit(
		&out,
		ordinal,
		"tracker.views",
		"",
		fmt.Sprintf("%s committed=%d quorum_active=%t is_singleton=%t", oracleM3TrackerCanonical(&tracker), committed, active, singleton),
	)
	ordinal++
	oracleM3Emit(
		&out,
		ordinal,
		"tracker.nodes",
		"",
		fmt.Sprintf(
			"%s voter_nodes=%s learner_nodes=%s",
			oracleM3TrackerCanonical(&tracker),
			oracleM3VecString(tracker.VoterNodes()),
			oracleM3OptionVecString(tracker.LearnerNodes()),
		),
	)
	visited := make([]uint64, 0, len(tracker.Progress))
	tracker.Visit(func(id uint64, pr *Progress) { visited = append(visited, id) })
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.visit", "", fmt.Sprintf("%s visited=%s", oracleM3TrackerCanonical(&tracker), oracleM3VecString(visited)))
	pr, modified := tracker.Progress[2]
	if modified {
		pr.Match = 25
	}
	committed = tracker.Committed()
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.modify", "", fmt.Sprintf("%s modified=%t committed=%d", oracleM3TrackerCanonical(&tracker), modified, committed))

	tracker.RecordVote(1, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.vote_1_grant", "", oracleM3TrackerCanonical(&tracker))
	tracker.RecordVote(1, false)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.vote_1_first_wins", "", oracleM3TrackerCanonical(&tracker))
	tracker.RecordVote(2, false)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.vote_2_reject", "", oracleM3TrackerCanonical(&tracker))
	tracker.RecordVote(3, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.vote_3_grant", "", oracleM3TrackerCanonical(&tracker))
	tracker.RecordVote(5, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.vote_learner", "", oracleM3TrackerCanonical(&tracker))
	tracker.RecordVote(99, true)
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.vote_removed", "", oracleM3TrackerCanonical(&tracker))
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.tally", "", fmt.Sprintf("%s %s", oracleM3TrackerCanonical(&tracker), oracleM3TallyCanonical(&tracker)))
	tracker.ResetVotes()
	ordinal++
	oracleM3Emit(&out, ordinal, "tracker.reset_votes", "", fmt.Sprintf("%s %s", oracleM3TrackerCanonical(&tracker), oracleM3TallyCanonical(&tracker)))
	clonedConfig := tracker.Config.Clone()
	ordinal++
	oracleM3Emit(
		&out,
		ordinal,
		"tracker.config_clone",
		"",
		fmt.Sprintf("original=[%s] clone=[%s]", oracleM3ConfigCanonical(tracker.Config), oracleM3ConfigCanonical(clonedConfig)),
	)
	return out.String()
}

func oracleM3CallWithString(fn func() string) (text, err string) {
	err = oracleM3Call(func() { text = fn() })
	return text, err
}

func oracleM3SeededInflights(out *strings.Builder, random *oracleM3Random, ordinal *uint64) {
	inflights := NewInflights(5, 250)
	nextIndex := uint64(1)
	for step := uint64(0); step < 64; step++ {
		operation := random.next() % 10
		err := ""
		kind := "inflights.add"
		if operation < 6 {
			bytes := random.next() % 80
			err = oracleM3Call(func() { inflights.Add(nextIndex, bytes) })
			if err == "" {
				nextIndex++
			}
		} else if operation < 9 {
			kind = "inflights.free_le"
			to := uint64(0)
			if nextIndex != 0 {
				to = random.next() % nextIndex
			}
			inflights.FreeLE(to)
		} else {
			kind = "inflights.reset"
			inflights.reset()
		}
		*ordinal++
		oracleM3Emit(out, *ordinal, kind, err, fmt.Sprintf("%s step=%d", oracleM3InflightsCanonical(inflights), step))
	}
}

func oracleM3SeededProgress(out *strings.Builder, random *oracleM3Random, ordinal *uint64) {
	progress := &Progress{Next: 1, Inflights: NewInflights(3, 100)}
	for step := uint64(0); step < 64; step++ {
		operation := random.next() % 10
		err := ""
		kind := "progress.maybe_update"
		detail := ""
		switch {
		case operation == 0:
			index := progress.Match + random.next()%6
			updated := progress.MaybeUpdate(index)
			detail = fmt.Sprintf("updated=%t", updated)
		case operation == 1:
			kind = "progress.maybe_decr_to"
			rejected := progress.Next - 1
			hint := random.next() % 6
			updated := progress.MaybeDecrTo(rejected, hint)
			detail = fmt.Sprintf("updated=%t", updated)
		case operation == 2:
			kind = "progress.become_probe"
			progress.BecomeProbe()
		case operation == 3:
			kind = "progress.become_replicate"
			progress.BecomeReplicate()
		case operation == 4:
			kind = "progress.become_snapshot"
			snapshot := progress.Next + random.next()%6
			progress.BecomeSnapshot(snapshot)
		case operation < 7:
			kind = "progress.sent_entries"
			entries := int(random.next() % 4)
			bytes := random.next() % 60
			err = oracleM3Call(func() { progress.SentEntries(entries, bytes) })
		case operation == 7:
			kind = "progress.sent_commit"
			progress.SentCommit(random.next() % 20)
		case operation == 8:
			kind = "progress.can_bump_commit"
			index := random.next() % 20
			canBump := progress.CanBumpCommit(index)
			detail = fmt.Sprintf("can_bump=%t", canBump)
		default:
			kind = "progress.reset_state"
			progress.ResetState(StateType(random.next() % 3))
		}
		*ordinal++
		oracleM3Emit(out, *ordinal, kind, err, fmt.Sprintf("%s step=%d %s", oracleM3ProgressCanonical(progress), step, detail))
	}
}

func oracleM3SeededTracker(out *strings.Builder, random *oracleM3Random, ordinal *uint64) {
	tracker := MakeProgressTracker(7, 128)
	tracker.Config = Config{
		Voters:       oracleM3Joint([]uint64{1, 2, 3}, []uint64{2, 3, 4}),
		AutoLeave:    true,
		Learners:     oracleM3Set(5),
		LearnersNext: oracleM3Set(6),
	}
	for id := uint64(1); id < 6; id++ {
		oracleM3AddProgress(&tracker, id, id*10, id == 5, true)
	}
	for step := uint64(0); step < 64; step++ {
		operation := random.next() % 10
		kind := "tracker.record_vote"
		detail := ""
		switch {
		case operation < 4:
			id := 1 + random.next()%6
			vote := random.next()%2 == 1
			tracker.RecordVote(id, vote)
			detail = fmt.Sprintf("id=%d vote=%t", id, vote)
		case operation == 4:
			kind = "tracker.modify"
			id := 1 + random.next()%5
			match := random.next() % 50
			active := random.next()%2 == 1
			pr, modified := tracker.Progress[id]
			if modified {
				pr.Match = match
				pr.Next = match + 1
				pr.RecentActive = active
			}
			detail = fmt.Sprintf("id=%d match=%d active=%t modified=%t", id, match, active, modified)
		case operation == 5:
			kind = "tracker.committed"
			detail = fmt.Sprintf("committed=%d", tracker.Committed())
		case operation == 6:
			kind = "tracker.quorum_active"
			detail = fmt.Sprintf("quorum_active=%t", tracker.QuorumActive())
		case operation == 7:
			kind = "tracker.tally"
			detail = oracleM3TallyCanonical(&tracker)
		case operation == 8:
			kind = "tracker.conf_state"
			detail = oracleM3ConfStateCanonical(tracker.ConfState())
		default:
			kind = "tracker.reset_votes"
			tracker.ResetVotes()
		}
		*ordinal++
		oracleM3Emit(out, *ordinal, kind, "", fmt.Sprintf("%s step=%d %s", oracleM3TrackerCanonical(&tracker), step, detail))
	}
}

func oracleM3Seeded() string {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m3-v1\nscenario=seeded\nseed=5489\n")
	random := &oracleM3Random{state: oracleM3Seed}
	var ordinal uint64
	oracleM3SeededInflights(&out, random, &ordinal)
	oracleM3SeededProgress(&out, random, &ordinal)
	oracleM3SeededTracker(&out, random, &ordinal)
	return out.String()
}

func OracleM3(scenario string) (string, error) {
	switch scenario {
	case "core":
		return oracleM3Core(), nil
	case "seeded":
		return oracleM3Seeded(), nil
	default:
		return "", fmt.Errorf("unknown scenario; expected core or seeded")
	}
}
