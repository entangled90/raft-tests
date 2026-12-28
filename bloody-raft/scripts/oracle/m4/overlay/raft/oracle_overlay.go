package raft

import (
	"encoding/hex"
	"fmt"
	"strings"

	"google.golang.org/protobuf/proto"

	pb "go.etcd.io/raft/v3/raftpb"
)

func oracleM4U64(value uint64) *uint64 {
	return &value
}

func oracleM4Bool(value bool) *bool {
	return &value
}

func oracleM4Marshal(message proto.Message) []byte {
	encoded, err := proto.Marshal(message)
	if err != nil {
		panic(err)
	}
	return encoded
}

func oracleM4Hex(message proto.Message) string {
	return hex.EncodeToString(oracleM4Marshal(message))
}

func oracleM4EntriesCanonical(entries []*pb.Entry) string {
	var out strings.Builder
	out.WriteByte('[')
	for index, entry := range entries {
		if index > 0 {
			out.WriteByte(',')
		}
		out.WriteString(oracleM4Hex(entry))
	}
	out.WriteByte(']')
	return out.String()
}

func oracleM4MemoryStorageCanonical(storage *MemoryStorage) string {
	hardState := "None"
	if storage.hardState != nil {
		hardState = oracleM4Hex(storage.hardState)
	}
	return fmt.Sprintf("hard_state=%s snapshot=%s ents=%s", hardState, oracleM4Hex(storage.snapshot), oracleM4EntriesCanonical(storage.ents))
}

func oracleM4UnstableCanonical(unstable *unstable) string {
	snapshot := "None"
	if unstable.snapshot != nil {
		snapshot = oracleM4Hex(unstable.snapshot)
	}
	return fmt.Sprintf(
		"snapshot=%s entries=%s offset=%d snapshot_in_progress=%t offset_in_progress=%d",
		snapshot,
		oracleM4EntriesCanonical(unstable.entries),
		unstable.offset,
		unstable.snapshotInProgress,
		unstable.offsetInProgress,
	)
}

func oracleM4LogCanonical(log *raftLog) string {
	return fmt.Sprintf(
		"committed=%d applied=%d applying=%d max_applying_ents_size=%d applying_ents_size=%d applying_ents_paused=%t unstable=[%s] storage=[%s]",
		log.committed,
		log.applied,
		log.applying,
		uint64(log.maxApplyingEntsSize),
		uint64(log.applyingEntsSize),
		log.applyingEntsPaused,
		oracleM4UnstableCanonical(&log.unstable),
		oracleM4MemoryStorageCanonical(log.storage.(*MemoryStorage)),
	)
}

func oracleM4Error(err error) string {
	switch err {
	case ErrCompacted:
		return "Compacted"
	case ErrUnavailable:
		return "Unavailable"
	case ErrSnapOutOfDate:
		return "SnapOutOfDate"
	case ErrSnapshotTemporarilyUnavailable:
		return "SnapshotTemporarilyUnavailable"
	default:
		return "UnexpectedStorage"
	}
}

func oracleM4PanicName(recovered any) string {
	message := fmt.Sprint(recovered)
	switch {
	case strings.Contains(message, "entries' hi("):
		return "EntriesOutOfBounds"
	case strings.Contains(message, "missing log entry"):
		return "MissingEntry"
	case strings.Contains(message, "invalid unstable.slice"), strings.Contains(message, "invalid slice"):
		return "InvalidSlice"
	case strings.HasPrefix(message, "snapshot") && strings.Contains(message, "out of bound lastindex"):
		return "SnapshotOutOfBounds"
	case strings.HasPrefix(message, "compact") && strings.Contains(message, "out of bound lastindex"):
		return "CompactOutOfBounds"
	case strings.Contains(message, "conflict with committed"):
		return "ConflictWithCommitted"
	case strings.Contains(message, "after("):
		return "AppendBeforeCommitted"
	case strings.Contains(message, "tocommit"):
		return "CommitOutOfBounds"
	case strings.Contains(message, "applied("):
		return "AppliedOutOfBounds"
	case strings.Contains(message, "applying entry size"):
		return "ApplyingSizeNotPositive"
	case strings.Contains(message, "applying("):
		return "ApplyingOutOfBounds"
	case strings.Contains(message, "got 0 entries"):
		return "EmptyScan"
	case strings.Contains(message, "out of bound"), strings.Contains(message, "index out of range"):
		return "SliceOutOfBounds"
	default:
		return "UnexpectedStorage"
	}
}

func oracleM4Run(fn func() (string, string)) (aux, err string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			aux = ""
			err = oracleM4PanicName(recovered)
		}
	}()
	return fn()
}

func oracleM4Emit(out *strings.Builder, ordinal *uint64, component, kind, err, state, aux string) {
	(*ordinal)++
	fmt.Fprintf(out, "op=%d component=%s kind=%s error=%s\n", *ordinal, component, kind, err)
	out.WriteString(state)
	if aux != "" {
		out.WriteByte(' ')
		out.WriteString(aux)
	}
	out.WriteByte('\n')
}

func oracleM4EmitStorage(out *strings.Builder, ordinal *uint64, kind, err, aux string, storage *MemoryStorage) {
	oracleM4Emit(out, ordinal, "storage", kind, err, oracleM4MemoryStorageCanonical(storage), aux)
}

func oracleM4EmitUnstable(out *strings.Builder, ordinal *uint64, kind, err, aux string, unstable *unstable) {
	oracleM4Emit(out, ordinal, "unstable", kind, err, oracleM4UnstableCanonical(unstable), aux)
}

func oracleM4EmitLog(out *strings.Builder, ordinal *uint64, kind, err, aux string, log *raftLog) {
	oracleM4Emit(out, ordinal, "log", kind, err, oracleM4LogCanonical(log), aux)
}

func oracleM4Entries(start uint64, terms ...uint64) []*pb.Entry {
	entries := make([]*pb.Entry, 0, len(terms))
	for offset, term := range terms {
		entries = append(entries, &pb.Entry{Index: oracleM4U64(start + uint64(offset)), Term: oracleM4U64(term)})
	}
	return entries
}

func oracleM4Entry(index, term uint64, data []byte) *pb.Entry {
	return &pb.Entry{Index: oracleM4U64(index), Term: oracleM4U64(term), Data: data}
}

func oracleM4Snapshot(index, term uint64) *pb.Snapshot {
	return &pb.Snapshot{Metadata: &pb.SnapshotMetadata{Index: oracleM4U64(index), Term: oracleM4U64(term)}}
}

func oracleM4ConfState(voters ...uint64) *pb.ConfState {
	return &pb.ConfState{Voters: voters}
}

func oracleM4OptionIndex(value uint64, ok bool) string {
	if ok {
		return fmt.Sprintf("Some(%d)", value)
	}
	return "None"
}

func oracleM4OptionSnapshot(snapshot *pb.Snapshot) string {
	if snapshot == nil {
		return "None"
	}
	return fmt.Sprintf("Some(%s)", oracleM4Hex(snapshot))
}

func oracleM4CoreStorage(out *strings.Builder, ordinal *uint64) {
	storage := NewMemoryStorage()
	oracleM4EmitStorage(out, ordinal, "new", "", "", storage)
	aux, err := oracleM4Run(func() (string, string) {
		if err := storage.Append(oracleM4Entries(1, 1, 2, 3)); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "append", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		term, err := storage.Term(2)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("term=%d", term), ""
	})
	oracleM4EmitStorage(out, ordinal, "term", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		term, err := storage.Term(4)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("term=%d", term), ""
	})
	oracleM4EmitStorage(out, ordinal, "term_unavailable", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		entries, err := storage.Entries(1, 4, ^uint64(0))
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(entries)), ""
	})
	oracleM4EmitStorage(out, ordinal, "entries", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		entries, err := storage.Entries(0, 2, ^uint64(0))
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(entries)), ""
	})
	oracleM4EmitStorage(out, ordinal, "entries_compacted", err, aux, storage)
	first, _ := storage.FirstIndex()
	last, _ := storage.LastIndex()
	oracleM4EmitStorage(out, ordinal, "indexes", "", fmt.Sprintf("first=%d last=%d", first, last), storage)
	aux, err = oracleM4Run(func() (string, string) {
		if err := storage.Append(oracleM4Entries(2, 9, 9)); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "append_overlap", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		if err := storage.Compact(2); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "compact", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		if err := storage.Compact(1); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "compact_stale", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		snapshot, err := storage.CreateSnapshot(2, oracleM4ConfState(1, 2), []byte("abc"))
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("snapshot=%s", oracleM4Hex(snapshot)), ""
	})
	oracleM4EmitStorage(out, ordinal, "create_snapshot", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		_, err := storage.CreateSnapshot(1, nil, nil)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "create_snapshot_stale", err, aux, storage)
	_ = storage.SetHardState(&pb.HardState{Term: oracleM4U64(5), Vote: oracleM4U64(1), Commit: oracleM4U64(2)})
	oracleM4EmitStorage(out, ordinal, "set_hard_state", "", "", storage)
	hardState, confState, _ := storage.InitialState()
	hard := "None"
	if hardState != nil {
		hard = oracleM4Hex(hardState)
	}
	oracleM4EmitStorage(out, ordinal, "initial_state", "", fmt.Sprintf("hard=%s conf=%s", hard, oracleM4Hex(confState)), storage)
	aux, err = oracleM4Run(func() (string, string) {
		if err := storage.ApplySnapshot(oracleM4Snapshot(2, 2)); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "apply_snapshot_stale", err, aux, storage)
	aux, err = oracleM4Run(func() (string, string) {
		if err := storage.ApplySnapshot(oracleM4Snapshot(3, 2)); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitStorage(out, ordinal, "apply_snapshot", err, aux, storage)
}

func oracleM4CoreUnstable(out *strings.Builder, ordinal *uint64) {
	unstable := &unstable{offset: 5, offsetInProgress: 5, logger: raftLogger}
	oracleM4EmitUnstable(out, ordinal, "new", "", "", unstable)
	aux, err := oracleM4Run(func() (string, string) {
		unstable.truncateAndAppend(oracleM4Entries(5, 1, 1))
		return "", ""
	})
	oracleM4EmitUnstable(out, ordinal, "append", err, aux, unstable)
	last, ok := unstable.maybeLastIndex()
	oracleM4EmitUnstable(out, ordinal, "maybe_last", "", "last="+oracleM4OptionIndex(last, ok), unstable)
	term, ok := unstable.maybeTerm(5)
	oracleM4EmitUnstable(out, ordinal, "maybe_term", "", "term="+oracleM4OptionIndex(term, ok), unstable)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(unstable.nextEntries())), ""
	})
	oracleM4EmitUnstable(out, ordinal, "next_entries", err, aux, unstable)
	unstable.acceptInProgress()
	oracleM4EmitUnstable(out, ordinal, "accept", "", "", unstable)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(unstable.nextEntries())), ""
	})
	oracleM4EmitUnstable(out, ordinal, "next_in_progress", err, aux, unstable)
	aux, err = oracleM4Run(func() (string, string) {
		unstable.truncateAndAppend(oracleM4Entries(7, 2))
		return "", ""
	})
	oracleM4EmitUnstable(out, ordinal, "append_after_accept", err, aux, unstable)
	unstable.stableTo(entryID{index: 6, term: 1})
	oracleM4EmitUnstable(out, ordinal, "stable_to", "", "", unstable)
	unstable.restore(oracleM4Snapshot(10, 4))
	oracleM4EmitUnstable(out, ordinal, "restore", "", "", unstable)
	first, ok := unstable.maybeFirstIndex()
	oracleM4EmitUnstable(out, ordinal, "maybe_first", "", "first="+oracleM4OptionIndex(first, ok), unstable)
	term, ok = unstable.maybeTerm(10)
	oracleM4EmitUnstable(out, ordinal, "snapshot_term", "", "term="+oracleM4OptionIndex(term, ok), unstable)
	oracleM4EmitUnstable(out, ordinal, "next_snapshot", "", "snapshot="+oracleM4OptionSnapshot(unstable.nextSnapshot()), unstable)
	unstable.acceptInProgress()
	oracleM4EmitUnstable(out, ordinal, "accept_snapshot", "", "", unstable)
	oracleM4EmitUnstable(out, ordinal, "next_snapshot_in_progress", "", "snapshot="+oracleM4OptionSnapshot(unstable.nextSnapshot()), unstable)
	unstable.stableSnapTo(10)
	oracleM4EmitUnstable(out, ordinal, "stable_snapshot", "", "", unstable)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(unstable.slice(10, 11))), ""
	})
	oracleM4EmitUnstable(out, ordinal, "slice_out_of_bounds", err, aux, unstable)
}

func oracleM4CoreLog(out *strings.Builder, ordinal *uint64) {
	storage := NewMemoryStorage()
	if err := storage.Append(oracleM4Entries(1, 1, 2)); err != nil {
		panic(err)
	}
	log := newLog(storage, raftLogger)
	oracleM4EmitLog(out, ordinal, "new", "", "", log)
	aux, err := oracleM4Run(func() (string, string) {
		log.append(oracleM4Entries(3, 3, 4)...)
		return "", ""
	})
	oracleM4EmitLog(out, ordinal, "append", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("last=%d", log.lastIndex()), ""
	})
	oracleM4EmitLog(out, ordinal, "last_index", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		term, err := log.term(3)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("term=%d", term), ""
	})
	oracleM4EmitLog(out, ordinal, "term", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("conflict=%d", log.findConflict(oracleM4Entries(3, 3, 9))), ""
	})
	oracleM4EmitLog(out, ordinal, "find_conflict", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("committed=%t", log.maybeCommit(entryID{index: 4, term: 4})), ""
	})
	oracleM4EmitLog(out, ordinal, "maybe_commit", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		log.commitTo(5)
		return "", ""
	})
	oracleM4EmitLog(out, ordinal, "commit_out_of_bounds", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(log.nextUnstableEnts())), ""
	})
	oracleM4EmitLog(out, ordinal, "next_unstable", err, aux, log)
	log.acceptUnstable()
	oracleM4EmitLog(out, ordinal, "accept_unstable", "", "", log)
	aux, err = oracleM4Run(func() (string, string) {
		if err := storage.Append(oracleM4Entries(1, 1, 2, 3, 4)); err != nil {
			return "", oracleM4Error(err)
		}
		return "", ""
	})
	oracleM4EmitLog(out, ordinal, "persist", err, aux, log)
	log.stableTo(entryID{index: 4, term: 4})
	oracleM4EmitLog(out, ordinal, "stable_to", "", "", log)
	aux, err = oracleM4Run(func() (string, string) {
		entries, err := log.slice(1, 5, noLimit)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(entries)), ""
	})
	oracleM4EmitLog(out, ordinal, "slice", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(log.nextCommittedEnts(true))), ""
	})
	oracleM4EmitLog(out, ordinal, "next_committed", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		log.acceptApplying(4, 0, true)
		return "", ""
	})
	oracleM4EmitLog(out, ordinal, "accept_applying", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		log.appliedTo(4, 0)
		return "", ""
	})
	oracleM4EmitLog(out, ordinal, "applied_to", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		last, appended := log.maybeAppend(logSlice{term: 5, prev: entryID{index: 4, term: 4}, entries: oracleM4Entries(5, 5)}, 5)
		return fmt.Sprintf("last=%d appended=%t", last, appended), ""
	})
	oracleM4EmitLog(out, ordinal, "maybe_append", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		log.maybeAppend(logSlice{term: 6, prev: entryID{}, entries: oracleM4Entries(1, 9)}, 6)
		return "", ""
	})
	oracleM4EmitLog(out, ordinal, "maybe_append_conflict", err, aux, log)
	log.restore(oracleM4Snapshot(10, 5))
	oracleM4EmitLog(out, ordinal, "restore", "", "", log)
	aux, err = oracleM4Run(func() (string, string) {
		term, err := log.term(10)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("term=%d", term), ""
	})
	oracleM4EmitLog(out, ordinal, "snapshot_term", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		term, err := log.term(9)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("term=%d", term), ""
	})
	oracleM4EmitLog(out, ordinal, "snapshot_compacted", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(log.nextCommittedEnts(true))), ""
	})
	oracleM4EmitLog(out, ordinal, "next_with_snapshot", err, aux, log)
	oracleM4EmitLog(out, ordinal, "string", "", fmt.Sprintf("string=%s", log.String()), log)
	aux, err = oracleM4Run(func() (string, string) {
		id := log.lastEntryID()
		return fmt.Sprintf("id=%d/%d", id.index, id.term), ""
	})
	oracleM4EmitLog(out, ordinal, "last_entry_id", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("up_to_date=%t", log.isUpToDate(entryID{index: 11, term: 5})), ""
	})
	oracleM4EmitLog(out, ordinal, "is_up_to_date", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		index, term := log.findConflictByTerm(10, 4)
		return fmt.Sprintf("index=%d term=%d", index, term), ""
	})
	oracleM4EmitLog(out, ordinal, "find_conflict_by_term", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		entries, err := log.entries(11, noLimit)
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(entries)), ""
	})
	oracleM4EmitLog(out, ordinal, "entries", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(log.allEntries())), ""
	})
	oracleM4EmitLog(out, ordinal, "all_entries", err, aux, log)
	hasNext := log.hasNextCommittedEnts(true)
	oracleM4EmitLog(out, ordinal, "has_next_committed", "", fmt.Sprintf("has_next=%t", hasNext), log)
	aux, err = oracleM4Run(func() (string, string) {
		return fmt.Sprintf("has_next=%t", log.hasNextUnstableEnts()), ""
	})
	oracleM4EmitLog(out, ordinal, "has_next_unstable", err, aux, log)
	hasEntries := log.hasNextOrInProgressUnstableEnts()
	oracleM4EmitLog(out, ordinal, "has_next_or_in_progress", "", fmt.Sprintf("has_entries=%t", hasEntries), log)
	oracleM4EmitLog(out, ordinal, "next_unstable_snapshot", "", "snapshot="+oracleM4OptionSnapshot(log.nextUnstableSnapshot()), log)
	hasSnapshot := log.hasNextUnstableSnapshot()
	oracleM4EmitLog(out, ordinal, "has_next_unstable_snapshot", "", fmt.Sprintf("has_snapshot=%t", hasSnapshot), log)
	aux, err = oracleM4Run(func() (string, string) {
		snapshot, err := log.snapshot()
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("snapshot=%s", oracleM4Hex(snapshot)), ""
	})
	oracleM4EmitLog(out, ordinal, "snapshot", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		var scanned []*pb.Entry
		err := log.scan(11, 11, noLimit, func(entries []*pb.Entry) error {
			scanned = append(scanned, entries...)
			return nil
		})
		if err != nil {
			return "", oracleM4Error(err)
		}
		return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(scanned)), ""
	})
	oracleM4EmitLog(out, ordinal, "scan", err, aux, log)
	aux, err = oracleM4Run(func() (string, string) {
		term, err := log.term(9)
		return fmt.Sprintf("term=%d", log.zeroTermOnOutOfBounds(term, err)), ""
	})
	oracleM4EmitLog(out, ordinal, "zero_term", err, aux, log)
	log.stableSnapTo(10)
	oracleM4EmitLog(out, ordinal, "stable_snapshot", "", "", log)
}

func oracleM4Core() string {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m4-v1\nscenario=core\nseed=0\n")
	var ordinal uint64
	oracleM4CoreStorage(&out, &ordinal)
	oracleM4CoreUnstable(&out, &ordinal)
	oracleM4CoreLog(&out, &ordinal)
	return out.String()
}

func oracleM4Roundtrip(message proto.Message, fresh func() proto.Message) (string, string) {
	encoded := oracleM4Marshal(message)
	decoded := fresh()
	if err := proto.Unmarshal(encoded, decoded); err != nil {
		panic(err)
	}
	return hex.EncodeToString(encoded), hex.EncodeToString(oracleM4Marshal(decoded))
}

func oracleM4Persistence() string {
	storage := NewMemoryStorage()
	initialConf := &pb.ConfState{Voters: []uint64{1, 2}, Learners: []uint64{3}, AutoLeave: oracleM4Bool(true)}
	initialSnapshot := &pb.Snapshot{
		Data: []byte{0, 255},
		Metadata: &pb.SnapshotMetadata{
			ConfState: initialConf,
			Index:     oracleM4U64(3),
			Term:      oracleM4U64(2),
		},
	}
	if err := storage.ApplySnapshot(initialSnapshot); err != nil {
		panic(err)
	}
	if err := storage.Append([]*pb.Entry{
		oracleM4Entry(4, 2, []byte("four")),
		oracleM4Entry(5, 3, nil),
		oracleM4Entry(6, 3, []byte{}),
	}); err != nil {
		panic(err)
	}
	if _, err := storage.CreateSnapshot(6, oracleM4ConfState(1, 2, 4), []byte("state")); err != nil {
		panic(err)
	}
	if err := storage.SetHardState(&pb.HardState{Term: oracleM4U64(7), Vote: oracleM4U64(2), Commit: oracleM4U64(6)}); err != nil {
		panic(err)
	}
	persistedSnapshot, err := storage.Snapshot()
	if err != nil {
		panic(err)
	}
	hardState, confState, err := storage.InitialState()
	if err != nil {
		panic(err)
	}
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m4-v1\nscenario=persistence\nseed=0\n")
	hard, hardRoundtrip := oracleM4Roundtrip(hardState, func() proto.Message { return &pb.HardState{} })
	fmt.Fprintf(&out, "hard_state=%s\nhard_state.roundtrip=%s\n", hard, hardRoundtrip)
	conf, confRoundtrip := oracleM4Roundtrip(confState, func() proto.Message { return &pb.ConfState{} })
	fmt.Fprintf(&out, "conf_state=%s\nconf_state.roundtrip=%s\n", conf, confRoundtrip)
	snapshot, snapshotRoundtrip := oracleM4Roundtrip(persistedSnapshot, func() proto.Message { return &pb.Snapshot{} })
	fmt.Fprintf(&out, "snapshot=%s\nsnapshot.roundtrip=%s\n", snapshot, snapshotRoundtrip)
	for index, entry := range storage.ents {
		encoded, roundtrip := oracleM4Roundtrip(entry, func() proto.Message { return &pb.Entry{} })
		fmt.Fprintf(&out, "entry.%d=%s\nentry.%d.roundtrip=%s\n", index, encoded, index, roundtrip)
	}
	fmt.Fprintf(&out, "storage=%s\n", oracleM4MemoryStorageCanonical(storage))
	return out.String()
}

func OracleM4(scenario string) (string, error) {
	switch scenario {
	case "core":
		return oracleM4Core(), nil
	case "seeded":
		return oracleM4Seeded(), nil
	case "persistence":
		return oracleM4Persistence(), nil
	default:
		return "", fmt.Errorf("unknown scenario; expected core, seeded, or persistence")
	}
}
