package services

import (
	"fmt"
	"strings"
)

type diffOp struct {
	kind string
	text string
}

func BuildDiff(oldContent, newContent string) string {
	oldLines := nonEmptyLines(oldContent)
	newLines := nonEmptyLines(newContent)
	if len(oldLines)*len(newLines) > 250000 {
		return fmt.Sprintf("Content changed. Previous content (%d characters) and current content (%d characters) differ.", len(oldContent), len(newContent))
	}

	rows, cols := len(oldLines)+1, len(newLines)+1
	lcs := make([][]int, rows)
	for i := range lcs {
		lcs[i] = make([]int, cols)
	}
	for i := len(oldLines) - 1; i >= 0; i-- {
		for j := len(newLines) - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else if lcs[i+1][j] >= lcs[i][j+1] {
				lcs[i][j] = lcs[i+1][j]
			} else {
				lcs[i][j] = lcs[i][j+1]
			}
		}
	}

	var ops []diffOp
	for i, j := 0, 0; i < len(oldLines) || j < len(newLines); {
		switch {
		case i < len(oldLines) && j < len(newLines) && oldLines[i] == newLines[j]:
			i++
			j++
		case j < len(newLines) && (i == len(oldLines) || lcs[i][j+1] > lcs[i+1][j]):
			ops = append(ops, diffOp{kind: "added", text: newLines[j]})
			j++
		default:
			ops = append(ops, diffOp{kind: "removed", text: oldLines[i]})
			i++
		}
	}

	var result []string
	for i := 0; i < len(ops); {
		if i+1 < len(ops) && ops[i].kind == "removed" && ops[i+1].kind == "added" {
			result = append(result, fmt.Sprintf("Updated: %q -> %q", ops[i].text, ops[i+1].text))
			i += 2
			continue
		}
		kind := strings.ToUpper(ops[i].kind[:1]) + ops[i].kind[1:]
		result = append(result, fmt.Sprintf("%s: %q", kind, ops[i].text))
		i++
	}
	if len(result) == 0 {
		return "Content changed."
	}
	return strings.Join(result, "\n")
}

func nonEmptyLines(content string) []string {
	var lines []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}
