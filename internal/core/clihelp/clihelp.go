// Package clihelp renders minimalist, aligned CLI help screens matching
// Millennium Falcon's monochrome dark aesthetic. Styled ANSI output is emitted
// only when writing to an interactive terminal with color enabled; pipes,
// buffers, and NO_COLOR receive crisp plain text.
package clihelp

import (
	"io"
	"os"
	"strings"
)

// Row is one aligned command/description pair inside a Section.
type Row struct {
	Command string
	Summary string
}

// Section groups related commands under an uppercase heading.
type Section struct {
	Title string
	Rows  []Row
	Lines []string // optional prose lines when a section has no rows
}

// Doc describes a complete CLI help screen.
type Doc struct {
	Name     string
	Version  string
	Summary  string
	Usage    []string
	Sections []Section
	Hints    []string
}

const (
	ansiReset   = "\033[0m"
	ansiTitle   = "\033[1;97m"       // bold pure white
	ansiHeading = "\033[1;38;5;252m" // bold crisp light gray
	ansiCmd     = "\033[97m"         // bright white
	ansiArg     = "\033[38;5;244m"   // muted gray for <args> / [flags]
	ansiDesc    = "\033[38;5;248m"   // secondary light gray
	ansiMuted   = "\033[38;5;242m"   // subtle gray for version & hints
	ansiSummary = "\033[38;5;250m"   // soft white for tagline
)

// Render writes the formatted help document to w, enabling monochrome ANSI
// styling automatically when w is a color-capable TTY.
func (d Doc) Render(w io.Writer) {
	_, _ = io.WriteString(w, d.Format(isColorTTY(w)))
}

// Plain returns the unstyled plain-text rendering of d.
func (d Doc) Plain() string {
	return d.Format(false)
}

// Format renders d either with monochrome ANSI styling (styled=true) or as
// clean plain text (styled=false).
func (d Doc) Format(styled bool) string {
	var b strings.Builder
	colWidth := d.commandWidth()

	d.writeHeader(&b, styled)
	d.writeUsage(&b, styled)
	for _, sec := range d.Sections {
		writeSection(&b, sec, colWidth, styled)
	}
	d.writeHints(&b, styled)
	return b.String()
}

func (d Doc) writeHeader(b *strings.Builder, styled bool) {
	if d.Name == "" {
		return
	}
	b.WriteString(paint(d.Name, ansiTitle, styled))
	if d.Version != "" {
		b.WriteString("  ")
		b.WriteString(paint("v"+strings.TrimPrefix(d.Version, "v"), ansiMuted, styled))
	}
	b.WriteByte('\n')
	if d.Summary != "" {
		b.WriteString(paint(d.Summary, ansiSummary, styled))
		b.WriteByte('\n')
	}
}

func (d Doc) writeUsage(b *strings.Builder, styled bool) {
	if len(d.Usage) == 0 {
		return
	}
	b.WriteByte('\n')
	b.WriteString(paint("USAGE", ansiHeading, styled))
	b.WriteByte('\n')
	for _, u := range d.Usage {
		b.WriteString("  ")
		b.WriteString(styleCommand(u, styled))
		b.WriteByte('\n')
	}
}

func writeSection(b *strings.Builder, sec Section, colWidth int, styled bool) {
	if len(sec.Rows) == 0 && len(sec.Lines) == 0 {
		return
	}
	b.WriteByte('\n')
	b.WriteString(paint(strings.ToUpper(sec.Title), ansiHeading, styled))
	b.WriteByte('\n')
	for _, r := range sec.Rows {
		writeRow(b, r, colWidth, styled)
	}
	for _, line := range sec.Lines {
		b.WriteString("  ")
		b.WriteString(styleInlineCode(line, ansiDesc, styled))
		b.WriteByte('\n')
	}
}

func writeRow(b *strings.Builder, r Row, colWidth int, styled bool) {
	b.WriteString("  ")
	b.WriteString(styleCommand(r.Command, styled))
	if r.Summary == "" {
		b.WriteByte('\n')
		return
	}
	pad := colWidth - len(r.Command)
	if pad < 2 {
		b.WriteByte('\n')
		b.WriteString(strings.Repeat(" ", colWidth+2))
	} else {
		b.WriteString(strings.Repeat(" ", pad))
	}
	b.WriteString(paint(r.Summary, ansiDesc, styled))
	b.WriteByte('\n')
}

func (d Doc) writeHints(b *strings.Builder, styled bool) {
	if len(d.Hints) == 0 {
		return
	}
	b.WriteByte('\n')
	for _, h := range d.Hints {
		b.WriteString(styleInlineCode(h, ansiMuted, styled))
		b.WriteByte('\n')
	}
}

func (d Doc) commandWidth() int {
	const (
		minCol = 18
		maxCol = 38
		gutter = 3
	)
	widest := 0
	for _, sec := range d.Sections {
		for _, r := range sec.Rows {
			if len(r.Command) <= maxCol && len(r.Command) > widest {
				widest = len(r.Command)
			}
		}
	}
	width := widest + gutter
	if width < minCol {
		return minCol
	}
	return width
}

// styleCommand highlights literal command words in bright white and
// placeholders (<...>, [...], flags, |) in muted gray so commands scan cleanly.
func styleCommand(cmd string, styled bool) string {
	if !styled {
		return cmd
	}
	var b strings.Builder
	i := 0
	for i < len(cmd) {
		ch := cmd[i]
		if ch == '<' || ch == '[' {
			closeCh := byte('>')
			if ch == '[' {
				closeCh = ']'
			}
			end := findClose(cmd, i, ch, closeCh)
			b.WriteString(paint(cmd[i:end], ansiArg, true))
			i = end
			continue
		}
		if ch == '|' {
			b.WriteString(paint("|", ansiMuted, true))
			i++
			continue
		}
		start := i
		for i < len(cmd) && cmd[i] != '<' && cmd[i] != '[' && cmd[i] != '|' {
			i++
		}
		b.WriteString(styleWordChunk(cmd[start:i]))
	}
	return b.String()
}

func styleWordChunk(chunk string) string {
	var b strings.Builder
	i := 0
	for i < len(chunk) {
		if chunk[i] == ' ' {
			b.WriteByte(' ')
			i++
			continue
		}
		start := i
		for i < len(chunk) && chunk[i] != ' ' {
			i++
		}
		tok := chunk[start:i]
		if strings.HasPrefix(tok, "-") {
			b.WriteString(paint(tok, ansiArg, true))
		} else {
			b.WriteString(paint(tok, ansiCmd, true))
		}
	}
	return b.String()
}

func findClose(s string, start int, openCh, closeCh byte) int {
	depth := 0
	for i := start; i < len(s); i++ {
		if s[i] == openCh {
			depth++
		} else if s[i] == closeCh {
			depth--
			if depth == 0 {
				return i + 1
			}
		}
	}
	return len(s)
}

// styleInlineCode renders `code` spans in bright white on a TTY and strips
// backticks in plain text so hints stay clean in both modes.
func styleInlineCode(text, baseColor string, styled bool) string {
	if !strings.ContainsRune(text, '`') {
		return paint(text, baseColor, styled)
	}
	parts := strings.Split(text, "`")
	var b strings.Builder
	for i, part := range parts {
		if part == "" {
			continue
		}
		if i%2 == 1 {
			b.WriteString(paint(part, ansiCmd, styled))
		} else {
			b.WriteString(paint(part, baseColor, styled))
		}
	}
	return b.String()
}

func paint(s, code string, styled bool) string {
	if !styled || s == "" {
		return s
	}
	return code + s + ansiReset
}

func isColorTTY(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	if os.Getenv("CLICOLOR_FORCE") != "" && os.Getenv("CLICOLOR_FORCE") != "0" {
		return true
	}
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}
