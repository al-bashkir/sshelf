package ui

import (
	"slices"
	"strings"

	"github.com/al-bashkir/sshelf/internal/config"
	"github.com/al-bashkir/sshelf/internal/sshcmd"

	tea "github.com/charmbracelet/bubbletea"
)

// openHostConfigCmd opens the per-host config form for host.
func openHostConfigCmd(host string, returnTo screen, t *toast) tea.Cmd {
	if strings.TrimSpace(host) == "" {
		*t = toast{text: "no host selected", level: toastWarn}
		return nil
	}
	return func() tea.Msg { return openHostFormMsg{host: host, returnTo: returnTo} }
}

// copyHostConfigCmd prefills a new host form from host's existing config.
func copyHostConfigCmd(inv config.Inventory, host string, returnTo screen, t *toast) tea.Cmd {
	if strings.TrimSpace(host) == "" {
		*t = toast{text: "no host selected", level: toastWarn}
		return nil
	}
	hc, ok := sshcmd.FindHostConfig(inv.Hosts, host)
	if !ok {
		*t = toast{text: "no host config", level: toastWarn}
		return nil
	}
	hc.Host = suggestCopyHostKey(inv, hc.Host)
	return func() tea.Msg { return openHostFormPrefillMsg{host: hc, returnTo: returnTo} }
}

func findHostConfig(inv config.Inventory, host string) (index int, hc config.Host) {
	if h, ok := sshcmd.FindHostConfig(inv.Hosts, host); ok { // h is an entry of inv.Hosts
		name := strings.TrimSpace(h.Host)
		return slices.IndexFunc(inv.Hosts, func(e config.Host) bool { return strings.TrimSpace(e.Host) == name }), h
	}
	return -1, config.Host{Host: strings.TrimSpace(host)}
}

func isHostHidden(inv config.Inventory, host string) bool {
	if slices.ContainsFunc(inv.HiddenHosts, isEntryFor(host)) {
		return true
	}
	hc, ok := sshcmd.FindHostConfig(inv.Hosts, host)
	return ok && hc.Hidden
}

// isEntryFor matches the hidden_hosts entries that name host.
func isEntryFor(host string) func(entry string) bool {
	h := strings.TrimSpace(host)
	return func(entry string) bool { return strings.TrimSpace(entry) == h }
}

// hideHost returns inv with host hidden: flagged in its own [[hosts]]
// entry, or else named once in the compact hidden_hosts list.
func hideHost(inv config.Inventory, host string) config.Inventory {
	if flagged, ok := flagHidden(inv, host, true); ok {
		return flagged
	}
	if !slices.ContainsFunc(inv.HiddenHosts, isEntryFor(host)) {
		inv.HiddenHosts = append(slices.Clone(inv.HiddenHosts), strings.TrimSpace(host))
	}
	return inv
}

// showHost returns inv with host shown: out of hidden_hosts and, for old
// configs that flag it there, unflagged in its [[hosts]] entry.
func showHost(inv config.Inventory, host string) config.Inventory {
	inv.HiddenHosts = slices.DeleteFunc(slices.Clone(inv.HiddenHosts), isEntryFor(host))
	inv, _ = flagHidden(inv, host, false)
	return inv
}

// flagHidden sets the hidden flag in host's own [[hosts]] entry. ok is
// false, and inv unchanged, when host has no entry.
func flagHidden(inv config.Inventory, host string, hidden bool) (config.Inventory, bool) {
	idx, hc := findHostConfig(inv, host)
	if idx < 0 {
		return inv, false
	}
	hc.Hidden = hidden
	inv.Hosts = slices.Clone(inv.Hosts)
	inv.Hosts[idx] = hc
	return inv, true
}

// hostIndex answers FindHostConfig and isHostHidden in O(1). Built once per
// filter pass so a pass costs O(hosts + inventory), not the product.
type hostIndex struct {
	cfg    map[string]config.Host
	hidden map[string]struct{}
	chips  map[string]string // tag -> how a row shows it
}

func newHostIndex(inv config.Inventory) hostIndex {
	x := hostIndex{
		cfg:    make(map[string]config.Host, len(inv.Hosts)),
		hidden: make(map[string]struct{}, len(inv.HiddenHosts)),
		chips:  tagChips(inv),
	}
	for _, h := range inv.Hosts {
		k := strings.TrimSpace(h.Host)
		if _, dup := x.cfg[k]; !dup { // first entry wins, as in FindHostConfig
			x.cfg[k] = h
		}
	}
	for _, h := range inv.HiddenHosts {
		x.hidden[strings.TrimSpace(h)] = struct{}{}
	}
	return x
}

// lookup mirrors sshcmd.FindHostConfig, including the "[host]:port" fallback.
func (x hostIndex) lookup(host string) (config.Host, bool) {
	h := strings.TrimSpace(host)
	if h == "" {
		return config.Host{}, false
	}
	if hc, ok := x.cfg[h]; ok {
		return hc, true
	}
	if base, ok := sshcmd.BracketHostBase(h); ok {
		hc, ok := x.cfg[base]
		return hc, ok
	}
	return config.Host{}, false
}

// badges fills in what row shows of its host's config: that it has one, and
// its tags.
func (x hostIndex) badges(row hostRow) hostRow {
	hc, ok := x.lookup(row.host)
	row.hasCfg, row.tags = ok, nil
	for _, t := range hc.Tags {
		row.tags = append(row.tags, x.chips[t])
	}
	return row
}

func (x hostIndex) isHidden(host string) bool {
	if _, ok := x.hidden[strings.TrimSpace(host)]; ok {
		return true
	}
	hc, ok := x.lookup(host)
	return ok && hc.Hidden
}
