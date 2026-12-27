package raft

import (
	"fmt"
	"strings"

	pb "go.etcd.io/raft/v3/raftpb"
)

type oracleM4Random struct {
	state uint64
}

func (random *oracleM4Random) next() uint64 {
	random.state += 11400714819323198485
	z := random.state
	z = (z ^ (z >> 30)) * 13787848793156543127
	z = (z ^ (z >> 27)) * 10949769294214867729
	return z ^ (z >> 31)
}

func oracleM4RandomStart(random *oracleM4Random, nextIndex uint64) uint64 {
	if nextIndex <= 1 {
		return 1
	}
	return 1 + random.next()%(nextIndex-1)
}

func oracleM4RandomEntries(random *oracleM4Random, start uint64) ([]*pb.Entry, uint64) {
	count := 1 + random.next()%2
	firstTerm := random.next() % 6
	terms := make([]uint64, 0, count)
	for offset := uint64(0); offset < count; offset++ {
		terms = append(terms, firstTerm+offset)
	}
	return oracleM4Entries(start, terms...), count
}

func oracleM4SeededStorage(out *strings.Builder, random *oracleM4Random, ordinal *uint64) {
	storage := NewMemoryStorage()
	if err := storage.Append(oracleM4Entries(1, 1, 2, 3)); err != nil {
		panic(err)
	}
	nextIndex, _ := storage.LastIndex()
	nextIndex++
	for step := uint64(0); step < 24; step++ {
		operation := random.next() % 8
		kind := "append"
		err := ""
		aux := ""
		switch operation {
		case 0:
			generated, count := oracleM4RandomEntries(random, nextIndex)
			start := nextIndex
			aux = fmt.Sprintf("start=%d count=%d", start, count)
			_, err = oracleM4Run(func() (string, string) {
				if err := storage.Append(generated); err != nil {
					return "", oracleM4Error(err)
				}
				return "", ""
			})
			if err == "" {
				nextIndex += count
			}
		case 1:
			kind = "append_overlap"
			start := oracleM4RandomStart(random, nextIndex)
			generated, count := oracleM4RandomEntries(random, start)
			aux = fmt.Sprintf("start=%d count=%d", start, count)
			_, err = oracleM4Run(func() (string, string) {
				if err := storage.Append(generated); err != nil {
					return "", oracleM4Error(err)
				}
				return "", ""
			})
			nextIndex, _ = storage.LastIndex()
			nextIndex++
		case 2:
			kind = "term"
			index := random.next() % (nextIndex + 2)
			aux, err = oracleM4Run(func() (string, string) {
				term, err := storage.Term(index)
				if err != nil {
					return "", oracleM4Error(err)
				}
				return fmt.Sprintf("term=%d", term), ""
			})
		case 3:
			kind = "entries"
			lo := 1 + random.next()%nextIndex
			hi := lo + random.next()%3
			maxSize := random.next() % 40
			aux, err = oracleM4Run(func() (string, string) {
				entries, err := storage.Entries(lo, hi, maxSize)
				if err != nil {
					return "", oracleM4Error(err)
				}
				return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(entries)), ""
			})
		case 4:
			kind = "compact"
			index := random.next() % (nextIndex + 1)
			aux = fmt.Sprintf("index=%d", index)
			_, err = oracleM4Run(func() (string, string) {
				if err := storage.Compact(index); err != nil {
					return "", oracleM4Error(err)
				}
				return "", ""
			})
		case 5:
			kind = "create_snapshot"
			index := random.next() % (nextIndex + 1)
			aux, err = oracleM4Run(func() (string, string) {
				snapshot, err := storage.CreateSnapshot(index, oracleM4ConfState(1, 2), []byte("s"))
				if err != nil {
					return "", oracleM4Error(err)
				}
				return fmt.Sprintf("snapshot=%s", oracleM4Hex(snapshot)), ""
			})
		case 6:
			kind = "apply_snapshot"
			index := random.next() % (nextIndex + 1)
			term := random.next() % 6
			aux = fmt.Sprintf("index=%d term=%d", index, term)
			_, err = oracleM4Run(func() (string, string) {
				if err := storage.ApplySnapshot(oracleM4Snapshot(index, term)); err != nil {
					return "", oracleM4Error(err)
				}
				return "", ""
			})
			nextIndex, _ = storage.LastIndex()
			nextIndex++
		default:
			kind = "set_hard_state"
			term := random.next() % 10
			vote := random.next() % 4
			commit := random.next() % (nextIndex + 1)
			aux = fmt.Sprintf("term=%d vote=%d commit=%d", term, vote, commit)
			_ = storage.SetHardState(&pb.HardState{Term: oracleM4U64(term), Vote: oracleM4U64(vote), Commit: oracleM4U64(commit)})
		}
		oracleM4EmitStorage(out, ordinal, kind, err, fmt.Sprintf("%s step=%d", aux, step), storage)
	}
}

func oracleM4SeededUnstable(out *strings.Builder, random *oracleM4Random, ordinal *uint64) {
	unstable := &unstable{offset: 1, offsetInProgress: 1, logger: raftLogger}
	unstable.truncateAndAppend(oracleM4Entries(1, 1, 2, 3))
	nextIndex := unstable.offset + uint64(len(unstable.entries))
	for step := uint64(0); step < 24; step++ {
		operation := random.next() % 8
		kind := "append"
		err := ""
		aux := ""
		switch operation {
		case 0:
			generated, count := oracleM4RandomEntries(random, nextIndex)
			start := nextIndex
			aux = fmt.Sprintf("start=%d count=%d", start, count)
			_, err = oracleM4Run(func() (string, string) {
				unstable.truncateAndAppend(generated)
				return "", ""
			})
			if err == "" {
				nextIndex += count
			}
		case 1:
			kind = "append_overlap"
			start := oracleM4RandomStart(random, nextIndex)
			generated, count := oracleM4RandomEntries(random, start)
			aux = fmt.Sprintf("start=%d count=%d", start, count)
			_, err = oracleM4Run(func() (string, string) {
				unstable.truncateAndAppend(generated)
				return "", ""
			})
			nextIndex = unstable.offset + uint64(len(unstable.entries))
		case 2:
			kind = "maybe_term"
			index := random.next() % (nextIndex + 2)
			term, ok := unstable.maybeTerm(index)
			aux = fmt.Sprintf("index=%d term=%s", index, oracleM4OptionIndex(term, ok))
		case 3:
			kind = "next_entries"
			aux, err = oracleM4Run(func() (string, string) {
				return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(unstable.nextEntries())), ""
			})
		case 4:
			kind = "accept"
			unstable.acceptInProgress()
		case 5:
			kind = "stable_to"
			index := random.next() % (nextIndex + 2)
			term := random.next() % 6
			aux = fmt.Sprintf("index=%d term=%d", index, term)
			unstable.stableTo(entryID{index: index, term: term})
			nextIndex = unstable.offset + uint64(len(unstable.entries))
		case 6:
			kind = "stable_snapshot"
			index := random.next() % (nextIndex + 2)
			aux = fmt.Sprintf("index=%d", index)
			unstable.stableSnapTo(index)
		default:
			kind = "restore"
			index := random.next() % (nextIndex + 3)
			term := random.next() % 6
			aux = fmt.Sprintf("index=%d term=%d", index, term)
			unstable.restore(oracleM4Snapshot(index, term))
			nextIndex = index + 1
		}
		oracleM4EmitUnstable(out, ordinal, kind, err, fmt.Sprintf("%s step=%d", aux, step), unstable)
	}
}

func oracleM4SeededLog(out *strings.Builder, random *oracleM4Random, ordinal *uint64) {
	storage := NewMemoryStorage()
	if err := storage.Append(oracleM4Entries(1, 1, 2, 3)); err != nil {
		panic(err)
	}
	log := newLog(storage, raftLogger)
	log.append(oracleM4Entries(4, 4, 4)...)
	nextIndex := log.lastIndex() + 1
	for step := uint64(0); step < 24; step++ {
		operation := random.next() % 11
		kind := "append"
		err := ""
		aux := ""
		switch operation {
		case 0:
			generated, count := oracleM4RandomEntries(random, nextIndex)
			start := nextIndex
			aux = fmt.Sprintf("start=%d count=%d", start, count)
			_, err = oracleM4Run(func() (string, string) {
				log.append(generated...)
				return "", ""
			})
			if err == "" {
				nextIndex += count
			}
		case 1:
			kind = "append_overlap"
			start := oracleM4RandomStart(random, nextIndex)
			generated, count := oracleM4RandomEntries(random, start)
			aux = fmt.Sprintf("start=%d count=%d", start, count)
			_, err = oracleM4Run(func() (string, string) {
				log.append(generated...)
				return "", ""
			})
			nextIndex = log.lastIndex() + 1
		case 2:
			kind = "term"
			index := random.next() % (nextIndex + 2)
			aux, err = oracleM4Run(func() (string, string) {
				term, err := log.term(index)
				if err != nil {
					return "", oracleM4Error(err)
				}
				return fmt.Sprintf("term=%d", term), ""
			})
		case 3:
			kind = "slice"
			lo := random.next() % (nextIndex + 1)
			hi := lo + random.next()%3
			maxSize := random.next() % 40
			aux, err = oracleM4Run(func() (string, string) {
				entries, err := log.slice(lo, hi, entryEncodingSize(maxSize))
				if err != nil {
					return "", oracleM4Error(err)
				}
				return fmt.Sprintf("entries=%s", oracleM4EntriesCanonical(entries)), ""
			})
		case 4:
			kind = "find_conflict"
			start := oracleM4RandomStart(random, nextIndex)
			generated, _ := oracleM4RandomEntries(random, start)
			aux, err = oracleM4Run(func() (string, string) {
				return fmt.Sprintf("conflict=%d", log.findConflict(generated)), ""
			})
		case 5:
			kind = "maybe_commit"
			index := random.next() % (nextIndex + 2)
			term := random.next() % 6
			aux, err = oracleM4Run(func() (string, string) {
				return fmt.Sprintf("committed=%t", log.maybeCommit(entryID{index: index, term: term})), ""
			})
		case 6:
			kind = "commit_to"
			target := random.next() % (nextIndex + 2)
			aux = fmt.Sprintf("target=%d", target)
			_, err = oracleM4Run(func() (string, string) {
				log.commitTo(target)
				return "", ""
			})
		case 7:
			kind = "stable_to"
			index := random.next() % (nextIndex + 2)
			term := random.next() % 6
			aux = fmt.Sprintf("index=%d term=%d", index, term)
			log.stableTo(entryID{index: index, term: term})
		case 8:
			kind = "accept_unstable"
			log.acceptUnstable()
		case 9:
			kind = "accept_applying"
			index := random.next() % (nextIndex + 2)
			size := random.next() % 20
			allowUnstable := random.next()%2 == 1
			aux = fmt.Sprintf("index=%d size=%d allow_unstable=%t", index, size, allowUnstable)
			_, err = oracleM4Run(func() (string, string) {
				log.acceptApplying(index, entryEncodingSize(size), allowUnstable)
				return "", ""
			})
		default:
			kind = "applied_to"
			index := random.next() % (nextIndex + 2)
			size := random.next() % 20
			aux = fmt.Sprintf("index=%d size=%d", index, size)
			_, err = oracleM4Run(func() (string, string) {
				log.appliedTo(index, entryEncodingSize(size))
				return "", ""
			})
		}
		oracleM4EmitLog(out, ordinal, kind, err, fmt.Sprintf("%s step=%d", aux, step), log)
	}
}

func oracleM4Seeded() string {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m4-v1\nscenario=seeded\nseed=5489\n")
	random := &oracleM4Random{state: 5489}
	var ordinal uint64
	oracleM4SeededStorage(&out, random, &ordinal)
	oracleM4SeededUnstable(&out, random, &ordinal)
	oracleM4SeededLog(&out, random, &ordinal)
	return out.String()
}
