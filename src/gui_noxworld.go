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
	"unicode/utf16"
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
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/discover"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	lobbyBroadcast                *net.UDPConn
	discoverDone                  = make(chan []discover.Server, 1)
	lobbyDiscoveryComplete_69B568 int
	noxWorldNative                *noxWorldNativeState
	noxWorldSelected              *legacy.Nox_gui_server_ent_t
	noxWorldSelectedFree          func()
)

const (
	noxWorldMaxServers      = 2500
	noxWorldStringsFile     = "C:\\NoxPost\\src\\client\\shell\\noxworld.c"
	noxWorldRefreshDelay    = 1000   // milliseconds
	noxWorldRefreshInterval = 120000 // milliseconds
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
	endpoint    netip.AddrPort
	name        string
	nameSortKey string
	players     string
	playerCount byte
	mode        string
	modeSortKey []uint16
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
	refreshStartedAt   uint64
	nextRefresh        uint64
	hostSelection      func() error
	hostCursorPending  bool
	heldGameListArrow  *gui.Window
}

func noxWorldLocalizedString(id string) string {
	return noxClient.Strings().GetStringInFile(strman.ID(id), noxWorldStringsFile)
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
	addr := srv.IP
	if !addr.IsValid() || port == 0 {
		text := strings.TrimSpace(srv.Address)
		if embedded, err := netip.ParseAddrPort(text); err == nil {
			if !addr.IsValid() {
				addr = embedded.Addr()
			}
			if port == 0 {
				port = int(embedded.Port())
			}
		} else if !addr.IsValid() {
			addr, err = netip.ParseAddr(text)
			if err != nil {
				return netip.AddrPort{}, fmt.Errorf("invalid server address %q: %w", srv.Address, err)
			}
		}
	}
	addr = addr.Unmap()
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
	if srv.WestwoodProtocolVersion != nil {
		return NoxVersion(*srv.WestwoodProtocolVersion)
	}
	// Listings with no observed protocol version use their resolution hint.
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
	if info := srv.FilterInfo; info != nil {
		record.MapX = info.MapX
		record.MapY = info.MapY
		record.AccessFlags = info.Status
		record.ExperienceLimits = info.ExperienceLimits
		record.ResolutionAndFlags = info.Resolution
		binary.LittleEndian.PutUint16(record.RestrictedPingMin[:], info.RestrictedPingMin)
		binary.LittleEndian.PutUint16(record.RestrictedPingMax[:], info.RestrictedPingMax)
		record.SetFlags(noxflags.GameFlag(info.Flags))
		// The packed room has nine map-name bytes. Its Go reader is bounded
		// to the field, so the ninth byte can be kept for a full wire name.
		copy(record.MapNameText[:], info.MapName)
		record.AllowedSpellMask = info.Spells
		record.AllowedWeaponMask = info.Weapons
		record.AllowedArmorMask = info.Armor
		record.SetQuestLevel(info.ScoreLimitOrQuestStage)
		record.TimeLimitMinutes = info.TimeLimitMinutes
		record.NewGame = info.NewGame
		return record
	}
	if srv.Quest != nil {
		record.SetQuestLevel(uint16(min(max(srv.Quest.Stage, 0), int(^uint16(0)))))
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

func noxWorldServerDetailText(srv discover.Server, record *legacy.Nox_gui_server_ent_t, online bool) legacy.WOLServerDetailText {
	display := legacy.WOLServerDetailText{
		Name:       record.ServerName(),
		Host:       srv.HostName,
		Map:        srv.Map,
		Resolution: noxWorldServerInfoResolution(srv, record),
		HasStage:   srv.FilterInfo != nil || srv.Quest != nil,
		HasRules:   srv.FilterInfo != nil,
	}
	if info := srv.FilterInfo; info != nil {
		display.Map = info.MapName
	}
	if addr := record.Addr(); addr != "" && record.Port() != 0 {
		endpoint := net.JoinHostPort(addr, strconv.Itoa(record.Port()))
		if display.Name == "" {
			display.Name = endpoint
		}
		if online && display.Host == "" {
			display.Host = endpoint
		}
	}
	return display
}

func noxWorldServerInfoResolution(srv discover.Server, record *legacy.Nox_gui_server_ent_t) string {
	if srv.FilterInfo != nil {
		if !record.Flags().Has(noxflags.GameOnline) {
			return ""
		}
		code := server.ServerFlags2(record.ResolutionAndFlags).DisplayMode()
		if srv.ProtocolVersion == nil && (srv.Source == "xwis" || srv.WestwoodProtocolVersion != nil) {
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
	seen := make(map[netip.AddrPort]struct{}, min(len(servers), noxWorldMaxServers))
	for _, srv := range servers {
		endpoint, err := noxWorldServerEndpoint(srv)
		if err != nil {
			continue
		}
		if _, ok := seen[endpoint]; ok {
			continue
		}
		seen[endpoint] = struct{}{}

		record := noxWorldServerRecord(srv)
		recordName := record.ServerName()
		name := recordName
		if name == "" {
			name = endpoint.String()
		}

		flags := record.Flags()
		modeLabel := localize(legacy.WOLGameModeStringID(flags))
		// GAME.EXE 004A017E compares the localized base mode before the stage is displayed.
		modeKey, _, _ := strings.Cut(modeLabel, "\x00")
		mode := modeLabel
		if flags.Has(noxflags.GameModeQuest) && (srv.FilterInfo != nil || srv.Quest != nil) {
			mode = fmt.Sprintf("%s %d", mode, record.QuestLevel())
		}

		pingValue := int64(record.Ping())
		ping := "--"
		if pingValue != 9999 {
			ping = strconv.FormatInt(pingValue, 10)
		}

		// GAME.EXE 0043BB14–0043BBE1 displays both access bits when set.
		access := server.ServerFlags(record.AccessFlags) & (server.ServerPrivate | server.ServerClosed)
		var status string
		switch access {
		case server.ServerPrivate:
			status = localize("Noxworld.wnd:private")
		case server.ServerClosed:
			status = localize("Noxworld.wnd:closed")
		case server.ServerPrivate | server.ServerClosed:
			status = localize("Noxworld.wnd:private") + "+" + localize("Noxworld.wnd:closed")
		default:
			if record.Players() < record.MaxPlayers() {
				status = localize("Open")
			} else {
				status = localize("Full")
			}
		}

		rows = append(rows, noxWorldServerRow{
			server:      srv,
			endpoint:    endpoint,
			name:        name,
			nameSortKey: legacycrt.ASCIINameKey_407B00(recordName),
			players:     fmt.Sprintf("%d/%d", record.Players(), record.MaxPlayers()),
			playerCount: record.CurrentPlayerCount,
			mode:        mode,
			modeSortKey: utf16.Encode([]rune(modeKey)),
			ping:        ping,
			pingValue:   pingValue,
			status:      status,
			statusValue: int(access),
		})
		if len(rows) == noxWorldMaxServers {
			break
		}
	}
	return rows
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
			order = strings.Compare(a.nameSortKey, b.nameSortKey)
		case 1:
			order = cmp.Compare(a.playerCount, b.playerCount)
		case 2:
			order = slices.Compare(a.modeSortKey, b.modeSortKey)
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

func newNoxWorldNativeState(win *gui.Window, online bool) *noxWorldNativeState {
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
		results:    make(chan noxWorldDiscoveryResult, 4),
		discover:   discover.ListServers,
		online:     online,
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
	st.bindGameListScrollbar(st.list)
	for _, col := range st.columns {
		if col == nil {
			return nil
		}
		st.bindGameListColumn_438480(col)
	}
	st.bindGameListControls_437F09()
	// The browser starts with an empty list and a shared zero-range slider.
	st.slider.DispatchWindowMessage(gui.AsWindowEvent(gui.EventSliderSetRange, 0, 0))
	st.list.SetInputProc(st.handleGameListInput_438EF0)
	st.bindServerInfoScrollControls_437F9F()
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
	st.filter = legacy.NewWOLFilter_489B80(win, st.online)

	// The native controller opens directly in the original list-mode view.
	st.info.Hide()
	st.showGameList_4383A0()
	if button := win.ChildByID(10004); button != nil {
		button.DrawData().StateFlags |= 0x4
	}
	if button := win.ChildByID(10005); button != nil {
		button.DrawData().StateFlags &^= 0x4
		if st.filter == nil {
			button.SetEnabled(false)
		}
	}
	if button := win.ChildByID(10002); button != nil {
		button.SetEnabled(noxWorldRegularHostEnabled(noxflags.GetGame()))
	}
	return st
}

func (st *noxWorldNativeState) bindGameListScrollbar(list *gui.Window) {
	list.DispatchWindowMessage(&WindowListSetScrollUpButton{Button: st.up})
	list.DispatchWindowMessage(&WindowListSetScrollDownButton{Button: st.down})
	list.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventListSetScrollbar, st.slider.C(), 0))
}

func (st *noxWorldNativeState) bindGameListColumn_438480(column *gui.Window) {
	column.SetInputProc(st.handleGameListInput_438EF0)
	column.DrawData().Window = st.list
	st.bindGameListScrollbar(column)
}

func (st *noxWorldNativeState) bindServerInfoScrollControls_437F9F() {
	gui.AttachScrollListBoxControls(st.infoList, st.infoUp, st.infoDown, st.infoSlider)
	gui.UseOriginalVerticalTrackClick_4B535B(st.infoSlider)
	st.infoList.SetMessageProc(st.serverInfoListMessage)
	gui.SetScrollListBoxTextMode(st.infoList)
	st.infoList.SetEnabled(true)
}

func (st *noxWorldNativeState) serverInfoListMessage(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st.scrollControlInputBlocked(ev.EventCode()) {
		return gui.RawEventResp(1)
	}
	return gui.ScrollListBoxProcPre(win, ev)
}

func (st *noxWorldNativeState) bindGameListControls_437F09() {
	st.list.SetMessageProc(st.gameListMessage_439050)
	st.slider.DrawData().Window = st.list
	gui.UseOriginalVerticalTrackClick_4B535B(st.slider)
	for _, arrow := range [2]*gui.Window{st.up, st.down} {
		arrow.DrawData().Window = st.list
		arrow.SetInputProc(st.gameListArrowInput)
	}
	if thumb := st.slider.LastChild(); thumb != nil {
		// 00437F3A writes the size. Slider motion later recomputes the bounds.
		thumb.SizeVal = image.Pt(16, 12)
		thumb.DrawData().SetImagePoint(image.Pt(0, -15))
	}
}

func (st *noxWorldNativeState) gameListMessage_439050(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	code := ev.EventCode()
	if st.scrollControlInputBlocked(code) {
		return gui.RawEventResp(1)
	}
	switch code {
	case gui.EventWindowFocus:
		return gui.RawEventResp(1)
	case gui.EventListDeleteItem, gui.EventListClear:
		st.dispatchGameListColumns(ev)
	case gui.EventListSetSelection, gui.EventListScrollToRow:
		row, _ := ev.EventArgsC()
		st.dispatchGameListColumns(gui.AsWindowEvent(code, row, 0))
	}
	switch ev := ev.(type) {
	case *WindowControlHeld:
		if ev.Control != nil && (ev.Control == win.ChildByID(10043) || ev.Control == win.ChildByID(10044)) {
			// 00439157 repeats into the columns with a zero mouse-position word.
			st.dispatchGameListColumns(&WindowControlHeld{Control: ev.Control})
		}
	case *WindowSliderChanged:
		return st.syncGameListScroll_4390A9(win, ev)
	case *WindowListSelection:
		if st.inputBlocked() {
			return gui.RawEventResp(1)
		}
		if ev.List != nil && ev.List.ID() >= 10038 && ev.List.ID() <= 10042 {
			if err := st.selectGameListRow_4392B4(uint32(ev.RowIndex), noxClient.GetMousePos); err != nil {
				st.setStatus(err.Error())
			}
		}
	}
	return gui.ScrollListBoxProcPre(win, ev)
}

func (st *noxWorldNativeState) dispatchGameListColumns(ev gui.WindowEvent) {
	for i := range st.columns {
		st.columns[i].DispatchWindowMessage(ev)
	}
}

func (st *noxWorldNativeState) gameListArrowInput(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	var shortClick bool
	if mouse, ok := ev.(*gui.WindowMouseState); ok {
		switch mouse.State {
		case input.NOX_MOUSE_LEFT_DOWN:
			st.heldGameListArrow = nil
		case input.NOX_MOUSE_LEFT_PRESSED:
			st.heldGameListArrow = win
		case input.NOX_MOUSE_LEFT_UP, input.NOX_MOUSE_LEFT_DRAG_END:
			shortClick = st.heldGameListArrow != win && !st.inputBlocked()
			st.heldGameListArrow = nil
		}
	}
	response := gui.HandleButtonInput_4A7F50(win, ev)
	if shortClick && gui.EventRespBool(response) {
		// A quick activation still moves the visible OpenNox columns once.
		position, _ := ev.EventArgsC()
		st.dispatchGameListColumns(&WindowControlActivated{Control: win, PackedMousePosition: position})
	}
	return response
}

func (st *noxWorldNativeState) inputBlocked() bool {
	return st.hostSelection != nil || st.anim != nil && st.anim.State() != gui.AnimInDone
}

func (st *noxWorldNativeState) scrollControlInputBlocked(code int) bool {
	return (code == gui.EventControlHeld || code == gui.EventControlActivated || code == gui.EventSliderChanged) && st.inputBlocked()
}

func (st *noxWorldNativeState) handleGameListInput_438EF0(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	code := ev.EventCode()
	if code != int(input.NOX_MOUSE_WHEEL_UP) && code != int(input.NOX_MOUSE_WHEEL_DOWN) {
		return gui.ScrollListBoxInput_4A28E0(win, ev, false)
	}
	if st.inputBlocked() || win == nil || win.WidgetData == nil {
		return nil
	}
	data := (*gui.ScrollListBoxData)(win.WidgetData)
	arrow := &data.ScrollUpButton
	if code == int(input.NOX_MOUSE_WHEEL_DOWN) {
		arrow = &data.ScrollDownButton
	}
	st.list.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventControlActivated, *arrow, 0))
	for i := range st.columns {
		st.columns[i].DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventControlActivated, *arrow, 0))
	}
	// GAME.EXE 438EF0 lets the event reach the master list after the column.
	return nil
}

func (st *noxWorldNativeState) setStatus(text string) {
	if st != nil && st.status != nil {
		st.status.DispatchWindowMessage(&gui.StaticTextSetText{Str: text})
	}
}

func (st *noxWorldNativeState) clearList() {
	if st != nil {
		st.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	}
}

func (st *noxWorldNativeState) clearSelection() {
	if st == nil {
		return
	}
	st.hideInfo()
	st.selected = -1
	st.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, uintptr(^uint32(0)), 0))
	if st.infoList != nil {
		st.infoList.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListClear, 0, 0))
	}
	noxWorldClearSelectedServer()
}

func (st *noxWorldNativeState) hideInfo() {
	st.info.Hide()
	st.info.StackPop()
}

func (st *noxWorldNativeState) dismissInfoOutside(mouse image.Point) {
	info := st.info
	if !legacy.LobbyServerInfoPointerOutside(info, mouse) {
		return
	}
	info.Hide()
	// GAME.EXE 00438D2A clears the selection while the hidden popup is still stacked.
	st.list.DispatchWindowMessage(gui.AsWindowEvent(gui.EventListSetSelection, uintptr(^uint32(0)), 0))
	st.selected = -1
	noxWorldClearSelectedServer()
	info.StackPop()
	st.root.Focus()
}

func (st *noxWorldNativeState) selectGameListRow_4392B4(index uint32, mousePos func() image.Point) error {
	st.dispatchGameListColumns(gui.AsWindowEvent(gui.EventListSetSelection, uintptr(index), 0))
	if uint64(index) >= uint64(len(st.rows)) {
		st.clearSelection()
		return errors.New("no server selected")
	}
	pos := mousePos()
	row := st.rows[index]
	if err := noxWorldSetSelectedServer(row.server); err != nil {
		st.clearSelection()
		return err
	}
	st.selected = int(index)
	if st.infoList != nil {
		display := noxWorldServerDetailText(row.server, noxWorldSelected, st.online)
		legacy.PopulateWOLServerDetails_4394D0(st.infoList, noxWorldSelected, display, noxWorldLocalizedString)
	}
	if st.info != nil {
		st.info.SetPos(legacy.WOLServerInfoPosition_439450(pos, true))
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

func noxWorldAddListLine(win *gui.Window, text string, measure func([]uint16) int) {
	if win == nil {
		return
	}
	cstr, free := alloc.CString16(text)
	defer free()
	if measure != nil {
		legacy.ClipWOLRowLabel_43BC10(alloc.String16Units(cstr), 100, measure)
	}
	win.DispatchWindowMessage(gui.AsWindowPointerEvent(gui.EventListAddText, unsafe.Pointer(cstr), 4))
}

func (st *noxWorldNativeState) renderRows() {
	if st == nil {
		return
	}
	st.clearList()
	st.appendListRows_43B98F()
}

func (st *noxWorldNativeState) sortGameList_43A4D4(buttonID int) {
	st.clearList()
	var selected netip.AddrPort
	if st.selected >= 0 && st.selected < len(st.rows) {
		selected = st.rows[st.selected].endpoint
	}
	noxWorldSortRows(st.rows, legacy.SelectWOLServerSortMode_4A0290(buttonID))
	if selected.IsValid() {
		// Sorting clears the list highlight, but the open popup still joins the original room.
		st.selected = slices.IndexFunc(st.rows, func(row noxWorldServerRow) bool {
			return row.endpoint == selected
		})
	}
	st.appendListRows_43B98F()
}

func (st *noxWorldNativeState) appendListRows_43B98F() {
	// 0043B98F adds a space to the master list before filling the five columns.
	spacer := &WindowListAddText{Text: " ", ColorIndex: 4}
	var nameWidth func([]uint16) int
	if names := st.columns[0]; names != nil {
		if render := names.GUI().Render(); render != nil {
			nameWidth = func(label []uint16) int {
				return render.GetStringSizeWrappedUTF16(nil, label, 0, noxrender.TextPlain).X
			}
		}
	}
	for _, row := range st.rows {
		st.list.DispatchWindowMessage(spacer)
		noxWorldAddListLine(st.columns[0], row.name, nameWidth)
		for i, text := range [...]string{row.players, row.mode, row.ping, row.status} {
			noxWorldAddListLine(st.columns[i+1], text, nil)
		}
	}
}

func (st *noxWorldNativeState) syncGameListScroll_4390A9(win *gui.Window, ev *WindowSliderChanged) gui.WindowEventResp {
	data := (*gui.ScrollListBoxData)(win.WidgetData)
	gui.ScrollListBoxProcPre(win, ev)
	row := gui.FirstVisibleListRow_4A4800(data)
	st.dispatchGameListColumns(gui.AsWindowEvent(gui.EventListScrollToRow, uintptr(row), 0))
	// The columns share the slider. The final master dispatch restores its range.
	return gui.ScrollListBoxProcPre(win, ev)
}

func (st *noxWorldNativeState) startSlideIn() {
	// GAME.EXE 437AD8 creates the same vertical slide for both Games and Network.
	st.anim = createMenuSlideAnimation_43C5B0(st.root, 0, 0, 0, -480, 0, 20, 0, -40)
	st.root.AddCleanup(st.freeAnimation)
	st.nextRefresh = legacy.PlatformTicks() + noxWorldRefreshDelay // GAME.EXE 438013
}

func (st *noxWorldNativeState) startSlideOut_438370(done func()) {
	// GAME.EXE 438370 starts the upward browser slide.
	st.closeRefreshDialog()
	st.hideInfo()
	st.anim.SetState(gui.AnimOut)
	gui.SetAnimGlobalState(gui.AnimOut)
	st.anim.SetDoneOut(done)
	legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSlideOut, 100)
}

func (st *noxWorldNativeState) suspendForPlayerSelection_43B460() {
	// GAME.EXE 43B460 slides the browser out alongside the player picker
	// and keeps the browser for a possible return.
	st.startSlideOut_438370(st.hideAfterPlayerSelectionSlide_43B490)
}

func (st *noxWorldNativeState) hideAfterPlayerSelectionSlide_43B490() {
	st.root.Hide()
	noxClient.Nox_client_setCursorType(gui.CursorSelect)
	if picker := gui.FindAnimForStateID(noxClient.GameGetStateCode()); picker != nil {
		gui.SetAnimGlobalState(picker.State())
	}
}

func (st *noxWorldNativeState) resumeSlideIn_43823C() {
	st.anim.SetDoneOut(nil)
	st.anim.SetState(gui.AnimIn)
	gui.SetAnimGlobalState(gui.AnimIn)
	legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundShellSlideIn, 100)
}

func (st *noxWorldNativeState) resumeAfterPlayerSelection() {
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	noxServer.setQuestModeSelection_4D6F60(0)
	legacy.SetQuestJoinSelection_4D6F80(0)
	st.resumeSlideIn_43823C()
	hasSelectedRoom := st.selected >= 0 && st.selected < len(st.rows) &&
		noxWorldSelected != nil && legacy.SelectedLobbyPort_43B320() != 0
	if hasSelectedRoom {
		// The original shows the retained details at 00438280 without stacking them again.
		if st.info.ShowModal() != 0 {
			st.info.Show()
		}
	} else {
		st.clearSelection()
	}
	noxServer.SetMainLoopCallback_43DE40(noxWorldPoll)
	setMainMenuLoadingTextHidden_4A24C0(true)
	setOptionsBackEnabled_4A1BE0(0)
	gui.FocusMainBg()
}

func (st *noxWorldNativeState) cancelSoloQuest_4382D8() {
	legacy.SetLobbyJoinPending_69B558(0)
	noxClient.GameAddStateCode(client.StateServerList)
	setMainMenuLoadingTextHidden_4A24C0(true)
	setOptionsBackEnabled_4A1BE0(0)
	st.resumeSlideIn_43823C()
	st.root.Show()
	st.info.Show()
	// GAME.EXE activates Back twice before the next animation tick.
	for range 2 {
		handleNoxWorldBrowserMessage_439E70(&WindowControlActivated{Control: st.root.ChildByID(10010)})
	}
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
	st.refreshStartedAt = legacy.PlatformTicks()
	st.nextRefresh = st.refreshStartedAt + noxWorldRefreshInterval // GAME.EXE 437997
	if st.cancel != nil {
		st.cancel()
	}
	st.generation++
	generation := st.generation
	ctx, cancel := context.WithCancel(context.Background())
	st.cancel = cancel
	st.clearList()
	st.clearSelection()
	st.rows = nil
	if st.online {
		// GAME.EXE 0041E101 opens the Internet progress dialog without a browser owner.
		title := noxWorldLocalizedString("Wolchat.c:PleaseWait")
		body := noxWorldLocalizedString("LoadingGames")
		NewDialogWindow(nil, title, body, gui.DialogDisconnectButton|gui.DialogCloseOnResponse, nil, nil)
		restoreModalDialog_44A4B0()
	} else {
		winNewDialogID(st.root, "Wolchat.c:PleaseWait", noxWorldStringsFile)
	}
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
	// The GAME.EXE deadline check at 00438A01 is strict.
	return st.nextRefresh != 0 && now > st.nextRefresh && st.cancel == nil && !st.refreshDeferred && st.discoveryViewReady()
}

func (st *noxWorldNativeState) discoveryViewReady() bool {
	// GAME.EXE 00438977 checks the visible view, pending selections and host record.
	return !st.root.GetFlags().IsHidden() && st.list != nil && !st.list.GetFlags().IsHidden() &&
		(st.info == nil || st.info.GetFlags().IsHidden()) &&
		legacy.LobbyHostSelectionActive_69B55C() == 0 && legacy.LobbyJoinPending_69B558() == 0 && legacy.WOLServerRecordReady_43AF30() == 0
}

func (st *noxWorldNativeState) closeRefreshDialog() {
	owner := st.root
	if st.online {
		owner = nil
	}
	if st.refreshDialog != nil && st.refreshDialog == activeModalDialog_69F0A4 && modalDialogOwner_69F0A8 == owner {
		dismissActiveDialog_44A400()
	}
	st.refreshDialog = nil
	st.refreshDrawPending = false
}

func (st *noxWorldNativeState) disconnectRefresh_449D99() {
	dialog := st.refreshDialog
	changeWOLState_41E300(9)
	if st.cancel != nil {
		st.cancel()
		st.cancel = nil
	}
	// Keep the modal active while the login return starts the browser's slide out.
	st.refreshDialog = nil
	st.refreshDrawPending = false
	noxClient.returnToWestwoodLogin_43C260()
	if activeModalDialog_69F0A4 == dialog {
		clearModalDialogFlags_44A200(gui.DialogDisconnectButton)
		dismissActiveDialog_44A400()
	}
	closeWestwoodLobby()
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
	// GAME.EXE 00438A12 publishes LAN results after more than one second.
	const responseMillis = uint64(discover.LANResponseWindow / time.Millisecond)
	if st.cancel != nil && !st.online && (!st.discoveryViewReady() || legacy.PlatformTicks()-st.refreshStartedAt <= responseMillis) {
		return
	}
	for {
		select {
		case result := <-st.results:
			if result.generation == st.generation {
				st.applyDiscoveryResult(result)
			}
		default:
			if st.autoRefreshDue(legacy.PlatformTicks()) {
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
	var ownChannel string
	if st.online {
		// GAME.EXE 0043ACC0 ignores late lists without dismissing the current dialog.
		if len(st.rows) != 0 || legacy.LobbyJoinPending_69B558() != 0 {
			return
		}
		if lobby := winWestwoodLobby; lobby != nil && lobby.profile.Name != "" {
			ownChannel = lobby.profile.Name + "'s_game"
		}
	} else {
		st.closeRefreshDialog()
	}
	if result.err != nil && !isCtxTimeout(result.err) {
		noxlog.WithSystem(noxClient.Log, "discover").Warn("server refresh failed", "err", result.err)
	}
	servers := slices.DeleteFunc(result.servers, func(srv discover.Server) bool {
		// The relay includes the IRC prefix. WOL compares the bare channel byte for byte.
		if ownChannel != "" && strings.TrimPrefix(srv.WestwoodChannel, "#") == ownChannel {
			return true
		}
		return !noxWorldServerPassesFilter(srv, st.online)
	})
	st.rows = noxWorldServerRows(servers, noxWorldLocalizedString)
	noxWorldSortRows(st.rows, int(*legacy.WOLServerSortMode_5AFB30()))
	if st.online {
		// 0043AE94 publishes Internet results before dismissing their progress dialog.
		st.appendListRows_43B98F()
		st.closeRefreshDialog()
	} else {
		st.renderRows()
	}
	if st.list != nil && !st.list.GetFlags().IsHidden() {
		st.setStatus(noxWorldLocalizedString("ListJoinServer"))
	}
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
			legacy.DestroyWOLFilter_489FB0()
		}
		if noxWorldNative.info != nil {
			noxWorldNative.info.Destroy()
		}
	}
	noxWorldNative = nil
	noxServer.SetMainLoopCallback_43DE40(nil)
}

func destroyServerBrowserWindow_69B518() {
	browser := legacy.LobbyBrowserWindow_69B518()
	legacy.BindLobbyBrowser_69B518(nil, nil)
	browser.Destroy()
}

func showNoxWorldPlayerSelection(quest bool) error {
	var hasPlayer bool
	if quest {
		hasPlayer = legacy.CountQuestCharacterFiles_4DC7D0() != 0
	} else {
		hasPlayer = legacy.CountMultiplayerCharacterFiles_4DC630() != 0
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
	st.suspendForPlayerSelection_43B460()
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
		return st.slideToPlayerSelection(plan.quest)
	}
	st.hostSelection = func() error {
		return st.slideToPlayerSelection(plan.quest)
	}
	st.hostCursorPending = true
	return nil
}

func (st *noxWorldNativeState) beginNoxWorldJoin(srv discover.Server) error {
	// GAME.EXE 00439FC6 ignores Join while an attempt is pending.
	if legacy.LobbyJoinPending_69B558() != 0 {
		return nil
	}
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
	const modeMask = noxflags.GameModeMask | noxflags.GameModeCoop
	noxflags.UnsetGame(noxflags.GameHost | modeMask)
	// GAME.EXE 00439FD3 reads the selected record's Quest bit via 0043B340.
	mode := legacy.SelectedLobbyServerMode_43B340() & modeMask
	noxflags.SetGame(mode)
	quest := mode.Has(noxflags.GameModeQuest)
	if quest {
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

	if err := st.slideToPlayerSelection(quest); err != nil {
		return err
	}
	startNoxWorldJoin()
	return nil
}

// noxGameShowGameSelNative owns the Nox World window through native pointers.
// The original controller stores most child windows in 32-bit integer globals,
// which truncates their addresses on 64-bit hosts before the first frame.
func showServerBrowser_4379F0() int {
	// GAME.EXE 4379F0 handles request 2 by exiting Solo Quest setup.
	if legacy.SoloQuestMenuRequest_4D6FA0() == 2 {
		noxServer.setQuestModeSelection_4D6F60(0)
		legacy.SetQuestJoinSelection_4D6F80(0)
		if st := noxWorldNative; st != nil && st.anim != nil && legacy.LobbyBrowserWindow_69B518() == st.root {
			st.cancelSoloQuest_4382D8()
		} else {
			closeNoxWorldToPreviousMenu()
		}
		return 1
	}

	noxClient.westwoodJoin.leave()
	legacy.ResetLobbyJoin()
	if browser := legacy.LobbyBrowserWindow_69B518(); browser != nil {
		browser.ShowModal()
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
	legacy.BindLobbyBrowser_69B518(win, nil)
	win.SetInputProc(noxWorldBrowserInput_439D00)
	if win.ShowModal() != 0 {
		destroyServerBrowserWindow_69B518()
		return 0
	}
	noxWorldNative = newNoxWorldNativeState(win, noxServer.Announce)
	if noxWorldNative == nil {
		noxClient.Log.Error("cannot initialize native Nox World controls")
		destroyServerBrowserWindow_69B518()
		return 0
	}
	st := noxWorldNative
	legacy.BindLobbyBrowser_69B518(win, st.info)
	win.AddCleanup(func() {
		if noxWorldNative == st {
			closeNoxWorldNativeState()
		}
	})
	if !st.online {
		st.discover = discover.ListLANServers
	} else if lobby := winWestwoodLobby; lobby != nil && lobby.client != nil {
		listRooms := lobby.client.ListRooms
		if lobby.gameServices.HasGameres() {
			st.westwood = lobby.client
		}
		st.discover = func(ctx context.Context, log *slog.Logger) ([]discover.Server, error) {
			return discover.ListWestwoodServers(ctx, log, listRooms)
		}
	}
	noxWorldClearSelectedServer()
	legacy.SetLobbyHostSelectionActive_69B55C(0)
	legacy.SetWOLServerRecordReady_69B560(0)
	if err := openLobbyDiscoverySocket_554B40(0); err != nil {
		noxClient.Log.Error("cannot create Nox World socket", "err", err)
		closeNoxWorldNativeState()
		destroyServerBrowserWindow_69B518()
		return 0
	}
	videoSetMaxSize(defaultVideoMaxSize()) // GAME.EXE 00438060 resets the cap on opening the browser.

	noxClient.GameAddStateCode(client.StateServerList)
	setMainMenuLoadingTextHidden_4A24C0(true)
	setOptionsBackEnabled_4A1BE0(0)
	gui.FocusMainBg()
	st.startSlideIn()
	noxClient.Nox_client_setCursorType(gui.CursorSelect)
	legacy.ShowPendingWOLDisconnectNotice_43806B()
	noxServer.SetMainLoopCallback_43DE40(noxWorldPoll)
	restoreModalDialog_44A4B0()
	// GAME.EXE 4379F0 handles request 1 by entering create mode, setting
	// Quest mode, and clicking map region (408, 239). The native host path
	// performs those same steps and chooses the Quest character picker.
	if legacy.SoloQuestMenuRequest_4D6FA0() == 1 {
		gui.SetAnimGlobalState(gui.AnimInDone)
		legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100) // GAME.EXE 00438205 activates Host Game.
		if err := noxWorldNative.beginHost(true, false); err != nil {
			noxClient.Log.Error("cannot enter Solo Quest character selection", "err", err)
			return 0
		}
	}
	return 1
}

func noxWorldBrowserInput_439D00(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st := noxWorldNative; st != nil && st.inputBlocked() {
		return gui.RawEventResp(1)
	}
	key, ok := ev.(gui.WindowKeyPress)
	if !ok {
		return nil
	}
	switch key.Key {
	case keybind.KeyEsc:
		_, transition := key.EventArgsC()
		if uint32(transition) == gui.KeyPressWord && !hasModalDialog_44A4A0() {
			backFromServerBrowser_4373A0()
		}
		return gui.RawEventResp(1)
	case keybind.KeySpace:
		win.DispatchInputEvent(&gui.WindowMouseState{State: input.NOX_MOUSE_LEFT_DOWN, Pos: noxClient.GetMousePos()})
	}
	return nil
}

func noxWorldWindowProc(win *gui.Window, ev gui.WindowEvent) gui.WindowEventResp {
	if st := noxWorldNative; st != nil && st.inputBlocked() && !isNoxWorldDialogChoice(win, ev) {
		return gui.RawEventResp(1)
	}
	return handleNoxWorldBrowserMessage_439E70(ev)
}

func handleNoxWorldBrowserMessage_439E70(ev gui.WindowEvent) gui.WindowEventResp {
	switch ev := ev.(type) {
	case gui.WindowFocus:
		return gui.RawEventResp(1)
	case *WindowControlActivated:
		if ev.Control == nil {
			return nil
		}
		id := ev.Control.ID()
		switch id {
		case 10035, 10036, 10043, 10044:
			return nil
		}
		// GAME.EXE 00439EE7 plays the button sound before dispatching the action.
		legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundButtonPress, 100)
		switch id {
		case guiDialogOKID:
			noxWorldJoinDialogOK()
		case guiDialogCancelID:
			noxWorldJoinDialogCancel()
		case 10001: // Join selected game
			if noxWorldNative != nil {
				if err := noxWorldNative.joinSelected(); err != nil {
					noxClient.Log.Warn("cannot join selected server", "err", err)
					noxWorldNative.setStatus(err.Error())
				}
			}
		case 10002: // Host Game
			if noxWorldNative != nil {
				if err := noxWorldNative.host(false); err != nil {
					noxClient.Log.Warn("cannot host regular game", "err", err)
					noxWorldNative.setStatus(err.Error())
				}
			}
		case 10003: // Host Quest
			if noxWorldNative != nil {
				if err := noxWorldNative.host(true); err != nil {
					noxClient.Log.Warn("cannot host quest game", "err", err)
					noxWorldNative.setStatus(err.Error())
				}
			}
		case 10004: // List
			if st := noxWorldNative; st != nil {
				legacy.SetLobbyHostSelectionActive_69B55C(0)
				st.showGameList_4383A0()
				st.startRefresh()
			}
		case 10005: // Filters
			if st := noxWorldNative; st != nil {
				st.showGameFilters_43A2FB()
			}
		case 10010: // Back
			backFromServerBrowser_4373A0()
		case 10006: // Refresh
			if noxWorldNative != nil {
				legacy.SetLobbyHostSelectionActive_69B55C(0)
				noxWorldNative.startRefresh()
			}
		case 10047, 10048, 10049, 10050, 10051:
			if noxWorldNative != nil {
				noxWorldNative.sortGameList_43A4D4(int(id))
			}
		}
	}
	return nil
}

func closeNoxWorldToPreviousMenu() {
	st := noxWorldNative
	if st != nil {
		switch st.anim.State() {
		case gui.AnimIn, gui.AnimOut:
			return
		case gui.AnimInDone:
			st.backFromList_4373A0()
			return
		}
	}
	closeNoxWorldMenu()
	if noxClient.GameGetStateCode() == westwoodLobbyState {
		if noxClient.GameStateSwitch() {
			return
		}
		closeWestwoodLobby()
		noxClient.GamePopState()
	}
	if noxClient.GameGetStateCode() == westwoodOnlineState {
		if noxClient.GameStateSwitch() {
			return
		}
		noxClient.GamePopState()
	}
	if noxClient.GameGetStateCode() == connectionState4AA270 {
		canceledWithoutBrowser := st == nil && legacy.SoloQuestMenuRequest_4D6FA0() == 2
		if !canceledWithoutBrowser && noxClient.GameStateSwitch() {
			return
		}
		noxClient.GamePopState()
	}
	showMainMenuLegacy_4A1C00()
}

func closeNoxWorldMenu() {
	noxClient.westwoodJoin.leave()
	closeNoxWorldNativeState()
	legacy.ResetLobbyJoin()
	destroyServerBrowserWindow_69B518()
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
		handleLobbyDiscoveryResult_4375F0(log, result)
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
	noxClient.SetClientIdleDrawCallback_43DE20(clientWaitForLobbyResults)
	return nil
}

func stopLobbyDiscovery_554D10() int {
	if lobbyBroadcast != nil {
		_ = lobbyBroadcast.Close()
		lobbyBroadcast = nil
		noxClient.SetClientIdleDrawCallback_43DE20(nil)
	}
	return 0
}

func handleLobbyDiscoveryResult_4375F0(log *slog.Logger, result discover.Server) {
	log.Info("server response", "addr", result.Address, "port", result.Port, "name", result.Name)
	if legacy.LobbyServerResultCount_69B584() >= noxWorldMaxServers || legacy.LobbyJoinPending_69B558() != 0 || lobbyDiscoveryComplete_69B568 != 0 {
		log.Warn("ignoring server: don't need more results", "addr", result.Address)
		return
	}
	endpoint, err := noxWorldServerEndpoint(result)
	if err != nil {
		log.Warn("ignoring server: invalid endpoint", "err", err)
		return
	}
	addr := endpoint.Addr().String()
	if !legacy.IsNewLobbyServerEndpoint_4A0410(addr, int(endpoint.Port())) {
		log.Warn("ignoring server: duplicate?", "addr", endpoint)
		return
	}
	record := noxWorldServerRecord(result)
	region := legacy.LobbySelectedRegion_59C574()
	if region != -1 && legacy.LobbyMapRegionAt_437860(int(record.MapX), int(record.MapY)) != region {
		return
	}
	if legacy.EvaluateLobbyFilter_4899C0(&record) == 0 {
		return
	}
	record.SetAddr(addr)
	record.ResultIndex = uint32(legacy.LobbyServerResultCount_69B584())
	record.SetPort(endpoint.Port())
	legacy.Nox_wol_servers_addResult_4A0030(&record)
	legacy.Inc_nox_wol_server_result_cnt_815088()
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
			name := data[72:]
			name = name[:alloc.StrLenS(name)]
			noxlog.WithSystem(noxClient.Log, "discover").Debug("ignoring server response",
				"addr", addr.Addr().String(), "port", int(addr.Port()), "name", string(name))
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
		OnConnectErr: func(errcode noxnet.ConnectError) {
			// GAME.EXE 00554EFE forwards every server error during a join.
			if joinPending() {
				setLobbyJoinError_43AFA0(errcode)
			}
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
	// Both the browser Back button and the shared MainBG Escape key arrive here.
	if noxWorldNative != nil {
		noxWorldNative.backFromList_4373A0()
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

func (st *noxWorldNativeState) backFromList_4373A0() {
	if st.info != nil && !st.info.GetFlags().IsHidden() {
		st.info.Hide()
		legacy.SetLobbyServerInfoOpen_69B564(0)
		st.info.StackPop()
		st.root.Focus()
	}
	if legacy.LobbyHostSelectionActive_69B55C() == 1 {
		legacy.SetLobbyHostSelectionActive_69B55C(0)
		noxClient.SetMouseBounds(image.Rect(0, 0, nox_win_width-1, nox_win_height-1))
		st.setStatus(noxWorldLocalizedString("ChooseArea"))
	} else if phase := st.anim.State(); phase == gui.AnimIn || phase == gui.AnimInDone {
		st.startSlideOut_438370(closeNoxWorldToPreviousMenu)
		if noxClient.GameGetStateCode() == client.StateServerList {
			noxClient.GamePopState()
		}
		legacy.ClearLobbyMapGeometry_49FF20()
		if st.online {
			changeWOLState_41E300(westwoodPhaseChat)
		}
	}
	legacy.Nox_xxx_clientPlaySoundSpecial_452D80(sound.SoundPermanentFizzle, 100)
}
