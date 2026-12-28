package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const schema = "bloody-raft-oracle-v1"

type entry struct {
	term    uint64
	index   uint64
	payload uint64
}

type effect struct {
	kind    string
	index   uint64
	term    uint64
	payload uint64
}

type state struct {
	scenario string
	seed     uint64
	term     uint64
	commit   uint64
	entries  []entry
	effects  []effect
}

func value(line, prefix string) (string, error) {
	if !strings.HasPrefix(line, prefix) {
		return "", fmt.Errorf("expected prefix %q in %q", prefix, line)
	}
	return strings.TrimPrefix(line, prefix), nil
}

func number(token, prefix string) (uint64, error) {
	raw, err := value(token, prefix)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %q value %q", prefix, raw)
	}
	return n, nil
}

func runScenario(input string) (string, error) {
	scanner := bufio.NewScanner(strings.NewReader(input))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}
	if len(lines) < 3 || lines[0] != "schema="+schema {
		return "", fmt.Errorf("invalid schema header")
	}
	scenario, err := value(lines[1], "scenario=")
	if err != nil {
		return "", err
	}
	seed, err := number(lines[2], "seed=")
	if err != nil {
		return "", err
	}
	s := state{scenario: scenario, seed: seed}
	for lineIndex := 3; lineIndex < len(lines); lineIndex++ {
		line := strings.TrimSpace(lines[lineIndex])
		if line == "" {
			continue
		}
		parts := strings.Split(line, " ")
		switch parts[0] {
		case "append":
			if len(parts) != 4 {
				return "", fmt.Errorf("append requires term, index, and payload")
			}
			term, err := number(parts[1], "term=")
			if err != nil {
				return "", err
			}
			index, err := number(parts[2], "index=")
			if err != nil {
				return "", err
			}
			payload, err := number(parts[3], "payload=")
			if err != nil {
				return "", err
			}
			if index != uint64(len(s.entries))+1 || term < s.term {
				return "", fmt.Errorf("invalid append at line %d", lineIndex+1)
			}
			if term > s.term {
				s.term = term
			}
			s.entries = append(s.entries, entry{term: term, index: index, payload: payload})
			s.effects = append(s.effects, effect{kind: "append", index: index, term: term, payload: payload})
		case "commit":
			if len(parts) != 2 {
				return "", fmt.Errorf("commit requires index")
			}
			index, err := number(parts[1], "index=")
			if err != nil {
				return "", err
			}
			if index < s.commit || index > uint64(len(s.entries)) {
				return "", fmt.Errorf("invalid commit at line %d", lineIndex+1)
			}
			s.commit = index
			s.effects = append(s.effects, effect{kind: "commit", index: index})
		default:
			return "", fmt.Errorf("unknown operation %q", parts[0])
		}
	}
	var out strings.Builder
	fmt.Fprintf(&out, "schema=%s\n", schema)
	fmt.Fprintf(&out, "scenario=%s\n", s.scenario)
	fmt.Fprintf(&out, "seed=%d\n", s.seed)
	fmt.Fprintf(&out, "state.term=%d\n", s.term)
	fmt.Fprintf(&out, "state.commit=%d\n", s.commit)
	fmt.Fprintf(&out, "state.entries=%d\n", len(s.entries))
	for _, e := range s.entries {
		fmt.Fprintf(&out, "entry index=%d term=%d payload=%d\n", e.index, e.term, e.payload)
	}
	fmt.Fprintf(&out, "effects=%d\n", len(s.effects))
	for i, e := range s.effects {
		fmt.Fprintf(&out, "effect ordinal=%d kind=%s index=%d term=%d payload=%d\n", i+1, e.kind, e.index, e.term, e.payload)
	}
	return out.String(), nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: oracle SCENARIO")
		os.Exit(2)
	}
	input, err := os.ReadFile(os.Args[1])
	if err == nil {
		var output string
		output, err = runScenario(string(input))
		if err == nil {
			fmt.Print(output)
			return
		}
	}
	fmt.Fprintf(os.Stderr, "oracle: %v\n", err)
	os.Exit(1)
}
