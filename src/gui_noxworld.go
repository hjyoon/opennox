package opennox

import (
	"cmp"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"log/slog"
	"net"
	"net/netip"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/opennox/libs/client/keybind"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/noxnet"
	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"
	"github.com/opennox/lobby"
	"github.com/opennox/xwis"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	lobbyBroadcast                *net.UDPConn
	discoverDone                  = make(chan []discover.Server, 1)
	lobbyDiscoveryComplete_69B568 int
	serverBrowserWindow_69B518    *gui.Window
	noxWorldNative                *noxWorldNativeState
	noxWorldSelected              *legacy.Nox_gui_server_ent_t
	noxWorldSelectedFree          func()
)

const (
	noxWorldMaxServers          = 2500
	noxWorldStringsFile         = "C:\\NoxPost\\src\\client\\shell\\noxworld.c"
	noxWorldInitialRefreshDelay = 1000   // milliseconds
	noxWorldRefreshInterval     = 120000 // milliseconds
)

type noxWorldDiscoverFunc func(context.Context, *slog.Logger) ([]discover.Server, error)

type noxWorldDiscoveryResult struct {
	generation uint64
	servers    []discover.Server
	err        error
}

type noxWorldHostPlan struct {
	flags        noxflags.GameFlag
	createOrJoin int
	mapIndex     int
	quest        bool
	showTubes    bool
	allowed      bool
	mouse        image.Point
}

type noxWorldServerRow struct {
	server      discover.Server
	name        string
	players     string
	mode        string
	ping        string
	pingValue   int64
	status      string
	statusValue int
}

type noxWorldNativeState struct {
	root       *gui.Window
	anim       *gui.Anim
	status     *gui.Window
	list       *gui.Window
	filter     *gui.Window
	columns    [5]*gui.Window
	slider     *gui.Window
	up         *gui.Window
	down       *gui.Window
	info       *gui.Window
	infoList   *gui.Window
	infoSlider *gui.Window
	infoUp     *gui.Window
	infoDown   *gui.Window
	join       *gui.Window
	rows       []noxWorldServerRow
	selected   int
	sorting    int
	generation uint64
	results    chan noxWorldDiscoveryResult
	cancel     context.CancelFunc
	discover   noxWorldDiscoverFunc
	online     bool
	westwood   *xwis.Client // the classic relay used to discover these rooms
	onJoin     func(discover.Server) error
	onHost     func(bool) error

	refreshDialog      *gui.Window
	refreshDeferred    bool
	refreshDrawPending bool
	nextRefresh        uint64
	hostSelection      func() error
	hostCursorPending  bool
}

func noxWorldLocalizedString(id string) string {
	return noxClient.Strings().GetStringInFile(strman.ID(id), noxWorldStringsFile)
}

func noxWorldGameModeString(mode lobby.GameMode, localize func(string) string) string {
	return localize(legacy.WOLGameModeStringID(noxflags.GameFlag(gameModeToFlags(mode))))
}

func noxWorldTruncateServerName(s string) string {
	// The original result record stores 15 bytes plus a NUL terminator.
	// Keep that visible limit without leaving a split UTF-8 sequence behind.
	if len(s) <= 15 {
		return s
	}
	s = s[:15]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}

func noxWorldServerAddress(s discover.Server) string {
	if s.Address != "" {
		return s.Address
	}
	if s.IP.IsValid() {
		return s.IP.String()
	}
	return ""
}

func noxWorldPlanHost(flags noxflags.GameFlag, quest bool) noxWorldHostPlan {
	flags |= noxflags.GameOnline
	if quest {
		flags &^= noxflags.GameNotQuest
	} else {
		flags |= noxflags.GameNotQuest
	}
	return noxWorldHostPlan{
		flags:        flags,
		createOrJoin: 1,
		mapIndex:     0,
		quest:        quest,
		showTubes:    quest,
		allowed:      quest || noxWorldRegularHostEnabled(flags),
		mouse:        image.Pt(408, 239),
	}
}

func noxWorldRegularHostEnabled(flags noxflags.GameFlag) bool {
	return !flags.Has(noxflags.GameWOLOfficialSession)
}

func noxWorldServerEndpoint(srv discover.Server) (netip.AddrPort, error) {
	port := srv.Port
	addr := srv.IP.Unmap()
	if !addr.IsValid() {
		text := strings.TrimSpace(srv.Address)
		var err error
		addr, err = netip.ParseAddr(text)
		if err != nil {
			ap, err2 := netip.ParseAddrPort(text)
			if err2 != nil {
				return netip.AddrPort{}, fmt.Errorf("invalid server address %q: %w", srv.Address, err)
			}
			addr = ap.Addr().Unmap()
			if port == 0 {
				port = int(ap.Port())
			}
		}
	}
	if !addr.Is4() {
		return netip.AddrPort{}, fmt.Errorf("server address %q is not IPv4", addr)
	}
	if port <= 0 || port > int(^uint16(0)) {
		return netip.AddrPort{}, fmt.Errorf("invalid server port %d", port)
	}
	return netip.AddrPortFrom(addr, uint16(port)), nil
}

func noxWorldClampByte(v int) byte {
	return byte(min(max(v, 0), int(^uint8(0))))
}

func noxWorldServerProtocolVersion(srv discover.Server) NoxVersion {
	if srv.ProtocolVersion != nil {
		return NoxVersion(*srv.ProtocolVersion)
	}
	// HTTP/XWIS entries may not have a UDP response. Preserve their existing
	// resolution-based hint only when no wire version was actually observed.
	if srv.Res.HighRes || srv.Res.Width > 1024 || srv.Res.Height > 768 {
		return noxProtoVersionHighRes
	}
	return noxProtoVersionLegacy
}

func noxWorldServerRecord(srv discover.Server) legacy.Nox_gui_server_ent_t {
	record := legacy.Nox_gui_server_ent_t{
		PingMilliseconds:   9999,
		ProtocolVersion:    uint32(noxWorldServerProtocolVersion(srv)),
		CurrentPlayerCount: noxWorldClampByte(srv.Players.Cur),
		MaxPlayerCount:     noxWorldClampByte(srv.Players.Max),
	}
	record.SetServerName(noxWorldTruncateServerName(srv.Name))
	if srv.Ping > 0 {
		record.PingMilliseconds = int32(min(srv.Ping.Milliseconds(), int64(^uint32(0)>>1)))
	}
	if srv.Quest != nil {
		record.SetQuestLevel(uint16(min(max(srv.Quest.Stage, 0), int(^uint16(0)))))
	}
	if info := srv.FilterInfo; info != nil {
		record.AccessFlags = info.Status
		record.ResolutionAndFlags = info.Resolution
		record.SetFlags(noxflags.GameFlag(info.Flags))
		record.SetMapName(info.MapName)
		record.AllowedSpellMask = info.Spells
		record.AllowedWeaponMask = info.Weapons
		record.AllowedArmorMask = info.Armor
		return record
	}
	record.SetMapName(srv.Map)
	record.SetFlags(noxflags.GameFlag(gameModeToFlags(srv.Mode)))
	switch srv.Access {
	case lobby.AccessClosed:
		record.AccessFlags = byte(server.ServerClosed)
	case lobby.AccessPassword:
		record.AccessFlags = byte(server.ServerPrivate)
	}
	return record
}

func noxWorldClearSelectedServer() {
	legacy.SetSelectedLobbyServer_69B3B4(nil)
	legacy.SetLobbyServerInfoOpen_69B564(0)
	*memmap.PtrUint32(0x5D4594, legacy.LobbySelectedPortOffset_69B3A0) = 0
	if noxWorldSelectedFree != nil {
		noxWorldSelectedFree()
	}
	noxWorldSelected = nil
	noxWorldSelectedFree = nil
}

func noxWorldSetSelectedServer(srv discover.Server) error {
	noxWorldClearSelectedServer()
	endpoint, err := noxWorldServerEndpoint(srv)
	if err != nil {
		return err
	}

	rec, freeRec := alloc.New(legacy.Nox_gui_server_ent_t{})
	*rec = noxWorldServerRecord(srv)
	rec.SetAddr(endpoint.Addr().String())
	rec.SetPort(endpoint.Port())

	noxWorldSelected = rec
	noxWorldSelectedFree = freeRec
	legacy.SetSelectedLobbyServer_69B3B4(rec)
	legacy.SetLobbyServerInfoOpen_69B564(1)
	*memmap.PtrUint32(0x5D4594, legacy.LobbySelectedPortOffset_69B3A0) = uint32(endpoint.Port())
	clientSetServerHost(endpoint.Addr().String())
	return nil
}

func noxWorldInfoPosition(pos image.Point) image.Point {
	return image.Pt(
		min(max(pos.X-65, 216), 470),
		min(max(pos.Y-20, 27), 331),
	)
}

type noxWorldInfoLine struct {
	text  string
	color int
}

func noxWorldServerInfoLines(row noxWorldServerRow, online bool, localize func(string) string) []noxWorldInfoLine {
	// GAME.EXE 4394D0 draws the details separately from the list columns.
	srv := row.server
	flags := noxflags.GameFlag(gameModeToFlags(srv.Mode))
	mapName := srv.Map
	if info := srv.FilterInfo; info != nil {
		flags = noxflags.GameFlag(info.Flags)
		mapName = info.MapName
	}

	endpoint, _ := noxWorldServerEndpoint(srv)
	name := row.name
	if srv.Name == "" && endpoint.IsValid() {
		name = endpoint.String()
	}
	ping := row.ping
	if row.pingValue == 9999 {
		ping = "--"
	}
	gap := noxWorldInfoLine{"", -1}
	lines := make([]noxWorldInfoLine, 0, 24)
	field := func(key, value string) {
		if len(lines) != 0 {
			lines = append(lines, gap)
		}
		lines = append(lines, noxWorldInfoLine{localize(key), 14}, noxWorldInfoLine{value, -1})
	}
	field("Name", name)
	if srv.HostName != "" {
		field("GameHost", srv.HostName)
	} else if online && endpoint.IsValid() {
		field("GameHost", endpoint.String())
	}
	field("Ping", ping)
	field("GameType", localize(legacy.WOLGameModeStringID(flags)))
	if flags.Has(noxflags.GameModeQuest) && srv.Quest != nil {
		field("Stage", strconv.Itoa(srv.Quest.Stage))
	}
	field("Map", mapName)
	lines = append(lines, gap)
	if flags&(noxflags.GameIndividualLadder|noxflags.GameClanLadder) != 0 {
		kind := "Clan"
		if flags.Has(noxflags.GameIndividualLadder) {
			kind = "Individual"
		}
		lines = append(lines, noxWorldInfoLine{localize(kind), 6}, noxWorldInfoLine{localize("Ladder"), 6})
	}
	field("Occupancy", row.players)
	if res := noxWorldServerInfoResolution(srv, flags); res != "" {
		field("Resolution", res)
	}
	return lines
}

func noxWorldServerInfoResolution(srv discover.Server, flags noxflags.GameFlag) string {
	if info := srv.FilterInfo; info != nil {
		if !flags.Has(noxflags.GameOnline) {
			return ""
		}
		code := server.ServerFlags2(info.Resolution).DisplayMode()
		if srv.Source == "xwis" && srv.ProtocolVersion == nil {
			if res := xwis.Resolution(code); !res.Unknown() {
				return res.String()
			}
			return ""
		}
		return get_video_mode_string(int(code))
	}
	if srv.Res.Width > 0 && srv.Res.Height > 0 {
		return fmt.Sprintf("%dx%d", srv.Res.Width, srv.Res.Height)
	}
	return ""
}

func noxWorldServerRows(servers []discover.Server, localize func(string) string) []noxWorldServerRow {
	rows := make([]noxWorldServerRow, 0, min(len(servers), noxWorldMaxServers))
	seen := make(map[string]struct{}, min(len(servers), noxWorldMaxServers))
	for _, srv := range servers {
		addr := noxWorldServerAddress(srv)
		// GAME.EXE clientOnLobbyServer rejects entries without an address.
		if addr == "" {
			continue
		}
		key := addr + "\x00" + strconv.Itoa(srv.Port)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}

		name := srv.Name
		if name == "" {
			name = fmt.Sprintf("%s:%d", addr, srv.Port)
		}
		name = noxWorldTruncateServerName(name)

		mode := noxWorldGameModeString(srv.Mode, localize)
		if srv.Mode == lobby.ModeQuest && srv.Quest != nil {
			mode = fmt.Sprintf("%s %d", mode, srv.Quest.Stage)
		}

		pingValue := int64(9999)
		ping := "--"
		if srv.Ping > 0 {
			pingValue = srv.Ping.Milliseconds()
			ping = strconv.FormatInt(pingValue, 10)
		}

		statusValue := 0
		var status string
		switch srv.Access {
		case lobby.AccessPassword:
			statusValue = 0x20
			status = localize("Noxworld.wnd:private")
		case lobby.AccessClosed:
			statusValue = 0x10
			status = localize("Noxworld.wnd:closed")
		default:
			if srv.Players.Cur < srv.Players.Max {
				status = localize("Open")
			} else {
				status = localize("Full")
			}
		}

		rows = append(rows, noxWorldServerRow{
			server:      srv,
			name:        name,
			players:     fmt.Sprintf("%d/%d", srv.Players.Cur, srv.Players.Max),
			mode:        mode,
			ping:        ping,
			pingValue:   pingValue,
			status:      status,
			statusValue: statusValue,
		})
		if len(rows) == noxWorldMaxServers {
			break
		}
	}
	return rows
}

func noxWorldNextSorting(current, buttonID int) int {
	base := (buttonID - 10047) * 2
	if current == base {
		return base + 1
	}
	return base
}

func noxWorldSortRows(rows []noxWorldServerRow, sorting int) {
	if sorting < 0 || sorting > 9 {
		return
	}
	// The PE32 list sorter inserts a new equal-key record before the old
	// one. Reversing before a stable sort preserves that exact tie rule.
	slices.Reverse(rows)
	desc := sorting&1 != 0
	kind := sorting / 2
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		var order int
		switch kind {
		case 0:
			order = strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name))
		case 1:
			order = cmp.Compare(a.server.Players.Cur, b.server.Players.Cur)
		case 2:
			order = strings.Compare(a.mode, b.mode)
		case 3:
			order = cmp.Compare(a.pingValue, b.pingValue)
		case 4:
			order = cmp.Compare(a.statusValue, b.statusValue)
		}
		if desc {
			return order > 0
		}
		return order < 0
	})
}

func newNoxWorldNativeState(win *gui.Window) *noxWorldNativeState {
	if win == nil {
		return nil
	}
	st := &noxWorldNativeState{
		root:       win,
		status:     win.ChildByID(10011),
		list:       win.ChildByID(10037),
		info:       win.ChildByID(10033),
		infoList:   win.ChildByID(10034),
		infoSlider: win.ChildByID(10032),
		infoUp:     win.ChildByID(10035),
		infoDown:   win.ChildByID(10036),
		join:       win.ChildByID(10001),
		selected:   -1,
		sorting:    0,
		results:    make(chan noxWorldDiscoveryResult, 4),
		discover:   discover.ListServers,
	}
	st.onJoin = st.beginNoxWorldJoin
	st.onHost = func(quest bool) error { return st.beginHost(quest, true) }
	for i, id := range [...]uint{10038, 10039, 10040, 10041, 10042} {
		st.columns[i] = win.ChildByID(id)
	}
	st.slider = win.ChildByID(10053)
	st.up = win.ChildByID(10043)
	st.down = win.ChildByID(10044)
	if st.status == nil || st.list == nil || st.slider == nil || st.up == nil || st.down == nil ||
		st.info == nil || st.infoList == nil || st.infoSlider == nil || st.infoUp == nil || st.infoDown == nil || st.join == nil {
		return nil
	}
	for _, col := range st.columns {
		if col == nil {
			return nil
		}
		col.SetInputProc(st.listInput)
		// Preserve the widget's structural parent, but route notifications to
		// the native-width controller instead of the legacy master list proc.
		col.DrawData().Window = win
		col.DispatchWindowMessage(&WindowListSetScrollUpButton{Button: st.up})
		col.DispatchWindowMessage(&WindowListSetScrollDownButton{Button: st.down})
		col.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventListSetScrollbar, st.slider.C(), 0))
	}
	// The browser starts with an empty list and a shared zero-range slider.
	st.slider.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetRange, 0, 0))
	st.list.SetInputProc(st.listInput)
	st.slider.DrawData().Window = win
	st.up.DrawData().Window = win
	st.down.DrawData().Window = win
	st.infoList.DispatchWindowMessage(&WindowListSetScrollUpButton{Button: st.infoUp})
	st.infoList.DispatchWindowMessage(&WindowListSetScrollDownButton{Button: st.infoDown})
	st.infoList.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventListSetScrollbar, st.infoSlider.C(), 0))
	st.infoSlider.DrawData().Window = win
	st.infoUp.DrawData().Window = win
	st.infoDown.DrawData().Window = win
	gui.SetScrollListBoxTextMode(st.infoList)
	st.infoList.SetEnabled(true)
	st.join.DrawData().Window = win
	// GAME.EXE sub_439370 detaches this popup before making it modal. As a
	// sibling of the Nox World root it wins hit-testing over the list below.
	if st.info.SetParent(nil) != 0 {
		return nil
	}
	// GAME.EXE uses the 10046 draw callback to check the pointer once per frame.
	win.ChildByID(10046).SetDraw(func(_ *gui.Window, _ *gui.WindowData) int {
		st.dismissInfoOutside(noxClient.GetMousePos())
		return 1
	})
	st.filter = legacy.NewWOLFilter(win)

	// The native controller opens directly in the original list-mode view.
	for _, id := range [...]uint{10020, 10021} {
		if child := win.ChildByID(id); child != nil {
			child.Hide()
		}
	}
	st.info.Hide()
	st.list.Show()
	if button := win.ChildByID(10004); button != nil {
		button.DrawData().StateFlags |= 0x4
	}
	if button := win.ChildByID(10005); button != nil {
		button.DrawData().StateFlags &^= 0x4
	}
	if button := win.ChildByID(10002); button != nil {
		button.SetEnabled(noxWorldRegularHostEnabled(noxflags.GetGame()))
	}
	st.setStatus(noxWorldLocalizedString("ListJoinServer"))
	return st
}

func (st *noxWorldNativeState) listInput(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	var arrow *gui.Window
	switch ev.EventCode() {
	case int(input.NOX_MOUSE_WHEEL_UP):
		arrow = st.up
	case int(input.NOX_MOUSE_WHEEL_DOWN):
		arrow = st.down
	default:
		return gui.ScrollListBoxProc(win, ev)
	}
	st.root.DispatchWindowMessage(&WindowControlActivated{Control: arrow})
	// GAME.EXE 438EF0 lets the event reach the master list after the column.
	return nil
}

func (st *noxWorldNativeState) setStatus(text string) {
	if st != nil && st.status != nil {
		st.status.DispatchWindowMessage(&gui.StaticTextSetText{Str: text})
	}
}

func (st *noxWorldNativeState) clearList() {
	if st == nil {
		return
	}
	for _, col := range st.columns {
		col.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	}
}

func (st *noxWorldNativeState) clearSelection() {
	if st == nil {
		return
	}
	st.hideInfo()
	st.setRowSelection(-1)
	if st.infoList != nil {
		st.infoList.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
	}
	noxWorldClearSelectedServer()
}

func (st *noxWorldNativeState) setRowSelection(index int) {
	st.selected = index
	event := gui.AsWindowEvent(0x4013, uintptr(index), 0)
	for _, col := range st.columns {
		col.DispatchWindowMessage(event)
	}
}

func (st *noxWorldNativeState) hideInfo() {
	st.info.Hide()
	st.info.StackPop()
}

func (st *noxWorldNativeState) dismissInfoOutside(mouse image.Point) {
	info := st.info
	if info == nil || info.GetFlags().IsHidden() || legacy.LobbyJoinPending_69B558() != 0 {
		return
	}
	// GAME.EXE 438C80 expands the hit area by 32 pixels on each side.
	margin := image.Pt(32, 32)
	origin := info.GlobalPos()
	lo := origin.Sub(margin)
	hi := origin.Add(info.Size()).Add(margin)
	if mouse.X < lo.X || mouse.X > hi.X || mouse.Y < lo.Y || mouse.Y > hi.Y {
		st.clearSelection()
		st.root.Focus()
	}
}

func (st *noxWorldNativeState) selectServer(ind int, pos image.Point) error {
	if st == nil || ind < 0 || ind >= len(st.rows) {
		if st != nil {
			st.clearSelection()
		}
		return errors.New("no server selected")
	}
	row := st.rows[ind]
	if err := noxWorldSetSelectedServer(row.server); err != nil {
		st.clearSelection()
		return err
	}
	st.setRowSelection(ind)
	if st.infoList != nil {
		st.infoList.DispatchWindowMessage(gui.AsWindowEvent(0x400F, 0, 0))
		for _, line := range noxWorldServerInfoLines(row, st.online, noxWorldLocalizedString) {
			gui.AddScrollListBoxLineColor(st.infoList, line.text, line.color)
		}
		if info := row.server.FilterInfo; info != nil && noxflags.GameFlag(info.Flags).Has(noxflags.GameOnline) {
			legacy.AppendWOLServerRuleDetails(st.infoList, info.Spells, info.Weapons, info.Armor, noxWorldLocalizedString)
		}
	}
	if st.info != nil {
		st.info.SetPos(noxWorldInfoPosition(pos))
		if st.info.ShowModal() != 0 {
			st.info.Show()
		}
		if st.info.GUI().StackHead() != st.info {
			st.info.StackPush()
		}
	}
	return nil
}

func (st *noxWorldNativeState) joinSelected() error {
	if st == nil || st.selected < 0 || st.selected >= len(st.rows) {
		return errors.New("no server selected")
	}
	if st.onJoin == nil {
		return errors.New("server join action is unavailable")
	}
	return st.onJoin(st.rows[st.selected].server)
}

func (st *noxWorldNativeState) host(quest bool) error {
	if st == nil || st.onHost == nil {
		return errors.New("server host action is unavailable")
	}
	return st.onHost(quest)
}

func noxWorldAddListLine(win *gui.Window, text string) {
	cstr, free := alloc.CString16(text)
	defer free()
	win.DispatchWindowMessage(gui.AsWindowEvent(0x400D, uintptr(unsafe.Pointer(cstr)), 4))
}

func (st *noxWorldNativeState) renderRows() {
	if st == nil {
		return
	}
	st.clearList()
	for _, row := range st.rows {
		for i, text := range [...]string{row.name, row.players, row.mode, row.ping, row.status} {
			noxWorldAddListLine(st.columns[i], text)
		}
	}
}

func (st *noxWorldNativeState) startSlideIn() {
	// GAME.EXE 437AD8 creates the same vertical slide for both Games and Network.
	st.anim = createMenuSlideAnimation_43C5B0(st.root, 0, 0, 0, -480, 0, 20, 0, -40)
	st.root.AddCleanup(st.freeAnimation)
	st.nextRefresh = platformTicks() + noxWorldInitialRefreshDelay // GAME.EXE 438013
}

func (st *noxWorldNativeState) startSlideOut(done func()) {
	// GAME.EXE 438370 starts the upward browser slide.
	st.closeRefreshDialog()
	st.hideInfo()
	st.anim.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	st.anim.SetDoneOut(done)
	clientPlaySoundSpecial(sound.SoundShellSlideOut, 100)
}

func (st *noxWorldNativeState) suspendForPlayerSelection() {
	// GAME.EXE 43B460 slides the browser out alongside the player picker
	// and keeps the browser for a possible return.
	st.startSlideOut(func() {
		st.root.Hide()
		if picker := gui.FindAnimForStateID(noxClient.GameGetStateCode()); picker != nil {
			gui.SetAnimGlobalState(picker.State())
		}
	})
}

func (st *noxWorldNativeState) resumeAfterPlayerSelection() {
	// GAME.EXE 43823C reuses the browser and its results.
	st.anim.SetDoneOut(nil)
	st.anim.SetState(gui.AnimIn)
	gui.SetAnimGlobalState(gui.AnimIn)
	noxWorldClearSelectedServer()
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	noxServer.setQuestModeSelection_4D6F60(0)
	legacy.SetQuestJoinSelection_4D6F80(0)
	noxServer.SetUpdateFunc2(noxWorldPoll)
	setMainMenuLoadingTextHidden_4A24C0(true)
	setOptionsBackEnabled_4A1BE0(0)
	gui.FocusMainBg()
	clientPlaySoundSpecial(sound.SoundShellSlideIn, 100)
}

func (st *noxWorldNativeState) freeAnimation() {
	st.anim.Free()
	st.anim = nil
}

// startRefresh follows the list reset and wait dialog from GAME.EXE 004378B0
// (PE32 file offset 0x0378B0) before launching OpenNox discovery.
func (st *noxWorldNativeState) startRefresh() {
	if st == nil {
		return
	}
	if st.anim.State() == gui.AnimIn || hasModalDialog_44A4A0() {
		st.refreshDeferred = true
		return
	}
	st.refreshDeferred = false
	st.nextRefresh = platformTicks() + noxWorldRefreshInterval // GAME.EXE 437997
	if st.cancel != nil {
		st.cancel()
	}
	st.generation++
	generation := st.generation
	ctx, cancel := context.WithCancel(context.Background())
	st.cancel = cancel
	st.clearSelection()
	st.rows = nil
	st.clearList()
	winNewDialogID(st.root, "Wolchat.c:PleaseWait", noxWorldStringsFile)
	st.refreshDialog = activeModalDialog_69F0A4
	st.refreshDrawPending = st.refreshDialog != nil

	results := st.results
	discoverServers := st.discover
	log := noxlog.WithSystem(noxClient.Log, "discover")
	go func() {
		servers, err := discoverServers(ctx, log)
		if ctx.Err() != nil {
			return
		}
		res := noxWorldDiscoveryResult{generation: generation, servers: servers, err: err}
		select {
		case results <- res:
		case <-ctx.Done():
		}
	}()
}

func (st *noxWorldNativeState) autoRefreshDue(now uint64) bool {
	// GAME.EXE 00438977 (PE32 0x038977) checks the list windows and pending
	// selections. The deadline check at 00438A01 is strict.
	return st.nextRefresh != 0 && now > st.nextRefresh && st.cancel == nil && !st.refreshDeferred &&
		!st.root.GetFlags().IsHidden() && st.list != nil && !st.list.GetFlags().IsHidden() &&
		(st.info == nil || st.info.GetFlags().IsHidden()) &&
		legacy.LobbyHostSelectionActive_69B55C() == 0 && legacy.LobbyJoinPending_69B558() == 0
}

func (st *noxWorldNativeState) closeRefreshDialog() {
	if st.refreshDialog != nil && st.refreshDialog == activeModalDialog_69F0A4 && modalDialogOwner_69F0A8 == st.root {
		dismissActiveDialog_44A400()
	}
	st.refreshDialog = nil
	st.refreshDrawPending = false
}

// noxWorldPoll advances the browser from GAME.EXE 00438770 (PE32 0x038770).
func noxWorldPoll() bool {
	st := noxWorldNative
	if st == nil {
		return true
	}
	switch st.anim.State() {
	case gui.AnimIn, gui.AnimOut, gui.AnimOutDone:
		return true
	}
	if selectPlayer := st.hostSelection; selectPlayer != nil {
		if st.hostCursorPending {
			// GAME.EXE 438C80 selects cursor 9 in create mode. Leave the
			// browser open for the draw that follows this update.
			st.hostCursorPending = false
			noxClient.Nox_client_setCursorType(gui.CursorCreateGame)
			return true
		}
		st.hostSelection = nil
		noxClient.Nox_client_setCursorType(gui.CursorSelect)
		if err := selectPlayer(); err != nil {
			noxClient.Log.Warn("cannot open host player selection", "err", err)
		}
		return true
	}
	st.pollDiscovery()
	return true
}

func (st *noxWorldNativeState) pollDiscovery() {
	if st.refreshDeferred && !hasModalDialog_44A4A0() {
		st.startRefresh()
	}
	if st.refreshDrawPending {
		// Client.Update draws immediately after this poll. Keep the dialog
		// through that draw even if discovery completed in the opening frame.
		st.refreshDrawPending = false
		return
	}
	for {
		select {
		case result := <-st.results:
			if result.generation == st.generation {
				st.applyDiscoveryResult(result)
			}
		default:
			if st.autoRefreshDue(platformTicks()) {
				st.startRefresh()
			}
			return
		}
	}
}

func (st *noxWorldNativeState) applyDiscoveryResult(result noxWorldDiscoveryResult) {
	if st.cancel != nil {
		st.cancel()
		st.cancel = nil
	}
	st.closeRefreshDialog()
	if result.err != nil && !isCtxTimeout(result.err) {
		noxlog.WithSystem(noxClient.Log, "discover").Warn("server refresh failed", "err", result.err)
	}
	servers := slices.DeleteFunc(result.servers, func(srv discover.Server) bool {
		return !noxWorldServerPassesFilter(srv)
	})
	st.rows = noxWorldServerRows(servers, noxWorldLocalizedString)
	noxWorldSortRows(st.rows, st.sorting)
	st.renderRows()
	st.setStatus(noxWorldLocalizedString("ListJoinServer"))
	noxlog.WithSystem(noxClient.Log, "discover").Info("native server list updated", "servers", len(st.rows))
}

func closeNoxWorldNativeState() {
	if noxWorldNative != nil {
		noxWorldNative.freeAnimation()
		if noxWorldNative.cancel != nil {
			noxWorldNative.cancel()
		}
		noxWorldNative.closeRefreshDialog()
		if noxWorldNative.hostSelection != nil {
			noxClient.Nox_client_setCursorType(gui.CursorSelect)
		}
		if noxWorldNative.filter != nil {
			legacy.DestroyWOLFilter()
		}
		if noxWorldNative.info != nil {
			noxWorldNative.info.Destroy()
		}
	}
	noxWorldNative = nil
	noxServer.SetUpdateFunc2(nil)
}

func leaveNoxWorldForPlayerSelection() {
	closeNoxWorldNativeState()
	if serverBrowserWindow_69B518 != nil {
		serverBrowserWindow_69B518.Destroy()
		serverBrowserWindow_69B518 = nil
	}
}

func showNoxWorldPlayerSelection(quest bool) error {
	hasPlayer := legacy.Nox_client_countPlayerFiles02_4DC630() != 0
	if quest {
		hasPlayer = legacy.Nox_client_countPlayerFiles04_4DC7D0() != 0
	}
	if hasPlayer {
		legacy.SetCharacterSelectionExtraPop_4A7A70(1)
		if showCharacterSelectionLegacy_4A4DB0() == 0 {
			return errors.New("cannot show character selection")
		}
		return nil
	}

	legacy.SetCharacterSelectionExtraPop_4A7A70(0)
	noxClient.GameAddStateCode(client.StateClassSelect)
	if !noxClient.GameStateSwitch() {
		return errors.New("cannot show class selection")
	}
	return nil
}

func (st *noxWorldNativeState) slideToPlayerSelection(quest bool) error {
	st.suspendForPlayerSelection()
	if err := showNoxWorldPlayerSelection(quest); err != nil {
		noxClient.GamePopState()
		showServerBrowser_4379F0()
		return err
	}
	return nil
}

func (st *noxWorldNativeState) beginHost(quest, drawCursor bool) error {
	// GAME.EXE IDs 10002 and 10003 both enter create mode, select the
	// first map region, and continue into the player picker. Keep the map
	// selector as a 32-bit game value but retain every runtime pointer in
	// the native GUI owner.
	plan := noxWorldPlanHost(noxflags.GetGame(), quest)
	noxClient.Log.Info("NoxWorld host action", "quest", plan.quest, "allowed", plan.allowed, "flags", plan.flags)
	if !plan.allowed || st.hostSelection != nil {
		return nil
	}
	noxWorldClearSelectedServer()
	legacy.SetLobbyHostSelectionActive_69B55C(plan.createOrJoin)
	legacy.SetLobbySelectedRegion_59C574(plan.mapIndex)
	nox_client_setMousePos_430B10(plan.mouse.X, plan.mouse.Y)
	if plan.flags.Has(noxflags.GameOnline) {
		noxflags.SetGame(noxflags.GameOnline)
	}
	if plan.flags.Has(noxflags.GameNotQuest) {
		noxflags.SetGame(noxflags.GameNotQuest)
	} else {
		noxflags.UnsetGame(noxflags.GameNotQuest)
	}
	noxServer.setQuestModeSelection_4D6F60(bool2int(plan.quest))
	legacy.SetFloatingPlayerTubesVisible_470AA0(int32(bool2int(plan.showTubes)))

	if !drawCursor {
		leaveNoxWorldForPlayerSelection()
		return showNoxWorldPlayerSelection(plan.quest)
	}
	st.hostSelection = func() error {
		return st.slideToPlayerSelection(plan.quest)
	}
	st.hostCursorPending = true
	return nil
}

func (st *noxWorldNativeState) beginNoxWorldJoin(srv discover.Server) error {
	if err := noxWorldSetSelectedServer(srv); err != nil {
		return err
	}
	if err := openLobbyDiscoverySocket_554B40(0); err != nil {
		noxWorldClearSelectedServer()
		return fmt.Errorf("create join socket: %w", err)
	}
	noxClient.westwoodJoin.selectChannel(st.westwood, srv.WestwoodChannel)

	legacy.SetLobbyHostSelectionActive_69B55C(0)
	noxflags.SetGame(noxflags.GameOnline)
	// The local Client role is independent of hosting: CONNECT_RESULT_OK
	// needs it to initialize things and rendering before the remote map.
	noxflags.UnsetGame(noxflags.GameHost | noxflags.GameModeMask | noxflags.GameModeCoop)
	noxflags.SetGame(noxflags.GameFlag(gameModeToFlags(srv.Mode)))
	if srv.Mode == lobby.ModeQuest {
		noxflags.UnsetGame(noxflags.GameNotQuest)
		noxServer.setQuestModeSelection_4D6F60(1)
		legacy.SetQuestJoinSelection_4D6F80(1)
		legacy.SetFloatingPlayerTubesVisible_470AA0(1)
	} else {
		noxflags.SetGame(noxflags.GameNotQuest)
		noxServer.setQuestModeSelection_4D6F60(0)
		legacy.SetQuestJoinSelection_4D6F80(0)
		legacy.SetFloatingPlayerTubesVisible_470AA0(0)
	}

	startNoxWorldJoin()
	return st.slideToPlayerSelection(srv.Mode == lobby.ModeQuest)
}

// noxGameShowGameSelNative owns the Nox World window through native pointers.
// The original controller stores most child windows in 32-bit integer globals,
// which truncates their addresses on 64-bit hosts before the first frame.
func showServerBrowser_4379F0() int {
	// GAME.EXE 4379F0 handles request 2 by exiting Solo Quest setup.
	if memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C) == 2 {
		noxServer.setQuestModeSelection_4D6F60(0)
		legacy.SetQuestJoinSelection_4D6F80(0)
		closeNoxWorldToPreviousMenu()
		return 1
	}

	noxClient.westwoodJoin.leave()
	legacy.ResetLobbyJoin()
	if serverBrowserWindow_69B518 != nil && !serverBrowserWindow_69B518.GetFlags().Has(gui.StatusDestroyed) {
		serverBrowserWindow_69B518.ShowModal()
		if st := noxWorldNative; st == nil || st.anim == nil {
			gui.SetAnimGlobalState(gui.AnimInDone)
		} else if state := st.anim.State(); state == gui.AnimOut || state == gui.AnimOutDone {
			st.resumeAfterPlayerSelection()
		}
		return 1
	}

	win := nox_new_window_from_file("noxworld.wnd", noxWorldWindowProc)
	if win == nil {
		return 0
	}
	serverBrowserWindow_69B518 = win
	win.SetInputProc(noxWorldWindowProc)
	if win.ShowModal() != 0 {
		win.Destroy()
		serverBrowserWindow_69B518 = nil
		return 0
	}
	noxWorldNative = newNoxWorldNativeState(win)
	if noxWorldNative == nil {
		noxClient.Log.Error("cannot initialize native Nox World controls")
		win.Destroy()
		serverBrowserWindow_69B518 = nil
		return 0
	}
	st := noxWorldNative
	win.AddCleanup(func() {
		if noxWorldNative == st {
			closeNoxWorldNativeState()
			serverBrowserWindow_69B518 = nil
		}
	})
	noxWorldNative.online = noxServer.Announce
	if !noxWorldNative.online {
		noxWorldNative.discover = discover.ListLANServers
	} else if lobby := winWestwoodLobby; lobby != nil && lobby.client != nil {
		listRooms := lobby.client.ListRooms
		if lobby.gameServices.HasGameres() {
			noxWorldNative.westwood = lobby.client
		}
		noxWorldNative.discover = func(ctx context.Context, log *slog.Logger) ([]discover.Server, error) {
			return discover.ListWestwoodServers(ctx, log, listRooms)
		}
	}
	noxWorldClearSelectedServer()
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	if err := openLobbyDiscoverySocket_554B40(0); err != nil {
		noxClient.Log.Error("cannot create Nox World socket", "err", err)
		closeNoxWorldNativeState()
		win.Destroy()
		serverBrowserWindow_69B518 = nil
		return 0
	}
	noxServer.SetUpdateFunc2(noxWorldPoll)
	videoSetMaxSize(defaultVideoMaxSize()) // GAME.EXE 00438060 resets the cap on opening the browser.

	noxClient.GameAddStateCode(client.StateServerList)
	setMainMenuLoadingTextHidden_4A24C0(true)
	setOptionsBackEnabled_4A1BE0(0)
	gui.FocusMainBg()
	// GAME.EXE 4379F0 handles request 1 by entering create mode, setting
	// Quest mode, and clicking map region (408, 239). The native host path
	// performs those same steps and chooses the Quest character picker.
	if memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C) == 1 {
		gui.SetAnimGlobalState(gui.AnimInDone)
		if err := noxWorldNative.beginHost(true, false); err != nil {
			noxClient.Log.Error("cannot enter Solo Quest character selection", "err", err)
			return 0
		}
		return 1
	}
	noxWorldNative.startSlideIn()
	return 1
}

func noxWorldWindowProc(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st := noxWorldNative; st != nil {
		if st.hostSelection != nil || st.anim != nil && st.anim.State() != gui.AnimInDone {
			return gui.RawEventResp(1)
		}
	}
	switch ev := ev.(type) {
	case *WindowControlMouseEnter:
		clientPlaySoundSpecial(sound.SoundShellSelect, 100)
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		if ev.Control == nil {
			return nil
		}
		switch ev.Control.ID() {
		case 10001: // Join selected game
			if noxWorldNative != nil {
				if err := noxWorldNative.joinSelected(); err != nil {
					noxClient.Log.Warn("cannot join selected server", "err", err)
					noxWorldNative.setStatus(err.Error())
				}
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 10002: // Host Game
			if noxWorldNative != nil {
				if err := noxWorldNative.host(false); err != nil {
					noxClient.Log.Warn("cannot host regular game", "err", err)
					noxWorldNative.setStatus(err.Error())
				}
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 10003: // Host Quest
			if noxWorldNative != nil {
				if err := noxWorldNative.host(true); err != nil {
					noxClient.Log.Warn("cannot host quest game", "err", err)
					noxWorldNative.setStatus(err.Error())
				}
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 10004: // List
			if st := noxWorldNative; st != nil {
				st.setFilterVisible(false)
				st.startRefresh()
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 10005: // Filters
			if st := noxWorldNative; st != nil {
				st.setFilterVisible(true)
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 10010: // Back
			closeNoxWorldToPreviousMenu()
		case 10006: // Refresh
			if noxWorldNative != nil {
				legacy.SetLobbyHostSelectionActive_69B55C(0)
				noxWorldNative.startRefresh()
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		case 10043, 10044: // shared server-list up/down buttons
			if noxWorldNative != nil {
				for _, col := range noxWorldNative.columns {
					col.DispatchWindowMessage(ev)
				}
			}
		case 10035, 10036: // server-info up/down buttons
			if noxWorldNative != nil {
				noxWorldNative.infoList.DispatchWindowMessage(ev)
			}
		case 10047, 10048, 10049, 10050, 10051:
			if noxWorldNative != nil {
				noxWorldNative.clearSelection()
				noxWorldNative.sorting = noxWorldNextSorting(noxWorldNative.sorting, int(ev.Control.ID()))
				noxWorldSortRows(noxWorldNative.rows, noxWorldNative.sorting)
				noxWorldNative.renderRows()
			}
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		default:
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
		}
		return gui.RawEventResp(1)
	case *WindowSliderChanged:
		if noxWorldNative != nil {
			if ev.Slider != nil && ev.Slider.ID() == 10032 {
				noxWorldNative.infoList.DispatchWindowMessage(ev)
			} else {
				for _, col := range noxWorldNative.columns {
					col.DispatchWindowMessage(ev)
				}
			}
		}
		return gui.RawEventResp(1)
	case *WindowListSelection:
		if noxWorldNative != nil && ev.List != nil && ev.List.ID() >= 10038 && ev.List.ID() <= 10042 {
			if err := noxWorldNative.selectServer(int(ev.RowIndex), noxClient.GetMousePos()); err != nil {
				noxWorldNative.setStatus(err.Error())
			}
		}
		return gui.RawEventResp(1)
	case gui.WindowKeyPress:
		if ev.Key == keybind.KeyEsc && ev.Pressed {
			closeNoxWorldToPreviousMenu()
			return gui.RawEventResp(1)
		}
	}
	return nil
}

func closeNoxWorldToPreviousMenu() {
	if st := noxWorldNative; st != nil {
		switch st.anim.State() {
		case gui.AnimIn, gui.AnimOut:
			return
		case gui.AnimInDone:
			st.startSlideOut(closeNoxWorldToPreviousMenu)
			return
		}
	}
	closeNoxWorldMenu()
	if noxClient.GameGetStateCode() == westwoodLobbyState {
		if noxClient.GameStateSwitch() {
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return
		}
		closeWestwoodLobby()
		noxClient.GamePopState()
	}
	if noxClient.GameGetStateCode() == westwoodOnlineState {
		if noxClient.GameStateSwitch() {
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return
		}
		noxClient.GamePopState()
	}
	if noxClient.GameGetStateCode() == connectionState4AA270 {
		if memmap.Uint32(0x5D4594, legacy.SoloQuestMenuRequestOffset_75041C) != 2 && noxClient.GameStateSwitch() {
			clientPlaySoundSpecial(sound.SoundShellClick, 100)
			return
		}
		noxClient.GamePopState()
	}
	showMainMenuLegacy_4A1C00()
	clientPlaySoundSpecial(sound.SoundShellClick, 100)
}

func closeNoxWorldMenu() {
	noxClient.westwoodJoin.leave()
	closeNoxWorldNativeState()
	legacy.ResetLobbyJoin()
	if serverBrowserWindow_69B518 != nil {
		serverBrowserWindow_69B518.Destroy()
		serverBrowserWindow_69B518 = nil
	}
	if noxClient.GameGetStateCode() == client.StateServerList {
		noxClient.GamePopState()
	}
	noxWorldClearSelectedServer()
	stopLobbyDiscovery_554D10()
	// GAME.EXE keeps the MainBG loading label hidden on a menu return.
	setMainMenuLoadingTextHidden_4A24C0(true)
	setOptionsBackEnabled_4A1BE0(1)
	gui.SetAnimGlobalState(gui.AnimInDone)
}

type LobbyServerInfo struct {
	discover.Server
	Status             byte
	Flags              uint16 // TODO: should be the same as GameFlags
	Level              uint16
	MapX               int16
	MapY               int16
	Version            uint32
	ExperienceLimits   byte
	ResolutionAndFlags byte
	RestrictedPingMin  uint16
	RestrictedPingMax  uint16
	AllowedSpellMask   [20]byte
	AllowedWeaponMask  uint32
	AllowedArmorMask   uint32
}

func (s *LobbyServerInfo) String() string {
	addr := fmt.Sprintf("%s:%d", s.IP, s.Port)
	ping := ""
	if s.Ping > 0 {
		ping = fmt.Sprintf(" P:%s,", s.Ping)
	}
	return fmt.Sprintf("{%q, %q (%s), %d/%d,%s F:%v, M:%q, L:%d}", addr, s.Name, s.Source, s.Players.Cur, s.Players.Max, ping, s.Flags, s.Map, s.Level)
}

func onLobbyServerPacket(log *slog.Logger, addr string, port int, name string, packet []byte) bool {
	log = noxlog.WithSystem(log, "discover")
	log.Debug("ignoring server response", "addr", addr, "port", port, "name", name)
	return false
	/*
		ticks := uint64(binary.LittleEndian.Uint32(packet[44:]))
		if exp := *memmap.PtrUint32(0x5D4594, 814964); uint32(ticks) != exp {
			discover.Log.Printf("onLobbyServerPacket: ignoring server %q: invalid ts: 0x%x vs 0x%x", addr, ticks, exp)
			return false
		}
		mi := StrLenBytes(packet[10:])
		info := &LobbyServerInfo{
			Addr:       addr,
			Port:       port,
			Name:       name,
			Players:    int(packet[3]),
			MaxPlayers: int(packet[4]),
			ExperienceLimits: packet[5] | (packet[6] << 4),
			AllowedWeaponMask: binary.LittleEndian.Uint32(packet[7:]) & 0xffffff,
			Map:        string(packet[10 : 10+mi]),
			ResolutionAndFlags: packet[19],
			Status:     packet[20] | packet[21],
			Field_12:   binary.LittleEndian.Uint32(packet[24:]),
			GetFlags:      binary.LittleEndian.Uint16(packet[28:]),
			AllowedArmorMask: binary.LittleEndian.Uint32(packet[32:]),
			RestrictedPingMin: binary.LittleEndian.Uint16(packet[36:]),
			RestrictedPingMax: binary.LittleEndian.Uint16(packet[38:]),
			MapX: int16(binary.LittleEndian.Uint16(packet[40:])),
			MapY: int16(binary.LittleEndian.Uint16(packet[42:])),
			Ping:       time.Duration(platformTicks()-ticks) * time.Millisecond,
			Level:      binary.LittleEndian.Uint16(packet[68:]),
		}
		copy(info.AllowedSpellMask[:], packet[48:48+20])
		return onLobbyServer(info)
	*/
}

func refreshLobbyServerList_4378B0() {
	if hasModalDialog_44A4A0() {
		legacy.SetLobbyRefreshDeferred_69B594(1)
		return
	}

	legacy.SetLobbyRefreshStartedAt_69B578(platformTicks())
	lobbyDiscoveryComplete_69B568 = 0
	legacy.ClearLobbyServerListRows_4379C0()
	legacy.LobbyServerDetailsList_69B530().DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	legacy.ClearLobbyServerList_49FFA0(1)
	legacy.SetLobbyServerResultCount_69B584(0)

	ctx := context.Background()
	winNewDialogID(legacy.LobbyBrowserWindow_69B518(), "Wolchat.c:PleaseWait", "C:\\NoxPost\\src\\client\\shell\\noxworld.c")
	noxServer.NetStr.Responded = false
	go discoverAndPingServers(ctx, noxClient.Log)
	legacy.SetLobbyRefreshDeferred_69B594(0)
	legacy.SetLobbyRefreshDeadline_69B570(legacy.LobbyRefreshStartedAt_69B578() + noxWorldRefreshInterval)
}

func collectLobbyDiscoveryResults_438770() {
	if lobbyDiscoveryComplete_69B568 != 0 {
		return
	}
	log := noxlog.WithSystem(noxClient.Log, "discover")
	timer := time.NewTimer(10 * time.Millisecond)
	defer timer.Stop()
	var results []discover.Server
	select {
	case <-timer.C:
		return
	case results = <-discoverDone:
	}
	for _, result := range results {
		level := 0
		if result.Quest != nil {
			level = result.Quest.Stage
		}
		var status byte
		switch result.Access {
		case lobby.AccessClosed:
			status |= 0x10
		case lobby.AccessPassword:
			status |= 0x20
		}
		clientOnLobbyServer(log, &LobbyServerInfo{
			Server:  result,
			Flags:   gameModeToFlags(result.Mode),
			Status:  status,
			Level:   uint16(level),
			Version: uint32(noxWorldServerProtocolVersion(result)),
		})
	}
	dismissActiveDialog_44A400()
	legacy.ClearLobbyServerListRows_4379C0()
	legacy.RefreshLobbyMapRows_4A0360()
	lobbyDiscoveryComplete_69B568 = 1
}

func openLobbyDiscoverySocket_554B40(port int) error {
	if lobbyBroadcast != nil {
		return nil
	}
	conn, err := netstr.Listen(netip.AddrPortFrom(netip.IPv4Unspecified(), uint16(port)))
	if err != nil {
		netstr.Log.Println("cannot bind broadcast socket:", err)
		return err
	}
	lobbyBroadcast = conn
	noxClient.SetDrawFunc(clientWaitForLobbyResults)
	return nil
}

func stopLobbyDiscovery_554D10() int {
	if lobbyBroadcast != nil {
		_ = lobbyBroadcast.Close()
		lobbyBroadcast = nil
		noxClient.SetDrawFunc(nil)
	}
	return 0
}

func clientOnLobbyServer(log *slog.Logger, info *LobbyServerInfo) int {
	log = noxlog.WithSystem(log, "discover")
	log.Info("server response", "info", info)
	if legacy.LobbyServerResultCount_69B584() >= 2500 || legacy.LobbyJoinPending_69B558() != 0 || lobbyDiscoveryComplete_69B568 != 0 {
		log.Warn("ignoring server: don't need more results", "addr", info.Address)
		return 0
	}
	if info.Address == "" {
		log.Warn("ignoring server: invalid address", "addr", info.Address)
		return 0
	}
	if !legacy.IsNewLobbyServerEndpoint_4A0410(info.Address, info.Port) {
		log.Warn("ignoring server: duplicate?", "addr", info.Address)
		return 0
	}
	srv, freeSrv := alloc.New(legacy.Nox_gui_server_ent_t{})
	defer freeSrv()
	srv.MapX = info.MapX
	srv.MapY = info.MapY
	srv.SetVersion(info.Version)
	if info.Ping <= 0 {
		srv.PingMilliseconds = 9999 // UI interprets it as N/A
	} else {
		srv.PingMilliseconds = int32(info.Ping / time.Millisecond)
	}
	srv.AccessFlags = info.Status
	srv.ExperienceLimits = info.ExperienceLimits
	srv.ResolutionAndFlags = info.ResolutionAndFlags
	if info.Players.Cur < 0 || info.Players.Cur > 0xff {
		srv.CurrentPlayerCount = 255
	} else {
		srv.CurrentPlayerCount = byte(info.Players.Cur)
	}
	if info.Players.Max < 0 || info.Players.Cur > 0xff {
		srv.MaxPlayerCount = 255
	} else {
		srv.MaxPlayerCount = byte(info.Players.Max)
	}
	binary.LittleEndian.PutUint16(srv.RestrictedPingMin[:], info.RestrictedPingMin)
	binary.LittleEndian.PutUint16(srv.RestrictedPingMax[:], info.RestrictedPingMax)
	srv.SetMapName(info.Map)
	copy(srv.AllowedSpellMask[:], info.AllowedSpellMask[:])
	binary.LittleEndian.PutUint32(srv.AllowedWeaponMask[:], info.AllowedWeaponMask)
	binary.LittleEndian.PutUint32(srv.AllowedArmorMask[:], info.AllowedArmorMask)
	srv.SetFlags(noxflags.GameFlag(info.Flags))
	srv.SetQuestLevel(info.Level)
	srv.NewGame = 0
	if legacy.LobbySelectedRegion_59C574() == -1 || legacy.LobbyMapRegionAt_437860(int(srv.MapX), int(srv.MapY)) == legacy.LobbySelectedRegion_59C574() {
		if legacy.EvaluateLobbyFilter_4899C0(srv) != 0 {
			srv.SetAddr(info.Address)
			srv.ResultIndex = uint32(legacy.LobbyServerResultCount_69B584())
			srv.LegacyRowPointer = 0
			srv.SetPort(uint16(info.Port))
			srv.SetServerName(info.Name)
			srv.SetFlags(noxflags.GameFlag(info.Flags))
			legacy.Nox_wol_servers_addResult_4A0030(srv)
			legacy.Inc_nox_wol_server_result_cnt_815088()
		}
	}
	return 0
}

func clientWaitForLobbyResults() bool {
	waitForLobbyResults(lobbyBroadcast, netstr.RecvCanRead)
	return true
}

func waitForLobbyResults(conn net.PacketConn, flag netstr.RecvFlags) (int, error) {
	if conn == nil {
		return 0, client.ErrLobbyNoSocket
	}
	joinPending := func() bool {
		return legacy.LobbyJoinRequestPending_43B6D0() != 0 &&
			(noxClient == nil || noxClient.westwoodJoin.account == nil || noxClient.westwoodJoin.game != nil)
	}
	return netstr.WaitForLobbyResults(conn, legacy.SelectedLobbyIPv4_43B300(), flag, netstr.LobbyWaitOptions{
		OnResult: func(addr netip.AddrPort, data []byte) {
			saddr := addr.Addr().String()
			port := int(addr.Port())
			name := data[72:]
			name = name[:alloc.StrLenS(name)]
			onLobbyServerPacket(noxClient.Log, saddr, port, string(name), data)
		},
		OnPassRequired: func() {
			if joinPending() {
				legacy.SetClientJoinState_43AF90(legacy.LobbyJoinShowPasswordPrompt)
			}
		},
		OnPing: func(addr netip.AddrPort, buf []byte) {
			if joinPending() {
				legacy.SetClientJoinState_43AF90(legacy.LobbyJoinShowConnectionTest)
				buf[2] = byte(netmsg.MSG_SERVER_PONG)
				sendToServer(addr, buf[:8])
			}
		},
		OnConnectErr: func(errcode noxnet.ConnectError) bool {
			if errcode != noxnet.ErrDupSerial {
				if joinPending() {
					setLobbyJoinError_43AFA0(errcode)
				}
				return false
			}
			// TODO: Code above is disabled because it causes issues with players reconnecting to the server.
			//       For some reason the player record gets stuck in the server's player list, so this check fails.
			gameLog.Printf("connect error: %d (%s, ignored)", errcode, errcode.Name())
			// from code20
			if joinPending() && legacy.ClientJoinState_43AF80() == legacy.LobbyJoinWaitingForReply {
				legacy.SetClientJoinState_43AF90(legacy.LobbyJoinShowConnected)
			}
			return true
		},
		OnJoinOK: func() {
			if joinPending() && legacy.ClientJoinState_43AF80() == legacy.LobbyJoinWaitingForReply {
				legacy.SetClientJoinState_43AF90(legacy.LobbyJoinShowConnected)
			}
		},
		OnJoinFail: func() {
			if joinPending() {
				legacy.SetClientJoinState_43AF90(legacy.LobbyJoinScheduleRetry)
			}
		},
	})
}

func sendToServer(addr netip.AddrPort, data []byte) (int, error) {
	if lobbyBroadcast == nil {
		return 0, client.ErrLobbyNoSocket
	}
	if len(data) < 2 {
		return 0, nil
	}
	if lobbyBroadcast == nil {
		return 0, errors.New("no broadcast socket")
	}
	return lobbyBroadcast.WriteTo(data, net.UDPAddrFromAddrPort(addr))
}

func setLobbyJoinError_43AFA0(err noxnet.ConnectError) {
	gameLog.Printf("connect error: %d (%s)", err, err.Name())
	legacy.SetLobbyJoinError_69B36C(int(err))
	legacy.SetClientJoinState_43AF90(legacy.LobbyJoinShowError)
}

func backFromServerBrowser_4373A0() {
	// GAME.EXE routes the shared MainBG Escape key here. Native browser
	// windows have their own owner, not the old C controller globals.
	if noxWorldNative != nil {
		closeNoxWorldToPreviousMenu()
		return
	}

	c := noxClient
	if serverInfo := legacy.LobbyServerInfoWindow_69B52C(); !serverInfo.GetFlags().IsHidden() {
		serverInfo.Hide()
		legacy.SetLobbyServerInfoOpen_69B564(0)
		serverInfo.StackPop()
		legacy.LobbyBrowserWindow_69B518().Focus()
	}
	if legacy.LobbyListMode_59C570() == 1 || legacy.LobbySelectedRegion_59C574() == -1 {
		if legacy.LobbyHostSelectionActive_69B55C() == 1 {
			legacy.SetLobbyHostSelectionActive_69B55C(0)
			c.SetMouseBounds(image.Rect(0, 0, nox_win_width-1, nox_win_height-1))
			heading := c.Strings().GetStringInFile("ChooseArea", "C:\\NoxPost\\src\\client\\shell\\noxworld.c")
			legacy.LobbyBrowserHeading_69B528().DispatchWindowMessage(&gui.StaticTextSetText{Str: heading})
			clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
		} else {
			c.returnToPreviousMenu_43C1E0()
			legacy.ClearLobbyMapGeometry_49FF20()
			setOptionsBackEnabled_4A1BE0(1)
			clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
		}
	} else if legacy.LobbyHostSelectionActive_69B55C() == 1 {
		legacy.SetLobbyHostSelectionActive_69B55C(0)
		c.SetMouseBounds(image.Rect(0, 0, nox_win_width-1, nox_win_height-1))
		legacy.LobbyServerMapWindow_69B51C().Capture(false)
		legacy.SetLobbyMapMarkersEnabled_4375C0(1)
		heading := c.Strings().GetStringInFile("JoinServer", "C:\\NoxPost\\src\\client\\shell\\noxworld.c")
		legacy.LobbyBrowserHeading_69B528().DispatchWindowMessage(&gui.StaticTextSetText{Str: heading})
		clientPlaySoundSpecial(sound.SoundPermanentFizzle, 100)
	} else {
		legacy.ClearLobbyMapGeometry_49FF20()
		c.returnToPreviousMenu_43C1E0()
	}
}
