package main

import "strings"

type diffOp string

const (
	diffKeep   diffOp = "keep"
	diffAdd    diffOp = "add"
	diffDelete diffOp = "delete"
)

type diffLine struct {
	Op   diffOp
	Text string
}

// lineDiff returns the lines of after, with the lines that only before has marked as deleted.
// It aligns the two texts on their longest common subsequence of lines.
func lineDiff(before, after string) []diffLine {
	a := strings.Split(strings.TrimRight(before, "\n"), "\n")
	b := strings.Split(strings.TrimRight(after, "\n"), "\n")
	common := commonSuffixLengths(a, b)

	var lines []diffLine
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i] == b[j]:
			lines = append(lines, diffLine{Op: diffKeep, Text: a[i]})
			i, j = i+1, j+1
		case common[i+1][j] >= common[i][j+1]:
			lines = append(lines, diffLine{Op: diffDelete, Text: a[i]})
			i++
		default:
			lines = append(lines, diffLine{Op: diffAdd, Text: b[j]})
			j++
		}
	}
	for ; i < len(a); i++ {
		lines = append(lines, diffLine{Op: diffDelete, Text: a[i]})
	}
	for ; j < len(b); j++ {
		lines = append(lines, diffLine{Op: diffAdd, Text: b[j]})
	}
	return lines
}

// commonSuffixLengths gives, for each i and j, the length of the longest common subsequence of a[i:] and b[j:].
func commonSuffixLengths(a, b []string) [][]int {
	lengths := make([][]int, len(a)+1)
	for i := range lengths {
		lengths[i] = make([]int, len(b)+1)
	}
	for i := len(a) - 1; i >= 0; i-- {
		for j := len(b) - 1; j >= 0; j-- {
			if a[i] == b[j] {
				lengths[i][j] = lengths[i+1][j+1] + 1
				continue
			}
			lengths[i][j] = max(lengths[i+1][j], lengths[i][j+1])
		}
	}
	return lengths
}
