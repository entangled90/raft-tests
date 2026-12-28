package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"go.etcd.io/raft/v3/confchange"
	pb "go.etcd.io/raft/v3/raftpb"
	"go.etcd.io/raft/v3/tracker"
)

type fixtureCase struct {
	directive string
	input     []string
	expected  []string
}

type directiveKind uint8

const (
	directiveSimple directiveKind = iota
	directiveEnterJoint
	directiveLeaveJoint
	directiveUnknown
)

type directive struct {
	kind      directiveKind
	autoLeave bool
}

func parseDirective(text string) (directive, error) {
	parts := strings.Split(text, " ")
	if len(parts) == 0 || parts[0] == "" {
		return directive{}, fmt.Errorf("missing directive")
	}
	switch parts[0] {
	case "simple":
		if len(parts) != 1 {
			return directive{}, fmt.Errorf("unknown argument")
		}
		return directive{kind: directiveSimple}, nil
	case "leave-joint":
		if len(parts) != 1 {
			return directive{}, fmt.Errorf("unknown argument")
		}
		return directive{kind: directiveLeaveJoint}, nil
	case "enter-joint":
		parsed := directive{kind: directiveEnterJoint}
		seen := false
		for _, arg := range parts[1:] {
			if arg == "" {
				return directive{}, fmt.Errorf("malformed argument")
			}
			key, value, ok := strings.Cut(arg, "=")
			if !ok || key != "autoleave" {
				return directive{}, fmt.Errorf("unknown argument")
			}
			if seen {
				return directive{}, fmt.Errorf("malformed argument")
			}
			seen = true
			switch value {
			case "true":
				parsed.autoLeave = true
			case "false":
				parsed.autoLeave = false
			default:
				return directive{}, fmt.Errorf("malformed argument")
			}
		}
		return parsed, nil
	default:
		return directive{kind: directiveUnknown}, nil
	}
}

func parseFixture(text string) ([]fixtureCase, error) {
	lines := strings.Split(text, "\n")
	var cases []fixtureCase
	for i := 0; i < len(lines); {
		line := strings.TrimSpace(lines[i])
		if line == "" || strings.HasPrefix(line, "#") {
			i++
			continue
		}
		directive := line
		i++
		var input []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "----" {
			input = append(input, lines[i])
			i++
		}
		if i == len(lines) {
			return nil, fmt.Errorf("missing separator after %q", directive)
		}
		i++
		var expected []string
		for i < len(lines) {
			outputLine := strings.TrimSpace(lines[i])
			if outputLine == "" || strings.HasPrefix(outputLine, "#") {
				break
			}
			expected = append(expected, lines[i])
			i++
		}
		cases = append(cases, fixtureCase{directive: directive, input: input, expected: expected})
	}
	if len(cases) == 0 {
		return nil, fmt.Errorf("missing directive")
	}
	return cases, nil
}

func parseChanges(input string) ([]*pb.ConfChangeSingle, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return nil, nil
	}
	tokens := strings.Split(trimmed, " ")
	changes := make([]*pb.ConfChangeSingle, 0, len(tokens))
	for _, token := range tokens {
		if len(token) < 2 {
			return nil, fmt.Errorf("unknown token %s", token)
		}
		change := &pb.ConfChangeSingle{}
		switch token[0] {
		case 'v':
			change.Type = pb.ConfChangeAddNode.Enum()
		case 'l':
			change.Type = pb.ConfChangeAddLearnerNode.Enum()
		case 'r':
			change.Type = pb.ConfChangeRemoveNode.Enum()
		case 'u':
			change.Type = pb.ConfChangeUpdateNode.Enum()
		default:
			return nil, fmt.Errorf("unknown input: %s", token)
		}
		id, err := strconv.ParseUint(token[1:], 10, 64)
		if err != nil {
			return nil, err
		}
		change.NodeId = new(id)
		changes = append(changes, change)
	}
	return changes, nil
}

func execute(changer *confchange.Changer, directiveText string, input []string) (errorText, output string, err error) {
	defer func() {
		changer.LastIndex++
	}()
	changes, parseErr := parseChanges(strings.Join(input, " "))
	if parseErr != nil {
		return parseErr.Error(), parseErr.Error() + "\n", nil
	}
	parsed, err := parseDirective(directiveText)
	if err != nil {
		return "", "", err
	}
	if parsed.kind == directiveUnknown {
		return "unknown command", "unknown command\n", nil
	}
	if parsed.kind == directiveLeaveJoint && len(changes) > 0 {
		return "this command takes no input", "this command takes no input\n", nil
	}
	errorText = applyOperation(changer, parsed, changes)
	if errorText != "" {
		return errorText, errorText + "\n", nil
	}
	return "", fmt.Sprintf("%s\n%s", changer.Tracker.Config, changer.Tracker.Progress), nil
}

func commit(changer *confchange.Changer, config tracker.Config, progress tracker.ProgressMap) {
	changer.Tracker.Config = config
	changer.Tracker.Progress = progress
}

func escape(value string) string {
	var out strings.Builder
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '\\':
			out.WriteString("\\\\")
		case '\n':
			out.WriteString("\\n")
		case '\r':
			out.WriteString("\\r")
		case '\t':
			out.WriteString("\\t")
		case '"':
			out.WriteString("\\\"")
		default:
			out.WriteByte(value[i])
		}
	}
	return out.String()
}

func emit(out *strings.Builder, ordinal uint64, directive, input, errorText, output string, changer *confchange.Changer) {
	fmt.Fprintf(out, "op=%d directive=%s input=%s error=%s\n", ordinal, escape(directive), escape(input), escape(errorText))
	fmt.Fprintf(out, "%s\n", tracker.OracleM5ConfStateCanonical(changer.Tracker.ConfState()))
	fmt.Fprintf(out, "tracker=%s\n", tracker.OracleM5TrackerCanonical(&changer.Tracker))
	fmt.Fprintf(out, "quorum=%s committed=%d\n", changer.Tracker.Voters.String(), changer.Tracker.Committed())
	fmt.Fprintf(out, "output=%s\n", escape(output))
}

func runFixture(name, text string) (string, error) {
	cases, err := parseFixture(text)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	fmt.Fprintf(&out, "schema=bloody-raft-m5-v1\nscenario=fixture\nfixture=%s\nseed=0\n", name)
	changer := &confchange.Changer{Tracker: tracker.MakeProgressTracker(10, 0)}
	for i, testCase := range cases {
		input := strings.Join(testCase.input, " ")
		errorText, output, err := execute(changer, testCase.directive, testCase.input)
		if err != nil {
			return "", err
		}
		emit(&out, uint64(i+1), testCase.directive, input, errorText, output, changer)
	}
	return out.String(), nil
}

type random struct {
	state uint64
}

func (r *random) next() uint64 {
	r.state += 11400714819323198485
	z := r.state
	z = (z ^ (z >> 30)) * 13787848793156543127
	z = (z ^ (z >> 27)) * 10949769294214867729
	return z ^ (z >> 31)
}

func (r *random) permutation(n int) []uint64 {
	values := make([]uint64, n)
	for i := range values {
		values[i] = uint64(i + 1)
	}
	for i := 0; i < n; i++ {
		remaining := n - i
		selected := i + int(r.next()%uint64(remaining))
		values[i], values[selected] = values[selected], values[i]
	}
	return values
}

func (r *random) changes(maximum uint64, allowEmpty bool) []*pb.ConfChangeSingle {
	var count uint64
	if allowEmpty {
		count = r.next() % (maximum + 1)
	} else {
		count = 1 + r.next()%maximum
	}
	changes := make([]*pb.ConfChangeSingle, 0, count)
	for i := uint64(0); i < count; i++ {
		id := r.next() % 13
		raw := int32(r.next() % 4)
		changeType := pb.ConfChangeType(raw)
		changes = append(changes, &pb.ConfChangeSingle{Type: &changeType, NodeId: new(id)})
	}
	return changes
}

func (r *random) confState() *pb.ConfState {
	voterCount := int(1 + r.next()%5)
	learnerCount := int(r.next() % 5)
	removedCount := int(r.next() % 3)
	ids := r.permutation(2 * (voterCount + learnerCount + removedCount))
	state := &pb.ConfState{}
	state.Voters = append(state.Voters, ids[:voterCount]...)
	ids = ids[voterCount:]
	state.Learners = append(state.Learners, ids[:learnerCount]...)
	ids = ids[learnerCount:]
	removed := append([]uint64(nil), ids[:removedCount]...)
	retained := int(r.next() % uint64(voterCount+1))
	state.VotersOutgoing = append(state.VotersOutgoing, state.Voters[:retained]...)
	state.VotersOutgoing = append(state.VotersOutgoing, removed...)
	if removedCount > 0 {
		nextCount := int(r.next() % uint64(removedCount+1))
		state.LearnersNext = append(state.LearnersNext, removed[:nextCount]...)
	}
	autoLeave := false
	if len(state.VotersOutgoing) > 0 {
		autoLeave = r.next()%2 == 1
	}
	state.AutoLeave = &autoLeave
	return state
}

func makeChanger(lastIndex uint64) *confchange.Changer {
	return &confchange.Changer{Tracker: tracker.MakeProgressTracker(10, 0), LastIndex: lastIndex}
}

func applyOperation(changer *confchange.Changer, parsed directive, changes []*pb.ConfChangeSingle) string {
	var config tracker.Config
	var progress tracker.ProgressMap
	var err error
	switch parsed.kind {
	case directiveSimple:
		config, progress, err = changer.Simple(changes...)
	case directiveEnterJoint:
		config, progress, err = changer.EnterJoint(parsed.autoLeave, changes...)
	case directiveLeaveJoint:
		config, progress, err = changer.LeaveJoint()
	default:
		return "unknown command"
	}
	if err != nil {
		return err.Error()
	}
	commit(changer, config, progress)
	return ""
}

func seededScenario() string {
	var out strings.Builder
	out.WriteString("schema=bloody-raft-m5-v1\nscenario=seeded\nseed=5489\n")
	rng := &random{state: 5489}
	var ordinal uint64
	simple := makeChanger(0)
	for i := 0; i < 24; i++ {
		changes := rng.changes(3, false)
		input := confchange.Describe(changes...)
		errorText := applyOperation(simple, directive{kind: directiveSimple}, changes)
		simple.LastIndex++
		ordinal++
		output := "ok"
		if errorText != "" {
			output = errorText
		}
		emit(&out, ordinal, "simple", input, errorText, output, simple)
	}
	joint := makeChanger(0)
	for i := 0; i < 24; i++ {
		selector := rng.next() % 3
		command := "simple"
		if selector == 1 {
			command = "enter-joint"
		} else if selector == 2 {
			command = "leave-joint"
		}
		var changes []*pb.ConfChangeSingle
		if command != "leave-joint" {
			changes = rng.changes(3, true)
		}
		autoLeave := rng.next()%2 == 1
		operation := directive{kind: directiveLeaveJoint}
		if command == "simple" {
			operation.kind = directiveSimple
		} else if command == "enter-joint" {
			operation = directive{kind: directiveEnterJoint, autoLeave: autoLeave}
		}
		input := confchange.Describe(changes...)
		errorText := applyOperation(joint, operation, changes)
		joint.LastIndex++
		ordinal++
		output := "ok"
		if errorText != "" {
			output = errorText
		}
		emit(&out, ordinal, command, input, errorText, output, joint)
	}
	for i := 0; i < 64; i++ {
		state := rng.confState()
		input := tracker.OracleM5ConfStateCanonical(state)
		changer := makeChanger(10)
		config, progress, err := confchange.Restore(*changer, state)
		errorText := ""
		if err != nil {
			errorText = err.Error()
		} else {
			commit(changer, config, progress)
		}
		ordinal++
		output := "ok"
		if errorText != "" {
			output = errorText
		}
		emit(&out, ordinal, "restore", input, errorText, output, changer)
	}
	return out.String()
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "seeded" {
		fmt.Print(seededScenario())
		return
	}
	if len(os.Args) == 4 && os.Args[1] == "fixture" {
		data, err := os.ReadFile(os.Args[3])
		if err != nil {
			fmt.Fprintf(os.Stderr, "go-m5-oracle: %v\n", err)
			os.Exit(1)
		}
		output, err := runFixture(os.Args[2], string(data))
		if err != nil {
			fmt.Fprintf(os.Stderr, "go-m5-oracle: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(output)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: go-m5-oracle seeded | fixture NAME PATH")
	os.Exit(2)
}
