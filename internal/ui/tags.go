package ui

import (
	"fmt"
	"hash/crc32"
	"slices"
	"strings"
	"unicode"

	"github.com/al-bashkir/sshelf/internal/config"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

// tagTextColor and tagColors are the text and the backgrounds of tags. They
// come from the xterm color cube, which a terminal theme does not change, so
// a tag reads the same in every theme: the text has a contrast of 7:1 or more
// on each background (tags_test.go checks it), and the backgrounds stand out
// from the window of every built-in theme. Neighbors differ clearly.
var (
	tagTextColor = lipgloss.Color("16") // black
	tagColors    = [...]lipgloss.Color{
		"34", "207", "117", "208", "149", "37", "218", "140", "204", "107",
		"39", "180", "43", "40", "147", "174", "178", "212", "177", "110",
	}
)

// pickTagColors gives each tag in inv a color. A hash of the tag picks it, so
// it looks random but stays from run to run. A tag whose color is taken gets
// the next free one; with more tags than colors, some share.
func pickTagColors(inv config.Inventory) map[string]lipgloss.Color {
	colors := make(map[string]lipgloss.Color)
	var taken [len(tagColors)]bool
	for _, h := range inv.Hosts {
		for _, tag := range h.Tags {
			if _, ok := colors[tag]; ok {
				continue
			}
			c := crc32.ChecksumIEEE([]byte(tag)) % uint32(len(tagColors))
			for range tagColors {
				if !taken[c] {
					break
				}
				c = (c + 1) % uint32(len(tagColors))
			}
			taken[c] = true
			colors[tag] = tagColors[c]
		}
	}
	return colors
}

// tagChips renders each tag in inv once, for the rows to share.
func tagChips(inv config.Inventory) map[string]string {
	chips := make(map[string]string)
	for tag, c := range pickTagColors(inv) {
		chips[tag] = lipgloss.NewStyle().Foreground(tagTextColor).Background(c).Render(" " + tag + " ")
	}
	return chips
}

// fitChips joins the chips that fit in room cells, each after a space. The
// rest is counted at the end: " +2".
func fitChips(chips []string, room int) string {
	out, count := "", func(n int) string {
		if n == 0 {
			return ""
		}
		return fmt.Sprintf(" +%d", n)
	}
	for i, c := range chips {
		next := out + " " + c
		if lipgloss.Width(next+count(len(chips)-i-1)) > room {
			if more := out + count(len(chips)-i); lipgloss.Width(more) <= room {
				return more
			}
			return out
		}
		out = next
	}
	return out
}

// setTagsMsg saves tags as the tags of host.
type setTagsMsg struct {
	host string
	tags []string
}

// tagPrompt is the popup that edits the tags of one host.
type tagPrompt struct {
	tagHost   string // the host it edits; "" while it is closed
	tagInput  textinput.Model
	tagsInUse []string           // the tags of every host, each once
	tagPick   *optionPickerPopup // the typed word, then the tags in use like it; nil with none
}

// openTags opens the popup on host, with the tags it has, on screen s.
func (p *tagPrompt) openTags(host string, s *listScreen) tea.Cmd {
	if host == "" {
		s.toast = toast{text: "no host selected", level: toastWarn}
		return nil
	}
	_, hc := findHostConfig(s.opts.Inventory, host)
	p.tagHost = host
	p.tagInput = newPromptInput("tags: ", "prod db", s.width, s.height)
	if len(hc.Tags) > 0 {
		p.tagInput.SetValue(strings.Join(hc.Tags, " ") + " ") // ready to type the next tag
	}
	var all []string
	for _, h := range s.opts.Inventory.Hosts {
		all = append(all, h.Tags...)
	}
	p.tagsInUse, p.tagPick = parseTags(strings.Join(all, " ")), nil
	return nil
}

// tagKey handles every key while the popup shows: Enter saves, Esc cancels,
// and Ctrl+j / Ctrl+k pick from the tags in use while their list shows.
func (p *tagPrompt) tagKey(msg tea.KeyMsg) tea.Cmd {
	var cmd tea.Cmd
	switch k := msg.String(); {
	case k == "enter":
		cmd = msgCmd(setTagsMsg{host: p.tagHost, tags: parseTags(p.tagInput.Value())})
		p.tagHost = ""
	case k == "esc":
		p.tagHost = ""
	case k == "ctrl+j" && p.tagPick != nil:
		p.tagPick.moveDown()
		p.setTagWord(p.tagPick.selected())
	case k == "ctrl+k" && p.tagPick != nil:
		p.tagPick.moveUp()
		p.setTagWord(p.tagPick.selected())
	default:
		p.tagInput, cmd = p.tagInput.Update(msg)
		p.offerTags()
	}
	return cmd
}

// tagWord splits the input around the word at the cursor.
func (p *tagPrompt) tagWord() (before, word, after string) {
	text := []rune(p.tagInput.Value())
	start := p.tagInput.Position()
	end := start
	for start > 0 && !isTagSep(text[start-1]) {
		start--
	}
	for end < len(text) && !isTagSep(text[end]) {
		end++
	}
	return string(text[:start]), string(text[start:end]), string(text[end:])
}

// setTagWord puts tag in place of the word at the cursor.
func (p *tagPrompt) setTagWord(tag string) {
	before, _, after := p.tagWord()
	p.tagInput.SetValue(before + tag + after)
	p.tagInput.SetCursor(len([]rune(before + tag)))
}

// offerTags lists the tags in use that match the word at the cursor, best
// first, without those already in the input. The typed word stays on top, so
// a new tag can be like one in use.
func (p *tagPrompt) offerTags() {
	_, word, _ := p.tagWord()
	have := parseTags(p.tagInput.Value())
	free := slices.DeleteFunc(slices.Clone(p.tagsInUse), func(t string) bool { return slices.Contains(have, t) })
	p.tagPick = nil
	matches := fuzzy.Find(strings.TrimLeft(word, "#"), free)
	if len(matches) == 0 {
		return
	}
	options := []fieldOption{{Value: word, Display: word + " (as typed)"}}
	for _, mt := range matches {
		options = append(options, fieldOption{Value: mt.Str, Display: mt.Str})
	}
	p.tagPick = newOptionPickerPopup("", "Tags in use", word, options)
}

func (p *tagPrompt) tagView(w, h int, crumb string) string {
	keys := "↵ save  Esc cancel"
	if p.tagPick != nil {
		keys = "↵ save  Ctrl+j/k pick  Esc cancel"
	}
	return renderPromptModal(w, h, breadcrumbTitle(crumb+" > "+p.tagHost, "Tags"),
		"Separate tags with spaces or commas. Search for one with #tag.", p.tagInput, keys, p.tagPick)
}

func isTagSep(r rune) bool { return r == ',' || unicode.IsSpace(r) }

// parseTags splits what the user typed into tags, each once. Spaces and
// commas separate tags, and a tag can start with "#", as in a search.
func parseTags(text string) []string {
	var tags []string
	for _, w := range strings.FieldsFunc(text, isTagSep) {
		if w = strings.TrimLeft(w, "#"); w != "" && !slices.Contains(tags, w) {
			tags = append(tags, w)
		}
	}
	return tags
}

// splitQuery takes the #tag words out of a host search. A lone "#", the
// start of one, asks for nothing yet.
func splitQuery(query string) (name string, tags []string) {
	var words []string
	for _, w := range strings.Fields(query) {
		if !strings.HasPrefix(w, "#") {
			words = append(words, w)
		} else if w != "#" {
			tags = append(tags, w[1:])
		}
	}
	return strings.Join(words, " "), tags
}

// hasTag reports whether one of tags starts with prefix, ignoring case.
func hasTag(tags []string, prefix string) bool {
	return slices.ContainsFunc(tags, func(t string) bool {
		return strings.HasPrefix(strings.ToLower(t), strings.ToLower(prefix))
	})
}
