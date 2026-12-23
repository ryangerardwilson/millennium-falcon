package main

import (
	"html/template"
	"net/url"
	"regexp"
	"strings"
)

var (
	linkRe   = regexp.MustCompile(`\[([^\]\n]+)\]\(([^)\s]+)\)`)
	strongRe = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	emRe     = regexp.MustCompile(`\*([^*]+)\*`)
)

func markdown(src string) template.HTML {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var b strings.Builder
	var para []string
	var list []string
	flush := func() {
		if len(para) == 0 {
			return
		}
		b.WriteString("<p>")
		b.WriteString(inline(strings.Join(para, " ")))
		b.WriteString("</p>")
		para = nil
	}
	flushList := func() {
		if len(list) == 0 {
			return
		}
		b.WriteString("<ul>")
		for _, item := range list {
			b.WriteString("<li>")
			b.WriteString(inline(item))
			b.WriteString("</li>")
		}
		b.WriteString("</ul>")
		list = nil
	}
	for _, line := range lines {
		writeBlock(&b, &para, &list, strings.TrimSpace(line), flush, flushList)
	}
	flush()
	flushList()
	return template.HTML(b.String())
}

func writeBlock(b *strings.Builder, para, list *[]string, line string, flush, flushList func()) {
	switch {
	case line == "":
		flush()
		flushList()
	case strings.HasPrefix(line, "### "):
		flush()
		flushList()
		b.WriteString("<h3>" + inline(strings.TrimPrefix(line, "### ")) + "</h3>")
	case strings.HasPrefix(line, "## "):
		flush()
		flushList()
		b.WriteString("<h2>" + inline(strings.TrimPrefix(line, "## ")) + "</h2>")
	case strings.HasPrefix(line, "# "):
		flush()
		flushList()
		b.WriteString("<h1>" + inline(strings.TrimPrefix(line, "# ")) + "</h1>")
	case strings.HasPrefix(line, "- "):
		flush()
		*list = append(*list, strings.TrimPrefix(line, "- "))
	default:
		flushList()
		*para = append(*para, line)
	}
}

func inline(src string) string {
	src = template.HTMLEscapeString(src)
	src = linkRe.ReplaceAllStringFunc(src, func(match string) string {
		parts := linkRe.FindStringSubmatch(match)
		if len(parts) != 3 || !safeHref(parts[2]) {
			if len(parts) > 1 {
				return parts[1]
			}
			return match
		}
		return `<a href="` + parts[2] + `">` + parts[1] + `</a>`
	})
	src = strongRe.ReplaceAllString(src, "<strong>$1</strong>")
	src = emRe.ReplaceAllString(src, "<em>$1</em>")
	return src
}

func safeHref(raw string) bool {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//") && !strings.ContainsAny(raw, " \"'<>") {
		return true
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "https" || parsed.Scheme == "http") && parsed.Host != ""
}

func emphasis(src string) template.HTML {
	parts := strings.Split(src, "*")
	var b strings.Builder
	for i, part := range parts {
		if i%2 == 1 {
			b.WriteString("<em>")
			b.WriteString(template.HTMLEscapeString(part))
			b.WriteString("</em>")
			continue
		}
		b.WriteString(template.HTMLEscapeString(part))
	}
	return template.HTML(b.String())
}

// excerpt is the first paragraph of a markdown body as plain text, cut near 200 characters.
func excerpt(body string) string {
	var words []string
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" && len(words) > 0 {
			break
		}
		if line == "" || (len(words) == 0 && strings.HasPrefix(line, "#")) {
			continue
		}
		words = append(words, strings.Fields(strings.TrimPrefix(line, "- "))...)
	}
	text := linkRe.ReplaceAllString(strings.Join(words, " "), "$1")
	text = strings.NewReplacer("**", "", "*", "").Replace(text)
	runes := []rune(text)
	if len(runes) <= 200 {
		return text
	}
	cut := string(runes[:200])
	if i := strings.LastIndex(cut, " "); i > 120 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,;:.") + "…"
}
