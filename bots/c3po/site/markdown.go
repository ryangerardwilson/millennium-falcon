package main

import (
	"html/template"
	"net/url"
	"regexp"
	"strings"
)

var (
	codeInlineRe = regexp.MustCompile("`([^`\n]+)`")
	linkRe       = regexp.MustCompile(`\[([^\]\n]+)\]\(([^)\s]+)\)`)
	strongRe     = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	emRe         = regexp.MustCompile(`\*([^*]+)\*`)
)

type mdState struct {
	b       strings.Builder
	para    []string
	list    []string
	quote   []string
	inCode  bool
	codeLan string
	code    []string
}

func (s *mdState) flushPara() {
	if len(s.para) == 0 {
		return
	}
	s.b.WriteString("<p>")
	s.b.WriteString(inline(strings.Join(s.para, " ")))
	s.b.WriteString("</p>")
	s.para = nil
}

func (s *mdState) flushList() {
	if len(s.list) == 0 {
		return
	}
	s.b.WriteString("<ul>")
	for _, item := range s.list {
		s.b.WriteString("<li>")
		s.b.WriteString(inline(item))
		s.b.WriteString("</li>")
	}
	s.b.WriteString("</ul>")
	s.list = nil
}

func (s *mdState) flushQuote() {
	if len(s.quote) == 0 {
		return
	}
	s.b.WriteString("<blockquote><p>")
	s.b.WriteString(inline(strings.Join(s.quote, " ")))
	s.b.WriteString("</p></blockquote>")
	s.quote = nil
}

func (s *mdState) flushCode() {
	if !s.inCode {
		return
	}
	s.b.WriteString(`<div class="code-block">`)
	if s.codeLan != "" {
		s.b.WriteString(`<div class="code-lang">` + template.HTMLEscapeString(s.codeLan) + `</div>`)
	}
	s.b.WriteString("<pre><code>")
	s.b.WriteString(template.HTMLEscapeString(strings.Join(s.code, "\n")))
	s.b.WriteString("</code></pre></div>")
	s.inCode = false
	s.codeLan = ""
	s.code = nil
}

func (s *mdState) flushAll() {
	s.flushPara()
	s.flushList()
	s.flushQuote()
}

func markdown(src string) template.HTML {
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	var st mdState
	for _, raw := range lines {
		st.step(raw)
	}
	st.flushCode()
	st.flushAll()
	return template.HTML(st.b.String())
}

func (s *mdState) step(raw string) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(trimmed, "```") {
		if s.inCode {
			s.flushCode()
			return
		}
		s.flushAll()
		s.inCode = true
		s.codeLan = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
		return
	}
	if s.inCode {
		s.code = append(s.code, raw)
		return
	}
	switch {
	case trimmed == "":
		s.flushAll()
	case trimmed == "---" || trimmed == "***":
		s.flushAll()
		s.b.WriteString("<hr>")
	case strings.HasPrefix(trimmed, "### "):
		s.flushAll()
		s.b.WriteString("<h3>" + inline(strings.TrimPrefix(trimmed, "### ")) + "</h3>")
	case strings.HasPrefix(trimmed, "## "):
		s.flushAll()
		s.b.WriteString("<h2>" + inline(strings.TrimPrefix(trimmed, "## ")) + "</h2>")
	case strings.HasPrefix(trimmed, "# "):
		s.flushAll()
		s.b.WriteString("<h1>" + inline(strings.TrimPrefix(trimmed, "# ")) + "</h1>")
	case strings.HasPrefix(trimmed, "> "):
		s.flushPara()
		s.flushList()
		s.quote = append(s.quote, strings.TrimPrefix(trimmed, "> "))
	case strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* "):
		s.flushPara()
		s.flushQuote()
		s.list = append(s.list, trimmed[2:])
	default:
		s.flushList()
		s.flushQuote()
		s.para = append(s.para, trimmed)
	}
}

func inline(src string) string {
	src = template.HTMLEscapeString(src)
	var codes []string
	src = codeInlineRe.ReplaceAllStringFunc(src, func(match string) string {
		parts := codeInlineRe.FindStringSubmatch(match)
		idx := len(codes)
		codes = append(codes, "<code>"+parts[1]+"</code>")
		return "\x00CODE" + string(rune('A'+idx)) + "\x00"
	})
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
	for i, code := range codes {
		src = strings.ReplaceAll(src, "\x00CODE"+string(rune('A'+i))+"\x00", code)
	}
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
