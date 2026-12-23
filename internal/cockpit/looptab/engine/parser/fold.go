package parser

import (
	"errors"
	"strings"
	"unicode"
)

type logicalLine struct {
	text  string
	start int
}

func logicalLines(content string) ([]logicalLine, error) {
	folded, err := foldBackslash(content)
	if err != nil {
		return nil, err
	}
	quoted, err := mergeOpenQuotes(folded)
	if err != nil {
		return nil, err
	}
	return mergeOperatorContinuations(quoted), nil
}

func foldBackslash(content string) ([]logicalLine, error) {
	phys := strings.Split(content, "\n")
	var out []logicalLine
	var buf strings.Builder
	start := 0
	folding := false
	for i, line := range phys {
		if folding {
			line = strings.TrimLeft(line, " \t")
			folding = false
		} else {
			start = i + 1
			buf.Reset()
		}
		if isFullComment(line) && buf.Len() == 0 {
			out = append(out, logicalLine{text: line, start: start})
			continue
		}
		trimmedRight := strings.TrimRight(line, " \t")
		if !isFullComment(line) && strings.HasSuffix(trimmedRight, `\`) {
			if i+1 >= len(phys) {
				return nil, errors.New("trailing line continuation")
			}
			buf.WriteString(strings.TrimSuffix(trimmedRight, `\`))
			folding = true
			continue
		}
		buf.WriteString(line)
		out = append(out, logicalLine{text: buf.String(), start: start})
		buf.Reset()
	}
	if folding {
		return nil, errors.New("trailing line continuation")
	}
	return out, nil
}

func mergeOpenQuotes(lines []logicalLine) ([]logicalLine, error) {
	var out []logicalLine
	var buf strings.Builder
	start := 0
	open := false
	for _, line := range lines {
		if !open {
			start = line.start
			buf.Reset()
			buf.WriteString(line.text)
		} else {
			buf.WriteByte('\n')
			buf.WriteString(line.text)
		}
		if quoteIsOpen(buf.String()) {
			open = true
			continue
		}
		open = false
		out = append(out, logicalLine{text: buf.String(), start: start})
		buf.Reset()
	}
	if buf.Len() > 0 {
		out = append(out, logicalLine{text: buf.String(), start: start})
	}
	return out, nil
}

func quoteIsOpen(s string) bool {
	_, err := scanTokens(s)
	return err != nil && strings.Contains(err.Error(), "unterminated quoted string")
}

func mergeOperatorContinuations(lines []logicalLine) []logicalLine {
	var out []logicalLine
	for _, line := range lines {
		trimmed := strings.TrimSpace(line.text)
		if len(out) == 0 || isFullComment(out[len(out)-1].text) || isFullComment(line.text) {
			out = append(out, line)
			continue
		}
		if strings.HasPrefix(trimmed, "?") || strings.HasPrefix(trimmed, ":") || strings.HasPrefix(trimmed, "&&") {
			prev := &out[len(out)-1]
			prev.text = strings.TrimRight(prev.text, " \t") + " " + trimmed
			continue
		}
		out = append(out, line)
	}
	return out
}

func isFullComment(line string) bool {
	trimmed := strings.TrimLeftFunc(line, unicode.IsSpace)
	return strings.HasPrefix(trimmed, "#")
}
