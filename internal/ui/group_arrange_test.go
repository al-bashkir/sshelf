package ui

import (
	"slices"
	"testing"

	"github.com/al-bashkir/sshelf/internal/config"
)

// pressApp sends keys to the app and gives it the message each one emits.
func pressApp(m *appModel, ks ...string) {
	for _, k := range ks {
		_, cmd := m.Update(hk(k))
		if msg := msgOf(cmd); msg != nil {
			m.Update(msg)
		}
	}
}

// arrangeApp shows the Groups tab on a, b and c; b holds the subgroups x
// and y and the host web.
func arrangeApp(t *testing.T) *appModel {
	m := routerApp(t)
	inv := m.opts.Inventory
	inv.Groups = []config.Group{{Name: "a"}, {Name: "b", Hosts: []string{"web"}}, {Name: "c"}, {Name: "x", Parent: "b"}, {Name: "y", Parent: "b"}}
	if err := m.commitInventory(inv); err != nil {
		t.Fatal(err)
	}
	m.Update(switchScreenMsg{to: screenGroups})
	return m
}

func TestArrangeGroupsTab(t *testing.T) {
	m := arrangeApp(t)
	want := func(rows []string, cursor string) {
		t.Helper()
		if got := shownGroups(m.groups); !slices.Equal(got, rows) || currentGroup(m.groups) != cursor {
			t.Fatalf("rows %v cursor %s, want %v on %s", got, currentGroup(m.groups), rows, cursor)
		}
		// What shows is what is saved.
		if got := shownGroups(newGroupsModel(Options{Inventory: savedInventory(t, m)})); !slices.Equal(got, rows) {
			t.Fatalf("saved order %v, want %v", got, rows)
		}
	}
	pressApp(m, "K") // a is the first already
	want([]string{"a", "b", "c"}, "a")
	pressApp(m, "J")
	want([]string{"b", "a", "c"}, "a")
	pressApp(m, "J", "J", "shift+up")
	want([]string{"b", "a", "c"}, "a")
	pressApp(m, "K", "shift+down", "j", "p")
	want([]string{"c", "b", "a"}, "c")
	screenShows(t, m, []string{"▸ c  0 ★", "  b  1 ", "  a  0 "}, "b  1 ★", "a  0 ★")
	pressApp(m, "J") // the only pinned group stays first
	want([]string{"c", "b", "a"}, "c")
	pressApp(m, "p")
	want([]string{"b", "a", "c"}, "c")
	screenShows(t, m, nil, "★")
}

func TestArrangeSubgroups(t *testing.T) {
	m := arrangeApp(t)
	pressApp(m, "j", "enter")
	want := func(cursor string, rows ...string) {
		t.Helper()
		if got := ghRows(m.gh); !slices.Equal(got, rows) || m.gh.list.SelectedItem().FilterValue() != cursor {
			t.Fatalf("rows %v cursor %v, want %v on %s", got, m.gh.list.SelectedItem(), rows, cursor)
		}
	}
	want("x", "x/", "y/", "web")
	pressApp(m, "J")
	want("x", "y/", "x/", "web")
	pressApp(m, "p")
	want("x", "x/", "y/", "web")
	screenShows(t, m, []string{"▸ x  0 ★"})
	// A host row has no pin and no place, and keeps its selection.
	pressApp(m, "j", "j", "space")
	before := savedInventory(t, m)
	pressApp(m, "p", "K", "J")
	want("web", "x/", "y/", "web")
	if got := savedInventory(t, m); !slices.EqualFunc(got.Groups, before.Groups, func(a, b config.Group) bool {
		return a.Name == b.Name && a.Pinned == b.Pinned && a.Order == b.Order
	}) {
		t.Fatalf("keys on a host row changed the groups to %+v", got.Groups)
	}
	if !m.gh.selected["web"] {
		t.Fatal("the selection is gone")
	}
}

// In a search the rows go by match, so a move would not show.
func TestArrangeInASearch(t *testing.T) {
	m := arrangeApp(t)
	sendKeys(m, "/", "b", "enter", "J") // their commands only sleep: cursor blinks and the toast timer
	wantToast(t, "groups", m.groups.toast, "clear the search to move a group", toastWarn)
	pressApp(m, "p")
	pressApp(m, "esc")
	if got := shownGroups(m.groups); !slices.Equal(got, []string{"b", "a", "c"}) {
		t.Fatalf("rows %v, want only b pinned", got)
	}
}

func TestArrangeFailedSave(t *testing.T) {
	m := arrangeApp(t)
	blockSaves(t, m)
	for _, k := range []string{"p", "J"} {
		m.groups.toast = toast{}
		pressApp(m, k)
		wantErrToast(t, "groups", m.groups.toast)
		if got := shownGroups(m.groups); !slices.Equal(got, []string{"a", "b", "c"}) {
			t.Fatalf("%s: rows %v after a failed save", k, got)
		}
	}
	// A key sent for a group that a delete just removed does nothing.
	m.Update(pinGroupMsg{index: 9})
	m.Update(moveGroupMsg{index: 9, by: 1})
}

// A place belongs to one list: in a new parent the group starts by name.
func TestMovingToAnotherParentDropsThePlace(t *testing.T) {
	m := arrangeApp(t)
	pressApp(m, "J", "J") // b c a: every top-level group has a place
	g := m.opts.Inventory.Groups[0]
	g.Parent = "b"
	m.Update(openGroupFormMsg{index: 0, returnTo: screenGroups})
	m.Update(groupFormSaveMsg{index: 0, group: g})
	g = m.opts.Inventory.Groups[2]
	g.User = "u"
	m.Update(openGroupFormMsg{index: 2, returnTo: screenGroups})
	m.Update(groupFormSaveMsg{index: 2, group: g})
	if gs := savedInventory(t, m).Groups; gs[0].Parent != "b" || gs[0].Order != 0 || gs[2].Order != 2 {
		t.Fatalf("a in %q order %d, c order %d; want b 0 and 2", gs[0].Parent, gs[0].Order, gs[2].Order)
	}
}
