package legacy

import (
	"encoding/json"
	"image"
	"os"
	"testing"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

type statusIconTestRenderer struct {
	Render2
	bag   noxrender.RenderSprites
	draws []image.Point
}

func (r *statusIconTestRenderer) GetBag() *noxrender.RenderSprites { return &r.bag }
func (r *statusIconTestRenderer) DrawImageAt(_ *noxrender.Image, pos image.Point) {
	r.draws = append(r.draws, pos)
}

func TestStatusIconsAndVoteReports(t *testing.T) {
	type iconCase struct {
		Name          string
		Width, Height int32
		Flags         gui.StatusFlags
		Pos, Offset   [2]int
		Draw          [2]int
	}
	type reportCase struct {
		Exists, Hidden bool
		Value          byte
		Mode           uint32
		Consumed       int
	}
	cases := struct {
		Icons   []iconCase
		Reports []reportCase
	}{
		Icons: []iconCase{
			{Name: "ChatIcon", Width: 640, Height: 480, Flags: 0x88, Pos: [2]int{590, 190}, Draw: [2]int{590, 190}},
			{Name: "ObserverIcon", Width: 801, Height: 601, Flags: 0x88, Pos: [2]int{751, 200}, Offset: [2]int{13, -17}, Draw: [2]int{764, 183}},
			{Name: "VoteInProgress", Width: 1024, Height: 769, Flags: 0x98, Pos: [2]int{974, 284}, Offset: [2]int{-20, 9}, Draw: [2]int{954, 293}},
		},
		Reports: []reportCase{
			{Exists: true, Hidden: true, Consumed: 3},
			{Exists: true, Value: 1, Mode: 1, Consumed: 3},
			{Exists: true, Hidden: true, Value: 2, Mode: 2, Consumed: 3},
			{Value: 1, Mode: 1, Consumed: 3},
		},
	}
	if path := os.Getenv("NOX_STATUS_ICON_ORACLE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &cases); err != nil {
			t.Fatal(err)
		}
	}
	world := server.NewHigh(nil, nil, strman.New())
	windows := gui.NewHigh(nil)
	render := new(statusIconTestRenderer)
	oldClient, oldServer, oldLoad := GetClient, GetServer, Nox_xxx_gLoadImg
	oldDisplay, oldLocal := *clientDisplayStorageNative, LocalClientPlayer_853BB0()
	mode := memmap.PtrUint32(0x5D4594, voteIndicatorModeOffset_6F8A8C)
	oldMode, oldReset, oldPrevious := *mode, legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC
	oldChat, oldObserver, oldVote := chatStatusIcon, observerStatusIcon_6F7C84, voteIndicatorWindow_716E94
	t.Cleanup(func() {
		windows.DestroyAll()
		SetLocalClientPlayer_853BB0(oldLocal)
		world.Close()
		GetClient, GetServer, Nox_xxx_gLoadImg = oldClient, oldServer, oldLoad
		*clientDisplayStorageNative = oldDisplay
		*mode, legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = oldMode, oldReset, oldPrevious
		chatStatusIcon, observerStatusIcon_6F7C84, voteIndicatorWindow_716E94 = oldChat, oldObserver, oldVote
	})
	GetClient = func() Client {
		return clientMeterWindowTestClient{front: &client.Client{GUI: windows, Server: world}, render: render}
	}
	var moveOnLookup bool
	GetServer = func() Server {
		if moveOnLookup {
			observerStatusIcon_6F7C84.SetPos(observerStatusIcon_6F7C84.Offs().Add(image.Pt(9, 7)))
			moveOnLookup = false
		}
		return &clientStringsTestServer{game: world}
	}
	var loaded string
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		loaded = name
		return nil
	}
	SetLocalClientPlayer_853BB0(world.Players.ByIndRaw(0))
	for _, tc := range cases.Icons {
		clientDisplayStorageNative.width, clientDisplayStorageNative.height = tc.Width, tc.Height
		var slot **gui.Window
		var initialized int
		switch tc.Name {
		case "ChatIcon":
			initialized, slot = Nox_xxx_guiChatIconLoad_445650(), &chatStatusIcon
		case "ObserverIcon":
			initialized, slot = LoadObserverStatusIcon_48C980(), &observerStatusIcon_6F7C84
		case "VoteInProgress":
			initialized, slot = InitVoteIndicator_4C3390(), &voteIndicatorWindow_716E94
		default:
			t.Fatalf("unknown icon %q", tc.Name)
		}
		win := *slot
		if initialized != 1 || win == nil || loaded != tc.Name {
			t.Fatalf("%s initialized=%d window=%p loaded=%q", tc.Name, initialized, win, loaded)
		}
		if win.Offs() != image.Pt(tc.Pos[0], tc.Pos[1]) || win.Size() != image.Pt(50, 50) || win.GetFlags() != tc.Flags {
			t.Fatalf("%s origin=%v size=%v flags=%x, want %v 50×50 %x", tc.Name, win.Offs(), win.Size(), win.GetFlags(), tc.Pos, tc.Flags)
		}
		win.DrawData().SetImagePoint(image.Pt(tc.Offset[0], tc.Offset[1]))
		moveOnLookup = tc.Name == "ObserverIcon"
		render.draws = render.draws[:0]
		win.Draw()
		if len(render.draws) != 1 || render.draws[0] != image.Pt(tc.Draw[0], tc.Draw[1]) || moveOnLookup {
			t.Fatalf("%s draw=%v lookup pending=%t, want %v and a completed lookup", tc.Name, render.draws, moveOnLookup, tc.Draw)
		}
		win.Destroy()
		windows.FreeDestroyed()
		if *slot != nil {
			t.Fatalf("%s retained the destroyed window", tc.Name)
		}
	}
	if observerStatusIconIsVisible_48CA90() || destroyObserverStatusIcon_48CAB0() != -2 {
		t.Fatal("absent observer icon reported as visible or destroyed")
	}
	LoadObserverStatusIcon_48C980()
	observer := observerStatusIcon_6F7C84
	for flags := range 256 {
		observer.Flags = gui.StatusFlags(flags)
		if observerStatusIconIsVisible_48CA90() != (flags&0x10 == 0) {
			t.Fatalf("observer visibility for flags %#x", flags)
		}
	}
	observer.Flags = gui.StatusEnabled | gui.StatusImage
	if destroyObserverStatusIcon_48CAB0() != 0 || observerStatusIcon_6F7C84 != nil || destroyObserverStatusIcon_48CAB0() != -2 {
		t.Fatal("observer icon deletion did not release its slot immediately")
	}
	windows.FreeDestroyed()
	InitVoteIndicator_4C3390()
	indicator := voteIndicatorWindow_716E94
	checkMode := func(value int32) {
		t.Helper()
		applyVoteIndicatorMode_48D4B0(value)
		if readVoteIndicatorMode_48D4E0() != value || indicator.GetFlags().IsHidden() != (value != 1) {
			t.Fatalf("indicator lost mode or visibility for %d", value)
		}
	}
	for value := range 256 {
		checkMode(int32(value))
	}
	for _, value := range []int32{-1, -1 << 31, 0x10001} {
		checkMode(value)
	}
	for _, tc := range cases.Reports {
		indicator.Show()
		voteIndicatorWindow_716E94 = nil
		if tc.Exists {
			voteIndicatorWindow_716E94 = indicator
		}
		legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC = 6, 7
		packet := server.EncodeVoteIndicatorPacket_507190(tc.Value)
		consumed, handled := clientControlPacket(server.HostPlayerIndex, netmsg.MSG_VOTE, packet[:])
		if consumed != tc.Consumed || !handled || *mode != tc.Mode || indicator.GetFlags().IsHidden() != tc.Hidden ||
			legacyWords.questResetVoteSelected_6F8AA8 != 6 || legacyWords.previousQuestResetVote_6F8AAC != 7 {
			t.Fatalf("vote report %+v: consumed=%d handled=%t mode=%d hidden=%t reset=%d/%d", tc, consumed, handled, *mode,
				indicator.GetFlags().IsHidden(), legacyWords.questResetVoteSelected_6F8AA8, legacyWords.previousQuestResetVote_6F8AAC)
		}
	}
	modeBeforeReset := *mode
	packet := []byte{byte(netmsg.MSG_VOTE), server.VotePacketClearQuestReset}
	if consumed, handled := clientControlPacket(server.HostPlayerIndex, netmsg.MSG_VOTE, packet); !handled || consumed != len(packet) ||
		*mode != modeBeforeReset || legacyWords.questResetVoteSelected_6F8AA8 != 0 || legacyWords.previousQuestResetVote_6F8AAC != 0 {
		t.Fatal("clear-reset report did not reset both choices independently of HUD mode")
	}
	t.Logf("checked %d HUD icon cases and %d vote reports", len(cases.Icons), len(cases.Reports)+1)
}
