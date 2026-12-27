package raft

import (
	"encoding/json"
	"fmt"
	"strings"
)

type oracleM8Envelope struct {
	Tag   string        `json:"tag"`
	Event *TracingEvent `json:"event"`
}

func oracleM8BaseEvent(name string) *TracingEvent {
	return &TracingEvent{
		Name:    name,
		NodeID:  "1",
		State:   TracingState{Term: 1, Vote: "0", Commit: 0},
		Role:    "StateFollower",
		LogSize: 0,
		Conf:    [2][]string{[]string{}, []string{}},
	}
}

func oracleM8NameEvents() []*TracingEvent {
	events := []*TracingEvent{}
	for eventType := rsmInitState; eventType <= rsmReceiveSnapshot; eventType++ {
		events = append(events, oracleM8BaseEvent(eventType.String()))
	}
	return events
}

func oracleM8CoreEvents() []*TracingEvent {
	initial := oracleM8BaseEvent("InitState")
	appendEvent := &TracingEvent{
		Name:    "SendAppendEntriesRequest",
		NodeID:  "1",
		State:   TracingState{Term: 2, Vote: "1", Commit: 3},
		Role:    "StateLeader",
		LogSize: 5,
		Conf:    [2][]string{[]string{"1", "2", "3"}, []string{"2", "3"}},
		Message: &TracingMessage{
			Type: "MsgApp", Term: 2, From: "1", To: "2", EntryLength: 2,
			LogTerm: 1, Index: 3, Commit: 3, Vote: "0", Reject: false, RejectHint: 0,
		},
		Properties: map[string]any{"match": uint64(3), "next": uint64(4)},
	}
	change := &TracingEvent{
		Name:    "ChangeConf",
		NodeID:  "1",
		State:   TracingState{Term: 2, Vote: "1", Commit: 3},
		Role:    "StateLeader",
		LogSize: 5,
		Conf:    [2][]string{[]string{"1", "2", "3"}, []string{}},
		Properties: map[string]any{"cc": &TracingConfChange{
			Changes: []SingleConfChange{
				{NodeID: "2", Action: ConfChangeAddNewServer},
				{NodeID: "3", Action: ConfChangeAddLearner},
				{NodeID: "4", Action: ConfChangeRemoveServer},
			},
			NewConf: []string{},
		}},
	}
	applied := &TracingEvent{
		Name:    "ApplyConfChange",
		NodeID:  "2",
		State:   TracingState{Term: 2, Vote: "0", Commit: 4},
		Role:    "StateFollower",
		LogSize: 5,
		Conf:    [2][]string{[]string{"1", "2", "3"}, []string{}},
		Properties: map[string]any{"cc": &TracingConfChange{
			Changes: []SingleConfChange{},
			NewConf: []string{"1", "2", "3"},
		}},
	}
	ready := &TracingEvent{
		Name:    "Ready",
		NodeID:  "1",
		State:   TracingState{Term: 2, Vote: "1", Commit: 4},
		Role:    "StateLeader",
		LogSize: 5,
		Conf:    [2][]string{[]string{"1", "2", "3"}, []string{}},
		ConfChange: &TracingConfChange{
			Changes: []SingleConfChange{},
			NewConf: []string{"1", "2", "3"},
		},
		Properties: map[string]any{},
	}
	snapshot := &TracingEvent{
		Name:    "ReceiveSnapshot",
		NodeID:  "2",
		State:   TracingState{Term: 2, Vote: "0", Commit: 4},
		Role:    "StateFollower",
		LogSize: 7,
		Conf:    [2][]string{[]string{"1", "2", "3"}, []string{}},
		Message: &TracingMessage{
			Type: "MsgSnap", Term: 2, From: "1", To: "2", EntryLength: 7,
			LogTerm: 0, Index: 0, Commit: 0, Vote: "0", Reject: false, RejectHint: 0,
		},
	}
	return []*TracingEvent{initial, appendEvent, change, applied, ready, snapshot}
}

func OracleM8Trace(scenario string) (string, error) {
	var events []*TracingEvent
	switch scenario {
	case "names":
		events = oracleM8NameEvents()
	case "core":
		events = oracleM8CoreEvents()
	default:
		return "", fmt.Errorf("unknown trace scenario %q", scenario)
	}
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
