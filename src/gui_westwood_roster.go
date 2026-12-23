package opennox

import (
	"slices"
	"strings"

	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client/gui"
)

type westwoodRosterMember struct {
	name     string
	operator bool
	ignored  bool
}

func (m westwoodRosterMember) label() string {
	// GAME.EXE 41F740 prefixes operators with @ and other users with a space.
	if m.operator {
		return "@" + m.name
	}
	return " " + m.name
}

func (m westwoodRosterMember) color() int {
	// GAME.EXE 446C10 uses roster palette entry 2 while ignoring this user.
	if m.ignored {
		return 2
	}
	return westwoodNameColor
}

func compareWestwoodRosterMembers_41F460(a, b westwoodRosterMember) int {
	if a.operator != b.operator {
		if a.operator {
			return -1
		}
		return 1
	}
	return strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
}

func (st *westwoodLobbyScreen) selectedChatUsers() []string {
	list := st.root.ChildByID(westwoodLobbyUsers)
	if list == nil || list.WidgetData == nil {
		return nil
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	count := min(len(st.users), int(data.ItemCount))
	if data.MultiSelect == 0 {
		if i := gui.ScrollListBoxSelection(list); i >= 0 && i < count {
			return []string{st.users[i].name}
		}
		return nil
	}
	var selected []string
	for _, row := range data.SelectionSlots() {
		i := int(int32(row))
		if i < 0 {
			break
		}
		if i < count {
			selected = append(selected, st.users[i].name)
		}
	}
	return selected
}

func (st *westwoodLobbyScreen) updateRoster(snap xwis.ChatSnapshot, channelChanged bool) {
	list := st.root.ChildByID(westwoodLobbyUsers)
	if list == nil || list.WidgetData == nil {
		return
	}
	reset := channelChanged || st.rosterResetRevision != snap.RosterResetRevision
	st.rosterResetRevision = snap.RosterResetRevision
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	users := make([]westwoodRosterMember, 0, len(snap.Users))
	// The snapshot already orders names case-insensitively within each group.
	for _, operator := range []bool{true, false} {
		for _, name := range snap.Users {
			key := strings.ToLower(name)
			if snap.Operators[key] == operator {
				users = append(users, westwoodRosterMember{name: name, operator: operator, ignored: snap.Ignored[key]})
			}
		}
	}
	users = users[:min(len(users), int(data.Capacity))]
	if reset {
		// GAME.EXE 446EB0 clears the roster and its selection before appending.
		list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
		for _, user := range users {
			gui.AddScrollListBoxLineColor(list, user.label(), user.color())
		}
		st.users = users
		return
	}
	if slices.Equal(st.users, users) {
		return
	}
	selected := st.selectedChatUsers()
	// GAME.EXE 448570 and 448620 insert and remove individual live roster rows.
	// Remove missing rows first so a simultaneous join still fits at capacity.
	for i := len(st.users) - 1; i >= 0; i-- {
		if _, ok := slices.BinarySearchFunc(users, st.users[i], compareWestwoodRosterMembers_41F460); !ok {
			list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListDeleteItem, uintptr(i), 0))
		}
	}
	for i, user := range users {
		if old, ok := slices.BinarySearchFunc(st.users, user, compareWestwoodRosterMembers_41F460); !ok {
			list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetInsertIndex, uintptr(i), 0))
			gui.AddScrollListBoxLineColor(list, user.label(), user.color())
		} else {
			if st.users[old].name != user.name {
				list.DispatchWindowMessage(&WindowListSetItemText{RowIndex: i, Text: user.label()})
			}
			if st.users[old].ignored != user.ignored {
				gui.SetScrollListBoxLineColor(list, i, user.color())
			}
		}
	}
	st.users = users
	if len(selected) == 0 {
		return
	}
	// The stock widget can shift a selection onto a newly inserted username.
	// Keep the originally selected users for live updates.
	list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, ^uintptr(0), 0))
	code := gui.EventListSetSelection
	if data.MultiSelect != 0 {
		code = gui.EventListToggleSelection
	}
	for _, name := range selected {
		if row := slices.IndexFunc(users, func(user westwoodRosterMember) bool { return strings.EqualFold(user.name, name) }); row >= 0 {
			list.DispatchWindowMessage(gui.AsWindowEvent(code, uintptr(row), 0))
		}
	}
}
