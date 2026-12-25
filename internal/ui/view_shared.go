package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

// searchHeader fits the search box into the tab box header next to right and
// returns its view. joinHeader leaves the left part innerW-width(right)-1
// columns and cuts it from the right, where the cursor is, so the box must
// fit instead of being cut. It re-scrolls so the cursor stays in view.
func searchHeader(search *textinput.Model, width int, right string) string {
	room := max(0, width-2) - lipgloss.Width(right) - 1
	search.Width = max(10, room-lipgloss.Width(search.Prompt)-1) // the cursor takes one cell
	search.SetCursor(search.Position())
	return search.View()
}

// pickerStatusLine renders a modal picker's footer: caller-supplied counts,
// then page indicator, toast, and the current search query.
func pickerStatusLine(left string, l *list.Model, query string, t toast) string {
	if l.Paginator.TotalPages > 1 {
		left += "  " + dim.Render(fmt.Sprintf("pg:%d/%d", l.Paginator.Page+1, l.Paginator.TotalPages))
	}
	if !t.empty() {
		left += "  " + renderToast(t)
	}

	searchInfo := "search"
	if q := strings.TrimSpace(query); q != "" {
		if len(q) > 40 {
			q = q[:40] + "..."
		}
		searchInfo = "search: " + q
	}
	return left + "  " + statusOK.Render(searchInfo)
}

// renderPromptModal renders a one-line prompt as a modal overlay: "connect
// with remote command", or the tags of a host. description is the text above
// the input; keys are the key hints below it. pick, when not nil, opens under
// the hints: the box grows down for it, so the input stays on its row.
func renderPromptModal(totalW, totalH int, title, description string, input textinput.Model, keys string, pick *optionPickerPopup) string {
	mw, mh := modalSize(totalW, totalH, cmdPromptMaxW, cmdPromptMaxH, cmdPromptMarginW, cmdPromptMarginH)
	var b strings.Builder
	b.WriteString(description)
	b.WriteString("\n\n")
	b.WriteString(input.View())
	b.WriteString("\n")
	b.WriteString(styledFooter(keys))
	body := strings.TrimRight(b.String(), "\n")
	box := renderFocusedFrame(mw, mh, title, "", body, "")
	rows := min(cmdPromptPickRows, (totalH-cmdPromptMarginH)/2) // the room under the centered box
	if pick == nil || rows < 1 {
		return placeCentered(totalW, totalH, box)
	}
	top := (totalH - lipgloss.Height(box)) / 2
	innerW, _ := frameInnerSize(mw, mh)
	box = renderFocusedFrame(mw, mh, title, "", body+"\n"+pick.View(innerW, rows), "")
	return lipgloss.Place(totalW, totalH, lipgloss.Center, lipgloss.Top, strings.Repeat("\n", top)+box)
}

// renderListEmptyState renders a centered empty-state message for a list view.
// When query is non-empty, shows a "no matches" message. Otherwise shows the
// caller-provided defaultMsg (which may include pre-styled hints).
func renderListEmptyState(width, height int, query, defaultMsg string) string {
	innerW := max(0, width-2)
	innerH := max(0, height-2)
	// Approximate content area: header lines + footer estimate (~2 lines).
	contentH := max(0, innerH-tabBoxHeaderLines-2)

	dots := dim.Render("·  ·  ·")
	var msg string
	q := strings.TrimSpace(query)
	if q != "" {
		msg = dots + "\n\n" + dim.Render(fmt.Sprintf("No matches for %q", q)) + "\n" + dim.Render("Esc to clear search")
	} else {
		msg = dots + "\n\n" + defaultMsg
	}

	return lipgloss.Place(innerW, contentH, lipgloss.Center, lipgloss.Center, msg)
}
