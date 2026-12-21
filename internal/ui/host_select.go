package ui

import (
	"slices"

	"github.com/al-bashkir/sshelf/internal/config"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/sahilm/fuzzy"
)

// hostSelectList provides common host selection, filtering, and list management
// logic shared by hostsModel, groupHostsModel, and hostPickerModel.
//
// It is embedded (not composed) in each model so that fields like allHosts,
// filtered, selected, and matchIdxes are promoted to the outer struct. The
// owning model wires l to its own list with bindList after construction.
type hostSelectList struct {
	l          *list.Model
	allHosts   []string
	filtered   []string
	selected   map[string]bool
	matchIdxes map[string][]int // fuzzy match indexes per host
	hiddenN    int              // hidden hosts among allHosts, set by filter
}

func newHostSelectList(hosts []string) hostSelectList {
	return hostSelectList{
		allHosts: append([]string(nil), hosts...),
		filtered: append([]string(nil), hosts...),
		selected: make(map[string]bool),
	}
}

// bindList attaches the owning model's list. Must be called once, after the
// model struct is allocated, before any other method.
func (s *hostSelectList) bindList(l *list.Model) { s.l = l }

// setListItems rebuilds list items from the current filtered hosts.
// markHidden sets the display-only hidden flag.
func (s *hostSelectList) setListItems(idx hostIndex, markHidden bool) {
	l := s.l
	items := make([]list.Item, 0, len(s.filtered))
	for _, h := range s.filtered {
		items = append(items, idx.badges(hostRow{
			host:           h,
			selected:       s.selected[h],
			hidden:         markHidden && idx.isHidden(h),
			matchedIndexes: s.matchIdxes[h],
		}))
	}
	l.SetItems(items)
}

// refreshVisibleSelection updates the selected state on visible list items.
func (s *hostSelectList) refreshVisibleSelection() {
	l := s.l
	items := l.Items()
	for i := range items {
		row, ok := items[i].(hostRow)
		if !ok {
			continue // a subgroup row
		}
		row.selected = s.selected[row.host]
		items[i] = row
	}
	l.SetItems(items)
}

// toggleCurrentSelection toggles selection on the currently focused host.
func (s *hostSelectList) toggleCurrentSelection() {
	row, ok := s.l.SelectedItem().(hostRow)
	if !ok || row.host == "" {
		return
	}
	if s.selected[row.host] {
		delete(s.selected, row.host)
	} else {
		s.selected[row.host] = true
	}
	s.refreshVisibleSelection()
}

// clearSelection deselects every host.
func (s *hostSelectList) clearSelection() {
	s.selected = make(map[string]bool)
	s.refreshVisibleSelection()
}

// selectAllFiltered selects every host currently passing the filter.
func (s *hostSelectList) selectAllFiltered() {
	for _, h := range s.filtered {
		s.selected[h] = true
	}
	s.refreshVisibleSelection()
}

// selectionActions are the select keys in the list: Space toggles the
// current host, Ctrl+A selects the hosts shown, Ctrl+D clears.
func (s *hostSelectList) selectionActions(km keyMap) []keyAction {
	return []keyAction{
		{keys: km.ToggleSel, inList: true, run: func() tea.Cmd { s.toggleCurrentSelection(); return nil }},
		{keys: km.SelectAll, inList: true, run: func() tea.Cmd { s.selectAllFiltered(); return nil }},
		{keys: km.ClearSel, inList: true, run: func() tea.Cmd { s.clearSelection(); return nil }},
	}
}

// currentHost returns the focused host, or "" when the list is empty.
func (s *hostSelectList) currentHost() string {
	if row, ok := s.l.SelectedItem().(hostRow); ok {
		return row.host
	}
	return ""
}

// hostsToOpen returns the selected hosts, falling back to the focused one.
func (s *hostSelectList) hostsToOpen() []string {
	if sel := s.selectedHosts(); len(sel) > 0 {
		return sel
	}
	if h := s.currentHost(); h != "" {
		return []string{h}
	}
	return nil
}

// selectedHosts returns hosts that are currently selected, preserving
// the original allHosts order.
func (s *hostSelectList) selectedHosts() []string {
	if len(s.selected) == 0 {
		return nil
	}
	out := make([]string, 0, len(s.selected))
	for _, h := range s.allHosts {
		if s.selected[h] {
			out = append(out, h)
		}
	}
	return out
}

// match returns the hosts that match query, and sets matchIdxes. A "#tag"
// word keeps the hosts with that tag. The other words fuzzy-match the host
// name, best first; the hosts with a tag like them come after.
func (s *hostSelectList) match(query string, idx hostIndex) []string {
	name, tags := splitQuery(query)
	tagsOf := func(host string) []string { hc, _ := idx.lookup(host); return hc.Tags }

	s.matchIdxes = nil
	out := slices.Clone(s.allHosts)
	if name != "" {
		matches := fuzzy.Find(name, s.allHosts)
		out = make([]string, 0, len(matches))
		s.matchIdxes = make(map[string][]int, len(matches))
		for _, match := range matches {
			out = append(out, match.Str)
			s.matchIdxes[match.Str] = match.MatchedIndexes // a match marks at least one letter
		}
		for _, h := range s.allHosts {
			if s.matchIdxes[h] == nil && hasTag(tagsOf(h), name) {
				out = append(out, h)
			}
		}
	}
	for _, tag := range tags {
		out = slices.DeleteFunc(out, func(h string) bool { return !hasTag(tagsOf(h), tag) })
	}
	return out
}

// filter shows the hosts that match query (see match), optionally excludes
// entries, and preserves cursor position. excludeHidden drops hidden hosts
// from the result; markHidden flags them for display and counts them in
// hiddenN.
func (s *hostSelectList) filter(query string, inv config.Inventory, excludeHidden, markHidden bool) {
	prevHost := s.currentHost()
	idx := newHostIndex(inv)
	s.filtered = s.match(query, idx)

	if excludeHidden {
		visible := make([]string, 0, len(s.filtered))
		for _, h := range s.filtered {
			if !idx.isHidden(h) {
				visible = append(visible, h)
			}
		}
		s.filtered = visible
	}

	s.hiddenN = 0
	if markHidden {
		for _, h := range s.allHosts {
			if idx.isHidden(h) {
				s.hiddenN++
			}
		}
	}

	s.setListItems(idx, markHidden)
	restoreCursor(s.l, s.allHosts, s.filtered, prevHost)
}

// restoreCursor re-selects prev after a re-filter. When prev is gone it picks
// the nearest surviving neighbour in `all` order — first looking forward, then
// backward — and otherwise falls back to the first row.
func restoreCursor(l *list.Model, all, visible []string, prev string) {
	if len(visible) == 0 {
		return
	}
	l.Select(cursorRow(all, visible, prev))
}

// cursorRow returns the row in visible for restoreCursor.
func cursorRow(all, visible []string, prev string) int {
	if prev == "" {
		return 0
	}
	pos := make(map[string]int, len(visible))
	for i, k := range visible {
		pos[k] = i
	}
	if i, ok := pos[prev]; ok {
		return i
	}
	p := slices.Index(all, prev)
	if p < 0 {
		return 0
	}
	before := slices.Clone(all[:p])
	slices.Reverse(before)
	for _, k := range slices.Concat(all[p+1:], before) { // forward, then backward
		if i, ok := pos[k]; ok {
			return i
		}
	}
	return 0
}
