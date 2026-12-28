package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const seed = uint64(123456789)
const maxIndex = "18446744073709551615"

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

func idsArg(key string, ids []uint64) string {
	values := make([]string, len(ids))
	for i, id := range ids {
		values[i] = strconv.FormatUint(id, 10)
	}
	return key + "=(" + strings.Join(values, ",") + ")"
}

func orderedIDs(first, second []uint64, joint bool) []uint64 {
	seen := map[uint64]struct{}{}
	var ordered []uint64
	appendIDs := func(ids []uint64) {
		for _, id := range ids {
			if _, ok := seen[id]; ok {
				continue
			}
			seen[id] = struct{}{}
			ordered = append(ordered, id)
		}
	}
	appendIDs(first)
	if joint {
		appendIDs(second)
	}
	return ordered
}

func directive(command string, first, second []uint64, joint bool, zeroStyle bool, valueKey string, values []string) string {
	parts := []string{command, idsArg("cfg", first)}
	if joint {
		if zeroStyle && len(second) == 0 {
			parts = append(parts, "cfgj=zero")
		} else {
			parts = append(parts, idsArg("cfgj", second))
		}
	}
	if valueKey != "" {
		parts = append(parts, valueKey+"=("+strings.Join(values, ",")+")")
	}
	return strings.Join(parts, " ")
}

func writeCase(out *strings.Builder, text string) {
	out.WriteString(text)
	out.WriteString("\n----\n\n")
}

func assignments(n int, choices []string, yield func([]string)) {
	total := 1
	for i := 0; i < n; i++ {
		total *= len(choices)
	}
	for code := 0; code < total; code++ {
		value := code
		values := make([]string, n)
		for i := 0; i < n; i++ {
			values[i] = choices[value%len(choices)]
			value /= len(choices)
		}
		yield(values)
	}
}

func subset(universe []uint64, mask int) []uint64 {
	var ids []uint64
	for i, id := range universe {
		if mask&(1<<i) != 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

func exhaustive() (string, int) {
	var out strings.Builder
	out.WriteString("# Exhaustive small majority and joint quorum differential cases\n\n")
	count := 0
	universe := []uint64{0, 1, 2, 3}
	voteChoices := []string{"_", "n", "y"}
	indexChoices := []string{"_", "0", "1", "7", maxIndex}
	for mask := 0; mask < 16; mask++ {
		ids := subset(universe, mask)
		writeCase(&out, directive("string", ids, nil, false, false, "", nil))
		count++
		assignments(len(ids), voteChoices, func(values []string) {
			writeCase(&out, directive("vote", ids, nil, false, false, "votes", values))
			count++
		})
		assignments(len(ids), indexChoices, func(values []string) {
			writeCase(&out, directive("committed-any", ids, nil, false, false, "idx", values))
			count++
		})
	}

	jointUniverse := []uint64{0, 1, 2}
	for firstMask := 0; firstMask < 8; firstMask++ {
		for secondMask := 0; secondMask < 8; secondMask++ {
			first := subset(jointUniverse, firstMask)
			second := subset(jointUniverse, secondMask)
			ordered := orderedIDs(first, second, true)
			zeroStyle := secondMask%2 == 0
			writeCase(&out, directive("string", first, second, true, zeroStyle, "", nil))
			count++
			assignments(len(ordered), voteChoices, func(values []string) {
				writeCase(&out, directive("vote", first, second, true, zeroStyle, "votes", values))
				count++
			})
			assignments(len(ordered), indexChoices, func(values []string) {
				writeCase(&out, directive("committed-any", first, second, true, zeroStyle, "idx", values))
				count++
			})
		}
	}

	boundaries := []string{
		"string cfg=(0,1,15,16,255,256,18446744073709551615,0)",
		"committed-any cfg=(0,1,2,3,4,5,6,7) idx=(0,1,2,3,4,5,6,18446744073709551615)",
		"committed-any cfg=(0,1,2,3,4,5,6,7,8) idx=(0,1,2,3,4,5,6,7,_)",
		"vote cfg=(0,0,1) votes=(y,n)",
		"vote cfg=(18446744073709551615) votes=(y)",
		"committed-any cfg=() cfgj=zero idx=()",
		"string cfg=(1) cfgj=()",
	}
	for _, text := range boundaries {
		writeCase(&out, text)
		count++
	}
	return strings.TrimSuffix(out.String(), "\n"), count
}

func seeded() (string, int) {
	var out strings.Builder
	out.WriteString("# Fixed-seed generated quorum differential cases\n# seed=123456789 random=splitmix64 cases=500\n\n")
	rng := random{state: seed}
	count := 0
	for caseNumber := 0; caseNumber < 500; caseNumber++ {
		n := int(rng.next() % 11)
		m := int(rng.next() % 11)
		joint := caseNumber%2 == 0
		if !joint {
			m = 0
		}
		first := make([]uint64, n)
		for i := range first {
			first[i] = rng.next() % uint64(2*n+1)
		}
		second := make([]uint64, m)
		for i := range second {
			second[i] = rng.next() % uint64(2*m+1)
		}
		zeroStyle := caseNumber%4 == 0
		writeCase(&out, directive("string", first, second, joint, zeroStyle, "", nil))
		count++

		ordered := orderedIDs(first, second, joint)
		indexes := make([]string, len(ordered))
		for i := range indexes {
			switch rng.next() % 6 {
			case 0:
				indexes[i] = "_"
			case 1:
				indexes[i] = "0"
			case 2:
				indexes[i] = "1"
			case 3:
				indexes[i] = "7"
			case 4:
				indexes[i] = maxIndex
			default:
				indexes[i] = strconv.FormatUint(rng.next()%1000, 10)
			}
		}
		writeCase(&out, directive("committed-any", first, second, joint, zeroStyle, "idx", indexes))
		count++

		voteChoices := []string{"_", "n", "y"}
		votes := make([]string, len(ordered))
		for i := range votes {
			votes[i] = voteChoices[rng.next()%3]
		}
		writeCase(&out, directive("vote", first, second, joint, zeroStyle, "votes", votes))
		count++
	}
	return strings.TrimSuffix(out.String(), "\n"), count
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: quorum-generator OUTPUT_DIR")
		os.Exit(2)
	}
	if err := os.MkdirAll(os.Args[1], 0o755); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	exhaustiveText, exhaustiveCount := exhaustive()
	seededText, seededCount := seeded()
	if err := os.WriteFile(filepath.Join(os.Args[1], "exhaustive.txt"), []byte(exhaustiveText), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(filepath.Join(os.Args[1], "seeded.txt"), []byte(seededText), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("exhaustive=%d seeded=%d seed=%d\n", exhaustiveCount, seededCount, seed)
}
