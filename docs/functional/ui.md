# UI

Code-level UI structure: [UI Structure](../engineering/ui.md)

Screens:

- Hosts: list of hosts + fuzzy search + multi-select.
- Groups: list of groups + CRUD.
- Group Hosts: hosts inside a group.
- Settings: defaults editor. The colorscheme and accent pickers preview the theme under the cursor; `Esc`, or leaving Settings without a save, shows the saved theme again.

Rendering rules:

- Main list screens render inside a framed tabbed layout.
- Popups (custom host, command connect, pickers, forms) are centered modals and must not replace the whole screen.

Keybindings (high level):

- Global: `Ctrl+f` focus search, `Tab` toggle search/list focus, `gg` go to current page top, `G` go to current page bottom, `Esc` clear/blur/back, `?` help, `q` quit (confirm configurable).
- Tabs: `Alt+1` opens Hosts, `Alt+2` opens Groups, `Alt+3` opens Settings.

Hosts:

- `Enter` connect (current or selected).
- `O` connect in current window/pane (replaces TUI process with ssh).
- `Space` toggle selection.
- `Ctrl+a` select all, `Ctrl+d` clear selection.
- `Ctrl+o` connect with custom command (inline popup).
- `c` connect to custom host (popup); in the popup `Ctrl+g` adds the typed hosts to a group. The popup expands bash-style braces, as the shell does for xpanes: `web0{1..4}`, `web0{1,4,6}`, `web{08..10}`, `web-{a..c}`, nested and combined groups. A brace that is not a valid group stays as typed. More than 1000 hosts after expansion shows a warning.
- `a` add selected hosts to group (group picker). The picker shows the groups as a folder tree, each subgroup indented under its parent, in the order of the Groups tab. A search shows the matches by their path (`prod/web/`).
- `e` edit host config (popup).
- `t` set the tags of the host under the cursor (popup, also in Group Hosts): words separated by spaces or commas. `Enter` saves, `Esc` cancels; an empty line removes all tags. When the word at the cursor is like tags that hosts already have (the same fuzzy match as the search), a list of them opens under the input, best match first. `Ctrl+j` / `Ctrl+k` move in the list and put that tag in the input at once. The first row is the typed word, so a new tag can be like an old one. Tags already in the input are not offered. In a window lower than 12 rows the list does not show, but the keys still work.
- `y` copy host config (only if a `[[hosts]]` override exists).
- `o` open in one tmux window with panes.
- `r` reload known_hosts (disabled when `defaults.load_known_hosts=false`).
- `Ctrl+h` hide/unhide current host.
- `H` toggle display of hidden hosts.

Tags (Hosts, Group Hosts and the host picker):

- Each host row shows its tags after the name. Tags that do not fit are counted: `+2`.
- In a search, a word that starts with `#` keeps the hosts with a tag that starts with it: `#prod`. Several words narrow the search: `#prod #db web` shows the hosts tagged `prod` and `db` with a name that matches `web`.
- A search without `#` matches host names first, then the hosts with a tag that starts with it.
- Each tag has its own background color. The name of the tag picks it from 20 colors, so it stays the same from run to run. If another tag already has that color, the tag takes the next free one; with more than 20 tags, some share a color.
- The text is black, and the colors come from the fixed part of the 256-color palette, so a tag reads the same in every theme: the contrast is 7:1 or more. A 16-color terminal shows black text on the nearest of its own colors, so more tags look the same there.

Groups:

- The tab lists the top-level groups. A subgroup shows inside its group (see Group Hosts); a search here finds top-level groups only.
- The host count of a group includes the hosts of its subgroups.
- `n` new group (popup form). The `Parent` picker (it shows paths) moves a group into another group.
- `e` edit group. The `Parent` picker does not offer the group itself or its subgroups.
- `d` delete group and its subgroups (confirm overlay).
- `y` copy group.
- `p` pin or unpin the group. Pinned groups come first and show a ★.
- `K` / `J`, or `Shift+Up` / `Shift+Down`, move the group up or down. A pinned group moves among the pinned groups, another group among the others. Groups that never moved sort by name, after those that did. Not in a search: there the best match comes first.
- `Enter` or `l` open group hosts. `h` does nothing here: this is the top level. In Groups and Group Hosts, `h` and `l` do not change the page; `Left` / `Right` and `PgUp` / `PgDn` do.
- `C` connect all.
- `Ctrl+o` connect all with custom command.
- `o` open all in one tmux window with panes.
- `a` add hosts (picker).
- `c` custom host + connect.

Group Hosts:

- An open group looks like a folder: its subgroups come first, as rows like the Groups tab (name and host count), then its hosts. A search filters both. The breadcrumb shows the path: `Groups > prod > web`.
- On a subgroup row: `Enter` or `l` opens it, `C` connects all its hosts, `o` opens them in panes, `Ctrl+o` connects with a command, `e` edits it, `d` deletes it with its subgroups (confirm), `y` copies it, `p` pins it, `K` / `J` move it among the subgroups. Selected hosts win over the row for `o` and `Ctrl+o`.
- On a host row: the same multi-select/connect keys as Hosts (Enter, O, Space, Ctrl+a, Ctrl+d, Ctrl+o, o). `C` connects every host of the open group and its subgroups. `l` does nothing on a host: it never connects.
- `n` new subgroup inside the open group. It inherits the settings it leaves empty.
- `a` add hosts (picker).
- `c` custom host + connect.
- `d` remove host(s) from group (confirm).
- `e` edit host config.
- `y` copy host config.
- `Esc`, or `h` or `q` in the list, goes up one level, with the cursor on the group you came from; from a top-level group it goes back to Groups. With hosts selected or a search typed, it clears those first.

Connect confirmation:

- When connecting to more than `connect_confirm_threshold` hosts at once, a confirmation dialog is shown listing the hosts.
- Default threshold is 5. Set to 0 to disable.
- Keys: `y`/`Enter` connects as usual, `w` opens the hosts in several tmux windows with at most threshold panes each, `n`/`Esc` cancels.
