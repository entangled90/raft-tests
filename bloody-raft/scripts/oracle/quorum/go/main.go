package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"

	"go.etcd.io/raft/v3/quorum"
)

type fixtureCase struct {
	directive string
	input     []string
	expected  []string
}

type inputValue struct {
	value   uint64
	present bool
}

type mapAckIndexer map[uint64]quorum.Index

func (m mapAckIndexer) AckedIndex(id uint64) (quorum.Index, bool) {
	index, ok := m[id]
	return index, ok
}

type configs struct {
	first    quorum.MajorityConfig
	second   quorum.MajorityConfig
	joint    bool
	ids      []uint64
	jointIDs []uint64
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

func splitParts(directive string) ([]string, error) {
	var parts []string
	start := 0
	depth := 0
	for i := 0; i < len(directive); i++ {
		switch directive[i] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return nil, fmt.Errorf("unbalanced parentheses")
			}
			depth--
		case ' ':
			if depth == 0 {
				if i > start {
					parts = append(parts, directive[start:i])
				}
				start = i + 1
			}
		}
	}
	if depth != 0 {
		return nil, fmt.Errorf("unbalanced parentheses")
	}
	if start < len(directive) {
		parts = append(parts, directive[start:])
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("missing directive")
	}
	return parts, nil
}

func argument(parts []string, key string) (string, bool) {
	for i := 1; i < len(parts); i++ {
		if strings.HasPrefix(parts[i], key) {
			return parts[i], true
		}
	}
	return "", false
}

func validateArguments(parts []string, command string) error {
	for i := 1; i < len(parts); i++ {
		arg := parts[i]
		configArg := strings.HasPrefix(arg, "cfg=") || strings.HasPrefix(arg, "cfgj=")
		valueArg := false
		switch command {
		case "committed", "committed-any":
			valueArg = strings.HasPrefix(arg, "idx=")
		case "vote":
			valueArg = strings.HasPrefix(arg, "votes=")
		}
		if !configArg && !valueArg {
			return fmt.Errorf("unknown argument %q", arg)
		}
	}
	return nil
}

func parseList(arg, prefix string) ([]string, error) {
	if !strings.HasPrefix(arg, prefix) || !strings.HasSuffix(arg, ")") {
		return nil, fmt.Errorf("malformed argument %q", arg)
	}
	inner := arg[len(prefix) : len(arg)-1]
	if strings.TrimSpace(inner) == "" {
		return []string{}, nil
	}
	tokens := strings.Split(inner, ",")
	values := make([]string, 0, len(tokens))
	for _, token := range tokens {
		value := strings.TrimSpace(token)
		if value == "" {
			return nil, fmt.Errorf("malformed argument %q", arg)
		}
		values = append(values, value)
	}
	return values, nil
}

func parseIDs(arg, prefix string) ([]uint64, error) {
	tokens, err := parseList(arg, prefix)
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(tokens))
	for _, token := range tokens {
		id, err := strconv.ParseUint(token, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid id %q", token)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func parseIndexes(arg string, allowZero bool) ([]inputValue, error) {
	tokens, err := parseList(arg, "idx=(")
	if err != nil {
		return nil, err
	}
	indexes := make([]inputValue, 0, len(tokens))
	for _, token := range tokens {
		if token == "_" {
			indexes = append(indexes, inputValue{})
			continue
		}
		index, err := strconv.ParseUint(token, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid index %q", token)
		}
		if index == 0 && !allowZero {
			return nil, fmt.Errorf("zero index")
		}
		indexes = append(indexes, inputValue{value: index, present: true})
	}
	return indexes, nil
}

func parseVotes(arg string) ([]inputValue, error) {
	tokens, err := parseList(arg, "votes=(")
	if err != nil {
		return nil, err
	}
	votes := make([]inputValue, 0, len(tokens))
	for _, token := range tokens {
		switch token {
		case "y":
			votes = append(votes, inputValue{value: 2, present: true})
		case "n":
			votes = append(votes, inputValue{value: 1, present: true})
		case "_":
			votes = append(votes, inputValue{})
		default:
			return nil, fmt.Errorf("invalid vote %q", token)
		}
	}
	return votes, nil
}

func majority(ids []uint64) quorum.MajorityConfig {
	config := quorum.MajorityConfig{}
	for _, id := range ids {
		config[id] = struct{}{}
	}
	return config
}

func parseConfigs(parts []string) (configs, error) {
	var result configs
	var err error
	if arg, ok := argument(parts, "cfg="); ok {
		result.ids, err = parseIDs(arg, "cfg=(")
		if err != nil {
			return result, err
		}
	}
	jointArg, joint := argument(parts, "cfgj=")
	result.joint = joint
	if joint && jointArg != "cfgj=zero" {
		result.jointIDs, err = parseIDs(jointArg, "cfgj=(")
		if err != nil {
			return result, err
		}
	}
	result.first = majority(result.ids)
	result.second = majority(result.jointIDs)
	return result, nil
}

func makeLookup(values []inputValue, ids, jointIDs []uint64) mapAckIndexer {
	lookup := mapAckIndexer{}
	seen := map[uint64]struct{}{}
	position := 0
	consume := func(id uint64) {
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		if position < len(values) {
			if values[position].present {
				lookup[id] = quorum.Index(values[position].value)
			}
			position++
		}
	}
	for _, id := range ids {
		consume(id)
	}
	for _, id := range jointIDs {
		consume(id)
	}
	return lookup
}

func alternativeCommittedIndex(config quorum.MajorityConfig, indexer mapAckIndexer) quorum.Index {
	if len(config) == 0 {
		return quorum.Index(math.MaxUint64)
	}
	candidates := map[quorum.Index]struct{}{}
	for id := range config {
		if index, ok := indexer.AckedIndex(id); ok {
			candidates[index] = struct{}{}
		}
	}
	maximum := quorum.Index(0)
	quorumSize := len(config)/2 + 1
	for candidate := range candidates {
		count := 0
		for id := range config {
			if index, ok := indexer.AckedIndex(id); ok && index >= candidate {
				count++
			}
		}
		if count >= quorumSize && candidate > maximum {
			maximum = candidate
		}
	}
	return maximum
}

func overlay(config quorum.MajorityConfig, indexer mapAckIndexer, id uint64, index quorum.Index) mapAckIndexer {
	result := mapAckIndexer{}
	for voter := range config {
		if voter == id {
			result[voter] = index
		} else if value, ok := indexer.AckedIndex(voter); ok {
			result[voter] = value
		}
	}
	return result
}

func executeCommitted(parts []string, allowZero bool) (string, error) {
	parsed, err := parseConfigs(parts)
	if err != nil {
		return "", err
	}
	var values []inputValue
	if arg, ok := argument(parts, "idx="); ok {
		values, err = parseIndexes(arg, allowZero)
		if err != nil {
			return "", err
		}
	}
	union := quorum.JointConfig{parsed.first, parsed.second}
	if len(union.IDs()) != len(values) {
		return "", fmt.Errorf("input length mismatch")
	}
	lookup := makeLookup(values, parsed.ids, parsed.jointIDs)
	var out strings.Builder
	if !parsed.joint {
		index := parsed.first.CommittedIndex(lookup)
		out.WriteString(parsed.first.Describe(lookup))
		alternative := alternativeCommittedIndex(parsed.first, lookup)
		if alternative != index {
			fmt.Fprintf(&out, "%s <-- via alternative computation\n", alternative)
		}
		zeroJoint := quorum.JointConfig{parsed.first, {}}
		if zeroIndex := zeroJoint.CommittedIndex(lookup); zeroIndex != index {
			fmt.Fprintf(&out, "%s <-- via zero-joint quorum\n", zeroIndex)
		}
		selfJoint := quorum.JointConfig{parsed.first, parsed.first}
		if selfIndex := selfJoint.CommittedIndex(lookup); selfIndex != index {
			fmt.Fprintf(&out, "%s <-- via self-joint quorum\n", selfIndex)
		}
		for _, id := range parsed.first.Slice() {
			current, _ := lookup.AckedIndex(id)
			if index > current && current > 0 {
				lower := overlay(parsed.first, lookup, id, current-1)
				if lowerIndex := parsed.first.CommittedIndex(lower); lowerIndex != index {
					fmt.Fprintf(&out, "%s <-- overlaying %d->%d", lowerIndex, id, current)
				}
				zero := overlay(parsed.first, lookup, id, 0)
				if zeroIndex := parsed.first.CommittedIndex(zero); zeroIndex != index {
					fmt.Fprintf(&out, "%s <-- overlaying %d->0", zeroIndex, id)
				}
			}
		}
		fmt.Fprintf(&out, "%s\n", index)
	} else {
		config := quorum.JointConfig{parsed.first, parsed.second}
		out.WriteString(config.Describe(lookup))
		index := config.CommittedIndex(lookup)
		swapped := quorum.JointConfig{config[1], config[0]}
		if swappedIndex := swapped.CommittedIndex(lookup); swappedIndex != index {
			fmt.Fprintf(&out, "%s <-- via symmetry\n", swappedIndex)
		}
		fmt.Fprintf(&out, "%s\n", index)
	}
	return out.String(), nil
}

func sortedLookupKeys(lookup mapAckIndexer) []uint64 {
	keys := make([]uint64, 0, len(lookup))
	for id := range lookup {
		keys = append(keys, id)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

func executeVote(parts []string) (string, error) {
	parsed, err := parseConfigs(parts)
	if err != nil {
		return "", err
	}
	var values []inputValue
	if arg, ok := argument(parts, "votes="); ok {
		values, err = parseVotes(arg)
		if err != nil {
			return "", err
		}
	}
	union := quorum.JointConfig{parsed.first, parsed.second}
	if len(union.IDs()) != len(values) {
		return "", fmt.Errorf("input length mismatch")
	}
	lookup := makeLookup(values, parsed.ids, parsed.jointIDs)
	votes := map[uint64]bool{}
	for _, id := range sortedLookupKeys(lookup) {
		value, _ := lookup.AckedIndex(id)
		votes[id] = value != 1
	}
	if !parsed.joint {
		return fmt.Sprintf("%v\n", parsed.first.VoteResult(votes)), nil
	}
	config := quorum.JointConfig{parsed.first, parsed.second}
	result := config.VoteResult(votes)
	swapped := quorum.JointConfig{config[1], config[0]}
	var out strings.Builder
	if swappedResult := swapped.VoteResult(votes); swappedResult != result {
		fmt.Fprintf(&out, "%v <-- via symmetry\n", swappedResult)
	}
	fmt.Fprintf(&out, "%v\n", result)
	return out.String(), nil
}

func executeString(parts []string) (string, error) {
	parsed, err := parseConfigs(parts)
	if err != nil {
		return "", err
	}
	if parsed.joint {
		config := quorum.JointConfig{parsed.first, parsed.second}
		return config.String() + "\n", nil
	}
	return parsed.first.String() + "\n", nil
}

func execute(directive string) (string, error) {
	parts, err := splitParts(directive)
	if err != nil {
		return "", err
	}
	command := parts[0]
	switch command {
	case "committed", "committed-any", "vote", "string":
		if err := validateArguments(parts, command); err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unsupported command %q", command)
	}
	switch command {
	case "committed":
		return executeCommitted(parts, false)
	case "committed-any":
		return executeCommitted(parts, true)
	case "vote":
		return executeVote(parts)
	default:
		return executeString(parts)
	}
}

func runFixture(text string) (string, error) {
	cases, err := parseFixture(text)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	out.WriteString("schema=bloody-raft-quorum-v1\n")
	for i, fixture := range cases {
		fmt.Fprintf(&out, "case=%d directive=%s\n", i+1, fixture.directive)
		if len(fixture.input) != 0 {
			return "", fmt.Errorf("unexpected input in case %d", i+1)
		}
		result, err := execute(fixture.directive)
		if err != nil {
			return "", fmt.Errorf("case %d: %w", i+1, err)
		}
		out.WriteString(result)
	}
	return out.String(), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go-quorum-oracle FIXTURE")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err == nil {
		var output string
		output, err = runFixture(string(input))
		if err == nil {
			fmt.Print(output)
			return
		}
	}
	fmt.Fprintf(os.Stderr, "go-quorum-oracle: %v\n", err)
	os.Exit(1)
}
