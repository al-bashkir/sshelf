package ui

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/al-bashkir/sshelf/internal/config"
)

// tagged has the hosts db1 (prod, db), web1 (prod, web), web2 (stage, web)
// and prodmon, which has no tags.
func tagged(o *Options) {
	o.Hosts = []string{"db1", "web1", "web2", "prodmon"}
	o.Inventory.Hosts = []config.Host{
		{Host: "db1", Tags: []string{"prod", "db"}},
		{Host: "web1", Tags: []string{"prod", "web"}},
		{Host: "web2", Tags: []string{"Stage", "web"}},
	}
}

// savedTags gives the tags in the [[hosts]] entry of host; ok is false when
// it has no entry.
func savedTags(t *testing.T, m *appModel, host string) (tags []string, ok bool) {
	t.Helper()
	i, hc := findHostConfig(savedInventory(t, m), host)
	return hc.Tags, i >= 0
}

func TestTagKey(t *testing.T) {
	open := map[string]func(*appModel){
		"hosts":       func(m *appModel) {},
		"group hosts": func(m *appModel) { m.Update(openGroupHostsMsg{index: 0}); sendKeys(m, "j") }, // web, db
	}
	for name, open := range open {
		t.Run(name, func(t *testing.T) {
			m := routerApp(t)
			open(m) // the cursor is on db, which has no config
			sendKeys(m, "t")
			screenShows(t, m, []string{" > db > Tags", "tags: prod db", "↵ save", "Esc cancel"}) // the example
			typeText(m, "sql,#prod")
			pressApp(m, "enter")
			screenShows(t, m, []string{"db  ⚙   sql   prod ", "saved"}, "Esc cancel")
			if got, _ := savedTags(t, m, "db"); !slices.Equal(got, []string{"sql", "prod"}) {
				t.Fatalf("saved %q, want sql and prod", got)
			}

			// The popup starts with the tags the host has. Esc drops the edit.
			sendKeys(m, "t")
			screenShows(t, m, []string{"tags: sql prod"})
			typeText(m, "x")
			pressApp(m, "esc")
			if got, _ := savedTags(t, m, "db"); !slices.Equal(got, []string{"sql", "prod"}) {
				t.Fatalf("Esc saved %q", got)
			}

			// What the user types is a new tag, not the end of the last one.
			sendKeys(m, "t", "x")
			pressApp(m, "enter")
			if got, _ := savedTags(t, m, "db"); !slices.Equal(got, []string{"sql", "prod", "x"}) {
				t.Fatalf("saved %q, want x added", got)
			}

			// A removed tag leaves a search for it.
			sendKeys(m, "/", "#", "s", "q", "l", "enter", "t", "ctrl+u")
			pressApp(m, "enter")
			screenShows(t, m, []string{`No matches for "#sql"`})
			if got, ok := savedTags(t, m, "db"); !ok || len(got) != 0 {
				t.Fatalf("cleared: tags %q, entry %v; want the entry with no tags", got, ok)
			}
		})
	}
}

// tagsInUse is routerApp with the tags prod, preprod and stage on web. The
// cursor is on db, which has none.
func tagsInUse(t *testing.T) *appModel {
	m := routerApp(t)
	m.opts.Inventory.Hosts[0].Tags = []string{"prod", "preprod", "stage"}
	m.hosts.opts.Inventory = m.opts.Inventory
	return m
}

func TestTagPickFromTagsInUse(t *testing.T) {
	for name, open := range map[string]func(*appModel){
		"hosts":       func(m *appModel) {},
		"group hosts": func(m *appModel) { m.Update(openGroupHostsMsg{index: 0}); sendKeys(m, "j") },
	} {
		t.Run(name, func(t *testing.T) {
			m := tagsInUse(t)
			open(m)
			sendKeys(m, "t")
			screenShows(t, m, []string{"↵ save  Esc cancel"}, "Tags in use")
			sendKeys(m, "p", "r")
			screenShows(t, m, []string{"tags: pr ", "Tags in use", "▸ pr (as typed)", "  prod ", "  preprod ", "Ctrl+j/k pick"}, "stage")
			for _, c := range []struct{ key, want string }{
				{"ctrl+j", "prod"},
				{"ctrl+j", "preprod"},
				{"ctrl+j", "pr"}, // around, back to the typed text
				{"ctrl+k", "preprod"},
				{"ctrl+k", "prod"},
			} {
				sendKeys(m, c.key)
				screenShows(t, m, []string{"tags: " + c.want + " ", "▸ " + c.want + " "})
			}
			sendKeys(m, "space")
			screenShows(t, m, []string{"tags: prod "}, "Tags in use")
			sendKeys(m, "s", "ctrl+j")
			pressApp(m, "enter")
			if got, _ := savedTags(t, m, "db"); !slices.Equal(got, []string{"prod", "stage"}) {
				t.Fatalf("saved %q, want prod and stage", got)
			}
		})
	}
}

func TestTagPickOffers(t *testing.T) {
	for typed, want := range map[string][]string{
		"":          nil,
		"#":         nil,
		"zz":        nil,
		"PR":        {"PR", "prod", "preprod"}, // ignores case
		"#pr":       {"#pr", "prod", "preprod"},
		"new,st":    {"st", "stage"},
		"prod":      {"prod", "preprod"}, // a tag in the input is not offered again
		"prod pr":   {"pr", "preprod"},
		"prod,":     nil,
		"stage sta": nil,
	} {
		m := tagsInUse(t)
		sendKeys(m, "t")
		typeText(m, typed)
		var got []string
		if p := m.hosts.tagPick; p != nil {
			for _, o := range p.options {
				got = append(got, o.Value)
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%q offers %q, want %q", typed, got, want)
		}
	}
}

// The tag goes in for the word at the cursor, also in the middle of the text.
func TestTagPickInTheMiddle(t *testing.T) {
	m := tagsInUse(t)
	sendKeys(m, "t")
	typeText(m, "ümit,pr zz")
	sendKeys(m, "left", "left", "left", "left", "ctrl+j", "x") // the cursor was in p|r
	if got := m.hosts.tagInput.Value(); got != "ümit,prodx zz" {
		t.Fatalf("input %q, want prod for pr, then x", got)
	}
}

func TestTagPickLeavesOtherKeysAlone(t *testing.T) {
	m := tagsInUse(t)
	sendKeys(m, "t")
	typeText(m, "zz")
	sendKeys(m, "ctrl+j", "left", "ctrl+k") // no list: Ctrl+k cuts to the end, as before
	if got := m.hosts.tagInput.Value(); got != "z" {
		t.Fatalf("input %q, want z", got)
	}
	// A new tag that is like one in use is saved as typed.
	sendKeys(m, "ctrl+u", "p", "r")
	pressApp(m, "enter")
	if got, _ := savedTags(t, m, "db"); !slices.Equal(got, []string{"pr"}) {
		t.Fatalf("saved %q, want pr", got)
	}
	// Esc drops the list with the popup.
	sendKeys(m, "t", "s", "t")
	screenShows(t, m, []string{"Tags in use"})
	sendKeys(m, "esc", "t")
	screenShows(t, m, []string{"tags: pr "}, "Tags in use")
}

// The list opens under the input, which stays on its row, and fits the window.
func TestTagPickFitsTheWindow(t *testing.T) {
	inputRow := func(lines []string) int {
		return slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "tags: ") })
	}
	for _, c := range []struct{ h, rows int }{{40, 6}, {22, 6}, {21, 5}, {16, 3}, {12, 1}, {11, 0}} {
		m := tagsInUse(t)
		for i := range 9 {
			m.hosts.opts.Inventory.Hosts[0].Tags = append(m.hosts.opts.Inventory.Hosts[0].Tags, fmt.Sprintf("pr%d", i))
		}
		m.Update(tea.WindowSizeMsg{Width: 100, Height: c.h})
		sendKeys(m, "t")
		before := inputRow(strings.Split(plainView(m), "\n"))
		sendKeys(m, "p")
		v := plainView(m)
		lines := strings.Split(v, "\n")
		if len(lines) != c.h || inputRow(lines) != before {
			t.Errorf("height %d: %d lines, input on row %d, was %d:\n%s", c.h, len(lines), inputRow(lines), before, v)
		}
		top := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Tags in use") })
		rows := 0
		if top >= 0 {
			rows = slices.IndexFunc(lines[top:], func(l string) bool { return strings.Contains(l, "└") }) - 1
		}
		if rows != c.rows || (top >= 0) != (c.rows > 0) { // with no room for a row, no empty box either
			t.Errorf("height %d: the list has %d rows, want %d:\n%s", c.h, rows, c.rows, v)
		}
	}
}

func TestTagKeyKeepsTheHostConfig(t *testing.T) {
	m := routerApp(t)
	sendKeys(m, "j", "t") // web, user w
	typeText(m, "www")
	pressApp(m, "enter")
	if hs := savedInventory(t, m).Hosts; len(hs) != 1 || hs[0].User != "w" || !slices.Equal(hs[0].Tags, []string{"www"}) {
		t.Fatalf("saved %+v, want web with user w and the tag www", hs)
	}
	sendKeys(m, "t")
	screenShows(t, m, []string{"tags: www"}) // else Enter would drop it
	pressApp(m, "esc")
	// The host form does not show tags, and a save there keeps them.
	h, err := applyHostValues(map[string]string{"host": "web", "user": "new"}, config.Host{Host: "web", Tags: []string{"www"}})
	if err != nil || !slices.Equal(h.Tags, []string{"www"}) {
		t.Fatalf("the form saved tags %q (err %v), want www", h.Tags, err)
	}
}

func TestTagKeyWithNothingToDo(t *testing.T) {
	// Enter with no change writes nothing: db must not get an empty entry.
	m := routerApp(t)
	sendKeys(m, "t")
	pressApp(m, "enter")
	if m.hosts.tagHost != "" || !m.hosts.toast.empty() || len(m.opts.Inventory.Hosts) != 1 {
		t.Fatalf("popup on %q, toast %q, hosts %+v; want it closed and nothing saved", m.hosts.tagHost, m.hosts.toast.text, m.opts.Inventory.Hosts)
	}
	// In the search box, t is a letter.
	if sendKeys(m, "/", "t"); m.hosts.tagHost != "" || m.hosts.search.Value() != "t" {
		t.Fatalf("t in the search box: popup on %q, query %q", m.hosts.tagHost, m.hosts.search.Value())
	}
	// No host under the cursor: an empty list, or a subgroup row.
	none, sub := hostsScreen(func(o *Options) { o.Hosts = nil }), subgroups()
	on(none, "t")
	wantToast(t, "hosts", none.toast, "no host selected", toastWarn)
	on(sub, "t")
	wantToast(t, "group hosts", sub.toast, "no host selected", toastWarn)

	m = routerApp(t)
	blockSaves(t, m)
	sendKeys(m, "t", "x")
	pressApp(m, "enter")
	wantErrToast(t, "hosts", m.hosts.toast)
}

func TestParseTags(t *testing.T) {
	for in, want := range map[string][]string{
		"":                         nil,
		" , ":                      nil,
		"prod":                     {"prod"},
		" #web, prod  db,,web ,# ": {"web", "prod", "db"}, // as typed in a search; each once
	} {
		if got := parseTags(in); !slices.Equal(got, want) {
			t.Errorf("%q gives tags %q, want %q", in, got, want)
		}
	}
}

func TestSearchByTag(t *testing.T) {
	for query, want := range map[string][]string{
		"#prod":      {"db1", "web1"},
		"#PRO":       {"db1", "web1"}, // the start of a tag is enough
		"#stage":     {"web2"},
		"#rod":       nil,
		"#prod #web": {"web1"}, // every tag must match
		"#web 2":     {"web2"}, // and the name, for the other words
		"2 #prod":    nil,
		"#":          {"db1", "web1", "web2", "prodmon"}, // still typing
		"prod":       {"prodmon", "db1", "web1"},         // names first, then tags
		"db":         {"db1"},                            // name and tag: once
		"zz":         nil,
	} {
		m := hostsScreen(tagged)
		m.applyFilter(query)
		if got := shownHosts(m); !slices.Equal(got, want) {
			t.Errorf("%q shows %v, want %v", query, got, want)
		}
	}
	// A hidden host stays hidden.
	m := hostsScreen(func(o *Options) { tagged(o); o.Inventory.Hosts[0].Hidden = true })
	on(m, "/", "#", "p", "r", "o", "d")
	if got := shownHosts(m); !slices.Equal(got, []string{"web1"}) {
		t.Errorf("#prod shows %v, want web1 only", got)
	}
}

func TestTagsShowOnEveryHostList(t *testing.T) {
	inGroup := func(o *Options) {
		tagged(o)
		o.Inventory.Groups[0].Hosts = o.Hosts
	}
	opts := Options{Config: config.DefaultConfig()}
	tagged(&opts)
	picker := newHostPickerModel(opts)
	picker.Update(tea.WindowSizeMsg{Width: 60, Height: 20})
	for name, m := range map[string]interface {
		View() string
		applyFilter(string)
	}{
		"hosts": hostsScreen(tagged), "group hosts": groupHostsScreen(0, inGroup), "host picker": picker,
	} {
		v := ansi.Strip(m.View())
		for _, row := range []string{"db1  ⚙   prod   db ", "web2  ⚙   Stage   web ", "prodmon "} {
			if !strings.Contains(v, row) {
				t.Errorf("%s lacks %q:\n%s", name, row, v)
			}
		}
		m.applyFilter("#db")
		if v := ansi.Strip(m.View()); !strings.Contains(v, "db1") || strings.Contains(v, "web1") {
			t.Errorf("%s: #db does not show db1 alone:\n%s", name, v)
		}
	}
	// A "[host]:port" entry shows the tags of its host.
	m := hostsScreen(func(o *Options) { tagged(o); o.Hosts = []string{"[db1]:2222"} })
	screenShows(t, m, []string{"[db1]:2222  ⚙   prod   db "})
}

// Tags give way to the host name; those that do not fit are counted.
func TestTagsFitTheRow(t *testing.T) {
	row := func(width int, active bool, tags ...string) string {
		return renderHostLikeRow(width, active, hostRow{host: "alpha", tags: tags})
	}
	rowpCheck(t, true, []rowpCase{
		{"all fit", row(21, false, " prod ", " db "), "  ◻ alpha  prod   db "},
		{"all fit, active", row(24, true, " prod ", " db "), rowpPad("▸ ◻ alpha  prod   db ", 24)},
		{"one cell short", row(20, true, " prod ", " db "), rowpPad("▸ ◻ alpha  prod  +1", 20)},
		{"only the count fits", row(12, false, " prod ", " db "), "  ◻ alpha +2"},
		{"no room", row(11, false, " prod ", " db "), "  ◻ alpha"},
		{"no room for the name", row(8, false, " prod "), "  ◻ alp…"},
		{"the size is not known yet", row(0, false, " prod ", " db "), "  ◻ alpha  prod   db "},
		{"with a config badge", renderHostLikeRow(18, false, hostRow{host: "alpha", hasCfg: true, tags: []string{" db "}}), "  ◻ alpha  ⚙   db "},
		{"with a config badge, one cell short", renderHostLikeRow(17, false, hostRow{host: "alpha", hasCfg: true, tags: []string{" db "}}), "  ◻ alpha  ⚙  +1"},
	})
}

func TestTagSavedInTheFormShowsAtOnce(t *testing.T) {
	m := routerApp(t)
	m.Update(openGroupHostsMsg{index: 0})
	m.Update(openHostFormMsg{host: "db", returnTo: screenGroupHosts})
	m.Update(hostFormSaveMsg{index: -1, host: config.Host{Host: "db", Tags: []string{"sql"}}})
	screenShows(t, m, []string{"db  ⚙   sql "})
	screenShows(t, m.hosts, []string{"db  ⚙   sql "})
	if got := savedInventory(t, m).Hosts[1].Tags; !slices.Equal(got, []string{"sql"}) {
		t.Fatalf("saved tags %q, want sql", got)
	}
}

func TestTagColors(t *testing.T) {
	inv := config.Inventory{}
	for i := range tagColors {
		inv.Hosts = append(inv.Hosts, config.Host{Tags: []string{fmt.Sprintf("tag%d", i), "tag0"}})
	}
	colors := pickTagColors(inv)
	seen := map[lipgloss.Color]string{}
	for tag, c := range colors {
		if other, dup := seen[c]; dup {
			t.Errorf("%s and %s have one color, %s", tag, other, c)
		}
		seen[c] = tag
	}
	if len(colors) != len(tagColors) {
		t.Fatalf("%d colors, want one for each of %d tags", len(colors), len(tagColors))
	}
	// More tags than colors share them; the first ones keep theirs.
	inv.Hosts = append(inv.Hosts, config.Host{Tags: []string{"one-more"}})
	if more := pickTagColors(inv); more["one-more"] == "" || more["tag3"] != colors["tag3"] {
		t.Errorf("one more tag got %q, and tag3 went from %s to %s", more["one-more"], colors["tag3"], more["tag3"])
	}
	// The name picks the color, not the place in the list.
	alone := func(tag string) lipgloss.Color {
		return pickTagColors(config.Inventory{Hosts: []config.Host{{Tags: []string{tag}}}})[tag]
	}
	if a, b := alone("prod"), alone("stage"); a == b {
		t.Errorf("prod and stage, each the only tag, have one color %s", a)
	}
}

// luminance is the WCAG relative luminance of xterm color code n (16-255).
// Terminals keep these colors as they are; only 0-15 follow their theme.
func luminance(t *testing.T, code string) float64 {
	n, err := strconv.Atoi(code)
	if err != nil || n < 16 || n > 231 {
		t.Fatalf("color %q is not in the xterm color cube", code)
	}
	lin := func(step int) float64 {
		if step == 0 {
			return 0
		}
		return math.Pow((float64(55+40*step)/255+0.055)/1.055, 2.4)
	}
	n -= 16
	return 0.2126*lin(n/36) + 0.7152*lin(n/6%6) + 0.0722*lin(n%6)
}

func TestTagTextReadsOnEveryColor(t *testing.T) {
	for _, bg := range tagColors {
		if c := (luminance(t, string(bg)) + 0.05) / (luminance(t, string(tagTextColor)) + 0.05); c < 7 {
			t.Errorf("color %s: text contrast %.1f, want 7 or more (WCAG AAA)", bg, c)
		}
	}
}

// A theme must not touch the chip: on a plain row and on the cursor row,
// each of its cells has the text color and the background of the tag.
func TestTagChipKeepsItsColorsInEveryTheme(t *testing.T) {
	if !rowpInColour(t) {
		return
	}
	t.Cleanup(func() { ApplyColorScheme("", "") })
	for scheme := range builtinColorSchemes {
		ApplyColorScheme(scheme, "")
		m := hostsScreen(tagged) // the cursor is on db1
		app := &appModel{hosts: m, opts: m.opts, width: 100, height: 30}
		want := rowpOpen(lipgloss.NewStyle().Foreground(tagTextColor).Background(pickTagColors(m.opts.Inventory)["prod"]))
		rows := 0
		for _, l := range strings.Split(app.View(), "\n") {
			at := strings.Index(l, " prod ")
			if at < 0 {
				continue
			}
			rows++
			if !strings.HasSuffix(l[:at], want) {
				t.Errorf("%s: prod follows %q, want the chip colors %q last", scheme, l[max(0, at-40):at], want)
			}
		}
		if rows != 2 {
			t.Errorf("%s: prod shows on %d rows, want 2", scheme, rows)
		}
	}
	if w := lipgloss.Width(tagChips(config.Inventory{Hosts: []config.Host{{Tags: []string{"db"}}}})["db"]); w != 4 {
		t.Errorf("db chip is %d cells, want 4", w)
	}
}
