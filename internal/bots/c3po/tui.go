package c3po

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type screen int

const (
	scrMenu screen = iota
	scrReleases
	scrLanding
	scrPages
	scrKeys
)

type inputMode int

const (
	modeList inputMode = iota
	modePrompt
	modeConfirm
)

type model struct {
	client   *Client
	origin   string
	readKey  func() (string, error)
	releases []Release
	landing  *Landing
	pages    []Page
	keys     []Key
	screen   screen
	mode     inputMode
	cursor   int
	status   string
	loading  bool
	busy     bool
	help     bool
	width    int
	height   int
	prompt   string
	draft    string
	action   string
	target   string
	targetID int64
	exit     int
}

type (
	keyLoadedMsg struct {
		token string
		err   error
	}
	releasesLoadedMsg struct {
		items []Release
		err   error
	}
	landingLoadedMsg struct {
		item Landing
		err  error
	}
	pagesLoadedMsg struct {
		items []Page
		err   error
	}
	keysLoadedMsg struct {
		items []Key
		err   error
	}
	actionDoneMsg struct {
		status string
		err    error
		reload screen
	}
	vimDoneMsg struct {
		err          error
		path, before string
	}
)

func newModel(origin, token string, read func() (string, error)) model {
	m := model{origin: origin, readKey: read, width: 80, height: 24}
	if token = strings.TrimSpace(token); token != "" {
		m.client = &Client{Origin: origin, Token: token}
	}
	return m
}

func (m model) Init() tea.Cmd {
	if m.client != nil {
		return nil
	}
	read := m.readKey
	return func() tea.Msg {
		tok, err := read()
		return keyLoadedMsg{token: strings.TrimSpace(tok), err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
		return m, nil
	case keyLoadedMsg:
		if v.err != nil {
			m.status = "api key error: " + v.err.Error()
			return m, nil
		}
		m.client = &Client{Origin: m.origin, Token: v.token}
		m.status = "holonet link established"
		return m, nil
	case releasesLoadedMsg:
		m.loading = false
		if v.err != nil {
			m.status = friendlyErr(v.err)
			return m, nil
		}
		m.releases = v.items
		m.clamp(len(m.releases))
		return m, nil
	case landingLoadedMsg:
		m.loading = false
		if v.err != nil {
			m.status = friendlyErr(v.err)
			return m, nil
		}
		l := v.item
		m.landing = &l
		m.clamp(len(m.landingRows()))
		return m, nil
	case pagesLoadedMsg:
		m.loading = false
		if v.err != nil {
			m.status = friendlyErr(v.err)
			return m, nil
		}
		m.pages = v.items
		m.clamp(len(m.pages))
		return m, nil
	case keysLoadedMsg:
		m.loading = false
		if v.err != nil {
			m.status = friendlyErr(v.err)
			return m, nil
		}
		m.keys = v.items
		m.clamp(len(m.keys))
		return m, nil
	case actionDoneMsg:
		m.busy = false
		if v.err != nil {
			m.status = friendlyErr(v.err)
			return m, nil
		}
		m.status = v.status
		m.loading = v.reload != scrMenu
		return m, m.loadScreen(v.reload)
	case vimDoneMsg:
		return m.handleVimDone(v)
	case tea.KeyMsg:
		return m.handleKey(v)
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if k == "ctrl+c" {
		m.exit = quitCodeApp
		return m, tea.Quit
	}
	if m.help {
		if k == "?" || k == "esc" || k == "q" || k == "enter" {
			m.help = false
		}
		return m, nil
	}
	if m.mode == modePrompt {
		return m.handlePromptKey(msg)
	}
	if m.mode == modeConfirm {
		return m.handleConfirmKey(k)
	}
	return m.handleListKey(k)
}

func (m model) handleListKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "q":
		m.exit = quitCodeApp
		return m, tea.Quit
	case "?":
		m.help = true
		return m, nil
	case "h", "esc", "left":
		if m.screen != scrMenu {
			m.screen = scrMenu
			m.cursor = 0
			m.status = ""
		}
		return m, nil
	case "j", "down":
		m.move(1, m.listLen())
		return m, nil
	case "k", "up":
		m.move(-1, m.listLen())
		return m, nil
	case "v":
		_ = exec.Command("xdg-open", m.origin).Start()
		m.status = "opened " + m.origin
		return m, nil
	case "r":
		if m.loading || m.busy {
			return m, nil
		}
		m.loading = m.screen != scrMenu
		return m, m.loadScreen(m.screen)
	case "enter", "l", "right":
		if m.busy {
			return m, nil
		}
		return m.openSelected()
	case "n":
		if m.busy {
			return m, nil
		}
		return m.startNew()
	case "p":
		if m.busy {
			return m, nil
		}
		return m.togglePublishOrPhoto()
	case "x":
		if m.busy {
			return m, nil
		}
		return m.startDelete()
	}
	return m, nil
}

func (m model) openSelected() (tea.Model, tea.Cmd) {
	if m.screen == scrMenu {
		if m.client == nil {
			m.status = "waiting for API key..."
			return m, nil
		}
		targets := []screen{scrReleases, scrLanding, scrPages, scrKeys}
		if m.cursor >= 0 && m.cursor < len(targets) {
			m.screen = targets[m.cursor]
			m.cursor = 0
			m.status = ""
			m.loading = true
			return m, m.loadScreen(m.screen)
		}
		return m, nil
	}
	switch m.screen {
	case scrReleases:
		if m.cursor >= len(m.releases) {
			return m, nil
		}
		rel := m.releases[m.cursor]
		m.action = "edit-release"
		m.target = rel.Slug
		return m, openVim(formatReleaseDoc(rel))
	case scrPages:
		if m.cursor >= len(m.pages) {
			return m, nil
		}
		pg := m.pages[m.cursor]
		m.action = "edit-page"
		m.target = pg.Slug
		return m, openVim(pg.Title + "\n\n" + pg.Body)
	case scrLanding:
		rows := m.landingRows()
		if m.cursor >= len(rows) {
			return m, nil
		}
		row := rows[m.cursor]
		m.mode = modePrompt
		m.action = "edit-landing"
		m.target = row.key
		m.prompt = row.label
		m.draft = row.value
		return m, nil
	}
	return m, nil
}

func (m model) startNew() (tea.Model, tea.Cmd) {
	if m.client == nil {
		return m, nil
	}
	switch m.screen {
	case scrReleases:
		m.action = "new-release"
		m.target = ""
		today := time.Now().Format("2006-01-02")
		tpl := formatReleaseDoc(Release{DateKey: today, Title: "New Ship's Log", Subtitle: "", Status: "draft", Tags: []string{"engineering"}})
		return m, openVim(tpl)
	case scrPages:
		m.mode = modePrompt
		m.action = "new-page"
		m.prompt = "page slug"
		m.draft = ""
		return m, nil
	case scrKeys:
		m.mode = modePrompt
		m.action = "new-key"
		m.prompt = "key name"
		m.draft = ""
		return m, nil
	}
	return m, nil
}

func (m model) togglePublishOrPhoto() (tea.Model, tea.Cmd) {
	if m.client == nil {
		return m, nil
	}
	if m.screen == scrReleases && m.cursor < len(m.releases) {
		rel := m.releases[m.cursor]
		if rel.Status == "published" {
			rel.Status = "draft"
		} else {
			rel.Status = "published"
		}
		m.busy = true
		c := m.client
		return m, func() tea.Msg {
			updated, err := c.UpdateRelease(rel.Slug, rel)
			if err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: updated.Slug + " -> " + updated.Status, reload: scrReleases}
		}
	}
	if m.screen == scrLanding {
		m.mode = modePrompt
		m.action = "upload-portrait"
		m.prompt = "portrait image path"
		m.draft = ""
		return m, nil
	}
	return m, nil
}

func (m model) startDelete() (tea.Model, tea.Cmd) {
	if m.client == nil {
		return m, nil
	}
	switch m.screen {
	case scrReleases:
		if m.cursor >= len(m.releases) {
			return m, nil
		}
		rel := m.releases[m.cursor]
		m.mode = modeConfirm
		m.action = "delete-release"
		m.target = rel.Slug
		m.prompt = "delete release " + rel.Slug + "? (y/n)"
	case scrPages:
		if m.cursor >= len(m.pages) {
			return m, nil
		}
		pg := m.pages[m.cursor]
		m.mode = modeConfirm
		m.action = "delete-page"
		m.target = pg.Slug
		m.prompt = "delete page " + pg.Slug + "? (y/n)"
	case scrKeys:
		if m.cursor >= len(m.keys) {
			return m, nil
		}
		key := m.keys[m.cursor]
		m.mode = modeConfirm
		m.action = "delete-key"
		m.targetID = key.ID
		m.prompt = "delete key " + key.Name + "? (y/n)"
	}
	return m, nil
}

func (m model) handlePromptKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = modeList
		return m, nil
	case "backspace":
		if len(m.draft) > 0 {
			m.draft = m.draft[:len(m.draft)-1]
		}
		return m, nil
	case "enter":
		val := strings.TrimSpace(m.draft)
		m.mode = modeList
		return m.submitPrompt(val)
	default:
		if msg.Type == tea.KeyRunes || msg.Type == tea.KeySpace {
			m.draft += msg.String()
		}
		return m, nil
	}
}

func (m model) submitPrompt(val string) (tea.Model, tea.Cmd) {
	c := m.client
	switch m.action {
	case "edit-landing":
		if m.landing == nil {
			return m, nil
		}
		m.busy = true
		next := *m.landing
		setLandingField(&next, m.target, val)
		return m, func() tea.Msg {
			_, err := c.PutLanding(next)
			if err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "saved landing", reload: scrLanding}
		}
	case "upload-portrait":
		if val == "" {
			return m, nil
		}
		m.busy = true
		return m, func() tea.Msg {
			raw, err := os.ReadFile(val)
			if err != nil {
				return actionDoneMsg{err: err}
			}
			if _, err := c.PutMedia("portrait", raw); err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "uploaded portrait", reload: scrLanding}
		}
	case "new-page":
		if val == "" {
			return m, nil
		}
		m.action = "edit-page"
		m.target = val
		return m, openVim(strings.Title(val) + "\n\n")
	case "new-key":
		if val == "" {
			return m, nil
		}
		m.busy = true
		return m, func() tea.Msg {
			k, err := c.CreateKey(val)
			if err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "created key: " + k.Token, reload: scrKeys}
		}
	}
	return m, nil
}

func (m model) handleConfirmKey(k string) (tea.Model, tea.Cmd) {
	m.mode = modeList
	if k != "y" && k != "Y" {
		m.status = "cancelled"
		return m, nil
	}
	c := m.client
	switch m.action {
	case "delete-release":
		m.busy = true
		slug := m.target
		return m, func() tea.Msg {
			if err := c.DeleteRelease(slug); err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "deleted " + slug, reload: scrReleases}
		}
	case "delete-page":
		m.busy = true
		slug := m.target
		return m, func() tea.Msg {
			if err := c.DeletePage(slug); err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "deleted " + slug, reload: scrPages}
		}
	case "delete-key":
		m.busy = true
		id := m.targetID
		return m, func() tea.Msg {
			if err := c.DeleteKey(id); err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "deleted key", reload: scrKeys}
		}
	}
	return m, nil
}

func (m model) handleVimDone(msg vimDoneMsg) (tea.Model, tea.Cmd) {
	raw, err := os.ReadFile(msg.path)
	_ = os.Remove(msg.path)
	if msg.err != nil || err != nil {
		m.status = "editor did not save"
		return m, nil
	}
	text := string(raw)
	if text == msg.before {
		m.status = "unchanged"
		return m, nil
	}
	c := m.client
	switch m.action {
	case "edit-release", "new-release":
		rel, perr := parseReleaseDoc(text)
		if perr != nil {
			m.status = perr.Error()
			return m, nil
		}
		m.busy = true
		isNew := m.action == "new-release"
		slug := m.target
		return m, func() tea.Msg {
			var out Release
			var saveErr error
			if isNew {
				out, saveErr = c.CreateRelease(rel)
			} else {
				out, saveErr = c.UpdateRelease(slug, rel)
			}
			if saveErr != nil {
				return actionDoneMsg{err: saveErr}
			}
			return actionDoneMsg{status: "saved " + out.Slug, reload: scrReleases}
		}
	case "edit-page":
		m.busy = true
		title, body := splitTitleBody(text)
		slug := m.target
		return m, func() tea.Msg {
			if _, err := c.PutPage(slug, Page{Slug: slug, Title: title, Body: body}); err != nil {
				return actionDoneMsg{err: err}
			}
			return actionDoneMsg{status: "saved page " + slug, reload: scrPages}
		}
	}
	return m, nil
}

func (m model) loadScreen(s screen) tea.Cmd {
	if m.client == nil {
		return nil
	}
	c := m.client
	switch s {
	case scrReleases:
		return func() tea.Msg { items, err := c.ListReleases(); return releasesLoadedMsg{items: items, err: err} }
	case scrLanding:
		return func() tea.Msg { item, err := c.GetLanding(); return landingLoadedMsg{item: item, err: err} }
	case scrPages:
		return func() tea.Msg { items, err := c.ListPages(); return pagesLoadedMsg{items: items, err: err} }
	case scrKeys:
		return func() tea.Msg { items, err := c.ListKeys(); return keysLoadedMsg{items: items, err: err} }
	default:
		return nil
	}
}

func (m model) View() string {
	if m.help {
		return "mf c3po — Ship's Log & Website Admin\n\nj/k move · Enter/l edit · n new · p toggle publish/portrait · x delete · r refresh · v open site · h back · q quit\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "c3po  %s\n\n", m.origin)
	switch m.screen {
	case scrMenu:
		m.writeChoices(&b, []string{"Ship's Log (Releases)", "Landing", "Pages", "API keys"})
	case scrReleases:
		m.renderReleases(&b)
	case scrLanding:
		m.renderLanding(&b)
	case scrPages:
		m.renderPages(&b)
	case scrKeys:
		m.renderKeys(&b)
	}
	if m.mode == modePrompt {
		fmt.Fprintf(&b, "\n%s: %s", m.prompt, m.draft)
	}
	if m.mode == modeConfirm {
		fmt.Fprintf(&b, "\n%s", m.prompt)
	}
	if m.busy {
		b.WriteString("\nworking...")
	} else if m.status != "" {
		fmt.Fprintf(&b, "\n%s", m.status)
	}
	b.WriteString("\n")
	return b.String()
}

func (m model) cursorMark(i int) string {
	if i == m.cursor {
		return "> "
	}
	return "  "
}

func (m model) renderReleases(b *strings.Builder) {
	if m.loading && len(m.releases) == 0 {
		b.WriteString("  (loading releases...)\n")
		return
	}
	if len(m.releases) == 0 {
		b.WriteString("  (no releases — press n to write one)\n")
		return
	}
	for i, r := range m.releases {
		fmt.Fprintf(b, "%s%-10s  %-9s  %s\n", m.cursorMark(i), r.DateKey, r.Status, r.Title)
	}
}

func (m model) renderLanding(b *strings.Builder) {
	if m.loading && m.landing == nil {
		b.WriteString("  (loading landing...)\n")
		return
	}
	for i, row := range m.landingRows() {
		fmt.Fprintf(b, "%s%-16s  %s\n", m.cursorMark(i), row.label, row.value)
	}
}

func (m model) renderPages(b *strings.Builder) {
	if m.loading && len(m.pages) == 0 {
		b.WriteString("  (loading pages...)\n")
		return
	}
	if len(m.pages) == 0 {
		b.WriteString("  (no pages — press n to create one)\n")
		return
	}
	for i, p := range m.pages {
		fmt.Fprintf(b, "%s%-16s  %s\n", m.cursorMark(i), p.Slug, p.Title)
	}
}

func (m model) renderKeys(b *strings.Builder) {
	if m.loading && len(m.keys) == 0 {
		b.WriteString("  (loading API keys...)\n")
		return
	}
	if len(m.keys) == 0 {
		b.WriteString("  (no API keys — press n to create one)\n")
		return
	}
	for i, k := range m.keys {
		fmt.Fprintf(b, "%s%-16s  %s\n", m.cursorMark(i), k.Name, k.Prefix)
	}
}

// friendlyErr turns raw HTTP or transport errors into plain-language TUI guidance (UI-7).
func friendlyErr(err error) string {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "401"):
		return "authentication failed: check your C-3PO API key"
	case strings.Contains(msg, "404"):
		return "item not found on server (press r to refresh)"
	case strings.Contains(msg, "connection refused"):
		return "cannot reach site server — is it running?"
	default:
		return msg
	}
}

func (m model) writeChoices(b *strings.Builder, labels []string) {
	for i, label := range labels {
		mark := "  "
		if i == m.cursor {
			mark = "> "
		}
		fmt.Fprintf(b, "%s%s\n", mark, label)
	}
}

type kvRow struct{ key, label, value string }

func (m model) landingRows() []kvRow {
	if m.landing == nil {
		return nil
	}
	l := m.landing
	return []kvRow{
		{"beacon", "beacon", l.Beacon},
		{"hero", "hero", l.Hero},
		{"lede", "lede", l.Lede},
		{"about_heading", "about heading", l.AboutHeading},
		{"about_text", "about text", l.AboutText},
		{"meta_title", "meta title", l.MetaTitle},
		{"meta_description", "meta description", l.MetaDescription},
		{"brand_full", "brand full", l.BrandFull},
		{"brand_short", "brand short", l.BrandShort},
		{"footer_name", "footer name", l.FooterName},
	}
}

func setLandingField(l *Landing, key, val string) {
	switch key {
	case "beacon":
		l.Beacon = val
	case "hero":
		l.Hero = val
	case "lede":
		l.Lede = val
	case "about_heading":
		l.AboutHeading = val
	case "about_text":
		l.AboutText = val
	case "meta_title":
		l.MetaTitle = val
	case "meta_description":
		l.MetaDescription = val
	case "brand_full":
		l.BrandFull = val
	case "brand_short":
		l.BrandShort = val
	case "footer_name":
		l.FooterName = val
	}
}

func (m model) listLen() int {
	switch m.screen {
	case scrMenu:
		return 4
	case scrReleases:
		return len(m.releases)
	case scrLanding:
		return len(m.landingRows())
	case scrPages:
		return len(m.pages)
	case scrKeys:
		return len(m.keys)
	default:
		return 0
	}
}

func (m *model) clamp(n int) {
	if n <= 0 {
		m.cursor = 0
		return
	}
	if m.cursor >= n {
		m.cursor = n - 1
	}
}

func (m *model) move(delta, n int) {
	if n <= 0 {
		m.cursor = 0
		return
	}
	m.cursor = (m.cursor + delta + n) % n
}

func openVim(text string) tea.Cmd {
	file, err := os.CreateTemp("", "c3po-*.md")
	if err != nil {
		return func() tea.Msg { return actionDoneMsg{err: err} }
	}
	path := file.Name()
	_, _ = file.WriteString(text)
	_ = file.Close()
	cmd := exec.Command("vim", path)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return vimDoneMsg{err: err, path: path, before: text}
	})
}

func formatReleaseDoc(r Release) string {
	var b strings.Builder
	b.WriteString("title: " + r.Title + "\n")
	b.WriteString("subtitle: " + r.Subtitle + "\n")
	b.WriteString("date: " + r.DateKey + "\n")
	b.WriteString("status: " + r.Status + "\n")
	b.WriteString("tags: " + strings.Join(r.Tags, ", ") + "\n")
	b.WriteString("repos: " + strings.Join(r.Repos, ", ") + "\n")
	b.WriteString("---\n")
	b.WriteString(r.Body)
	if !strings.HasSuffix(r.Body, "\n") {
		b.WriteString("\n")
	}
	return b.String()
}

func parseReleaseDoc(raw string) (Release, error) {
	parts := strings.SplitN(strings.ReplaceAll(raw, "\r\n", "\n"), "\n---\n", 2)
	if len(parts) != 2 {
		return Release{}, fmt.Errorf("missing --- header separator")
	}
	var r Release
	for _, line := range strings.Split(parts[0], "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		v = strings.TrimSpace(v)
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "title":
			r.Title = v
		case "subtitle":
			r.Subtitle = v
		case "date":
			r.DateKey = v
		case "status":
			r.Status = v
		case "tags":
			r.Tags = splitTrim(v)
		case "repos":
			r.Repos = splitTrim(v)
		}
	}
	r.Body = strings.TrimSpace(parts[1])
	if r.Title == "" || r.Body == "" {
		return Release{}, fmt.Errorf("title and body are required")
	}
	return r, nil
}

func splitTrim(csv string) []string {
	var out []string
	for _, s := range strings.Split(csv, ",") {
		if t := strings.TrimSpace(s); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func splitTitleBody(text string) (string, string) {
	lines := strings.SplitN(strings.TrimSpace(text), "\n", 2)
	if len(lines) == 1 {
		return strings.TrimSpace(lines[0]), ""
	}
	return strings.TrimSpace(lines[0]), strings.TrimSpace(lines[1])
}
