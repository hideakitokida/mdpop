package render

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// DiffKind classifies each row in a side-by-side diff view.
type DiffKind int

const (
	DiffKindContext DiffKind = iota // unchanged context line (same on both sides)
	DiffKindRemoved                 // old line only (left side)
	DiffKindAdded                   // new line only (right side)
	DiffKindPaired                  // changed: removed on left, added on right
	DiffKindHeader                  // diff header or hunk marker
)

// DiffLine holds one row of a side-by-side diff view.
type DiffLine struct {
	Left  string   // content for the old (left) column
	Right string   // content for the new (right) column
	Kind  DiffKind
}

// ParseUnifiedDiff converts a unified diff string into a flat slice of DiffLines.
// Each input line maps to exactly one DiffLine with Kind set but not yet aligned.
func ParseUnifiedDiff(diffOutput string) []DiffLine {
	lines := strings.Split(diffOutput, "\n")
	result := make([]DiffLine, 0, len(lines))
	for _, line := range lines {
		if len(line) == 0 {
			result = append(result, DiffLine{Kind: DiffKindContext})
			continue
		}
		switch line[0] {
		case '-':
			if strings.HasPrefix(line, "---") {
				result = append(result, DiffLine{Left: line, Kind: DiffKindHeader})
			} else {
				result = append(result, DiffLine{Left: line[1:], Kind: DiffKindRemoved})
			}
		case '+':
			if strings.HasPrefix(line, "+++") {
				result = append(result, DiffLine{Right: line, Kind: DiffKindHeader})
			} else {
				result = append(result, DiffLine{Right: line[1:], Kind: DiffKindAdded})
			}
		case '@':
			result = append(result, DiffLine{Left: line, Kind: DiffKindHeader})
		case ' ':
			content := line[1:]
			result = append(result, DiffLine{Left: content, Right: content, Kind: DiffKindContext})
		default:
			// diff --git, index, Binary files, etc.
			result = append(result, DiffLine{Left: line, Kind: DiffKindHeader})
		}
	}
	return result
}

// AlignDiffLines pairs up consecutive runs of removed/added lines so that
// each resulting DiffLine has both Left and Right populated where possible.
func AlignDiffLines(lines []DiffLine) []DiffLine {
	result := make([]DiffLine, 0, len(lines))
	i := 0
	for i < len(lines) {
		dl := lines[i]
		if dl.Kind == DiffKindRemoved || dl.Kind == DiffKindAdded {
			// Collect the full run of removes then adds
			removed := []string{}
			added := []string{}
			for i < len(lines) && lines[i].Kind == DiffKindRemoved {
				removed = append(removed, lines[i].Left)
				i++
			}
			for i < len(lines) && lines[i].Kind == DiffKindAdded {
				added = append(added, lines[i].Right)
				i++
			}
			maxLen := len(removed)
			if len(added) > maxLen {
				maxLen = len(added)
			}
			for j := 0; j < maxLen; j++ {
				left, right := "", ""
				if j < len(removed) {
					left = removed[j]
				}
				if j < len(added) {
					right = added[j]
				}
				kind := DiffKindPaired
				switch {
				case left == "":
					kind = DiffKindAdded
				case right == "":
					kind = DiffKindRemoved
				}
				result = append(result, DiffLine{Left: left, Right: right, Kind: kind})
			}
		} else {
			result = append(result, dl)
			i++
		}
	}
	return result
}

// RenderSideBySide renders aligned diff lines as a two-column string.
// Each column is (width-3)/2 characters wide, separated by " │ ".
func RenderSideBySide(lines []DiffLine, width int) string {
	if width < 10 {
		width = 80
	}
	colWidth := (width - 3) / 2

	var sb strings.Builder
	for _, dl := range lines {
		switch dl.Kind {
		case DiffKindHeader:
			content := dl.Left
			if content == "" {
				content = dl.Right
			}
			sb.WriteString(truncatePad(content, width))
			sb.WriteByte('\n')
		case DiffKindContext:
			fmt.Fprintf(&sb, "%s │ %s\n", truncatePad(dl.Left, colWidth), truncatePad(dl.Right, colWidth))
		case DiffKindRemoved:
			fmt.Fprintf(&sb, "\033[31m%s\033[0m │ %s\n", truncatePad("- "+dl.Left, colWidth), truncatePad("", colWidth))
		case DiffKindAdded:
			fmt.Fprintf(&sb, "%s │ \033[32m%s\033[0m\n", truncatePad("", colWidth), truncatePad("+ "+dl.Right, colWidth))
		case DiffKindPaired:
			fmt.Fprintf(&sb, "\033[31m%s\033[0m │ \033[32m%s\033[0m\n", truncatePad("- "+dl.Left, colWidth), truncatePad("+ "+dl.Right, colWidth))
		}
	}
	return sb.String()
}

// truncatePad truncates or right-pads s to exactly n rune columns.
func truncatePad(s string, n int) string {
	runes := []rune(s)
	count := utf8.RuneCountInString(s)
	if count > n {
		return string(runes[:n])
	}
	return s + strings.Repeat(" ", n-count)
}
