package legacy

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
	"github.com/opennox/opennox/v1/server"
)

type rankLocalizationTestClient struct {
	clientMeterWindowTestClient
	catalog *strman.StringManager
}

func (c rankLocalizationTestClient) Strings() *strman.StringManager { return c.catalog }

func TestClientRankLocalizationAgainstGAMEEXE(t *testing.T) {
	type labelLayout struct {
		Bounds [4]int
		Text   string
	}
	type originalCase struct {
		Name, Catalog, Label               string
		Seed, NextRNG, Page, Padding, Kind int
		Mode, View, Stage                  uint32
		Number, Result                     int32
		Internet, Replace, Show, Host      bool
		NoDraw, Team, Mutate               bool
		OriginalNeighborChanged            bool
		Color                              byte
		Widths                             [rankColumnCount]int32
		Classes                            [3]string
		Modes                              []uint32
		Measure                            []string
		Labels                             []labelLayout
		Lists                              [][4]int
		Text                               []localizedScreenText
	}
	catalogs, cases := loadOriginalScreenCatalogs[originalCase](t, "client_rank_localization_original.json", 39)
	world := useLocalizedVariantTestCatalog(t, strman.New())
	worldServer := GetServer
	handles.InitHigh()
	t.Cleanup(handles.Release)
	render := newHUDTextTestRender(t)
	render.fontHeight = 11
	oldWindows, oldRoot, oldClassNames := clientRankWindows, rankRootWindow_6DE794, clientRankClassNames_6DD02C
	oldMode, oldRefresh, oldBeforeEnd := activeRankView_6DE7DC, rankRefreshPending_5AA900, rankViewBeforeRoundEnd_5AA904
	oldInternet, oldPlayer := InternetGameFlag_85B7B0(), ClientPlayerNetCode()
	oldFlags, oldEngine := noxflags.GetGame(), noxflags.GetEngine()
	oldClient, oldTicks := GetClient, PlatformTicks
	width, oldWidth := &clientDisplayStorageNative.width, clientDisplayStorageNative.width
	stage := memmap.PtrUint32(rankStateBase, questBriefingStageOffset_69F968)
	limit := &(*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(0)).ScoreLimit
	timer := memmap.PtrUint32(0x587000, MatchTimerEnabledOffset_588234)
	deadline := memmap.PtrUint32(rankStateBase, MatchTimerDeadlineMillisOffset_5D5320)
	oldStage, oldLimit, oldTimer, oldDeadline := *stage, *limit, *timer, *deadline
	rankData := memmap.Slice(rankStateBase, rankLessonLimitTextOffset_6DCFD8)[:0x1818]
	oldData := bytes.Clone(rankData)
	// A normal game loads these immutable bytes and relocates the class keys
	// at startup. Set up only the rank table so other legacy state is isolated.
	const dataBase, rankDataStart, rankDataEnd = 0x587000, 0x5AA8B0 - 0x587000, 0x5AB110 - 0x587000
	stock, err := os.ReadFile("../common/memmap/nox/blobdata/blob_587000.dat")
	if err != nil {
		t.Fatal(err)
	}
	literals := memmap.Slice(dataBase, rankDataStart)[:rankDataEnd-rankDataStart]
	oldLiterals := bytes.Clone(literals)
	copy(literals, stock[rankDataStart:rankDataEnd])
	t.Cleanup(func() { copy(literals, oldLiterals) })
	for class := range clientRankClassNames_6DD02C {
		offset := uintptr(rankClassNameKeysOffset_5AA90C + 4*class)
		slot := memmap.PtrPtr(dataBase, offset)
		old := *slot
		t.Cleanup(func() { *slot = old })
		key := binary.LittleEndian.Uint32(stock[offset:])
		*slot = memmap.Ptr(uintptr(key))
	}
	t.Cleanup(func() {
		copy(rankData, oldData)
		clientRankWindows, rankRootWindow_6DE794, clientRankClassNames_6DD02C = oldWindows, oldRoot, oldClassNames
		activeRankView_6DE7DC, rankRefreshPending_5AA900, rankViewBeforeRoundEnd_5AA904 = oldMode, oldRefresh, oldBeforeEnd
		SetInternetGameFlag_85B7B0(int(oldInternet))
		ClientSetPlayerNetCode(oldPlayer)
		noxflags.ResetGame()
		noxflags.SetGame(oldFlags)
		noxflags.ResetEngine()
		noxflags.SetEngine(oldEngine)
		GetClient, PlatformTicks = oldClient, oldTicks
		*width, *stage, *limit, *timer, *deadline = oldWidth, oldStage, oldLimit, oldTimer, oldDeadline
	})
	*width = 672
	other := world.Rand.Other.Index()
	originalOverwrites := 0
	for index, tc := range cases {
		if tc.OriginalNeighborChanged {
			originalOverwrites++
		}
		t.Run(fmt.Sprintf("%s/%s/%d", tc.Name, tc.Catalog, index), func(t *testing.T) {
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.Rand.Logic.Reset(tc.Seed)
			GetServer = worldServer
			noxflags.ResetGame()
			noxflags.SetGame(noxflags.GameFlag(tc.Mode))
			noxflags.ResetEngine()
			activeRankView_6DE7DC = tc.Mode
			clear(clientRankWindows[:])
			render.events = nil
			windows := gui.NewHigh(nil)
			t.Cleanup(windows.DestroyAll)
			front := rankLocalizationTestClient{clientMeterWindowTestClient{
				front: &client.Client{GUI: windows, Server: world}, render: render,
			}, world.Strings()}
			GetClient = func() Client { return front }
			var got []localizedScreenText
			textWindow := func(offset, id int, flags gui.StatusFlags) *gui.Window {
				win := windows.NewWindowRaw(nil, flags, 0, 0, 1, 1, func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
					switch event.EventCode() {
					case gui.EventStaticTextSetText, gui.EventListAddText:
						address, color := event.EventArgsC()
						text := alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(address)))
						got = append(got, localizedScreenText{ID: id, Color: color, Text: text})
						if i := len(got) - 3; i >= 0 && i < len(tc.Modes) {
							activeRankView_6DE7DC = tc.Modes[i]
						}
						return gui.RawEventResp(42)
					}
					return nil
				})
				clientRankStoreWindow(offset, win)
				return win
			}
			var result int32
			switch tc.Name {
			case "layout":
				internet := 0
				if tc.Internet {
					internet = 1
				}
				SetInternetGameFlag_85B7B0(internet)
				if root := createRankWindow_46E870(); root == nil {
					t.Fatal("rank window creation failed")
				}
				var measured []string
				for _, event := range render.events {
					if event.Kind == "measure" {
						measured = append(measured, event.Text)
					}
				}
				if widths := *memmap.PtrT[[rankColumnCount]int32](rankStateBase, rankColumnWidthsOffset_6DD018); widths != tc.Widths || !slices.Equal(measured, tc.Measure) {
					t.Errorf("widths %v, measured %q, want %v %q", widths, measured, tc.Widths, tc.Measure)
				}
				for i, want := range tc.Classes {
					if name := alloc.GoString16(clientRankClassName(uint32(i))); name != want {
						t.Errorf("class %d name = %q, want %q", i, name, want)
					}
				}
				bounds := func(win *gui.Window) [4]int {
					pos := win.GlobalPos().Sub(win.Parent().GlobalPos())
					size := win.Size()
					return [4]int{pos.X, pos.Y, size.X, size.Y}
				}
				var lists [][4]int
				for page := range rankPageCount {
					lists = append(lists, bounds(clientRankWindow(rankFirstPageWindowOffset_6DE798+page*rankWindowSlotSizePE32)))
					for column := range rankColumnCount {
						lists = append(lists, bounds(clientRankWindow(rankColumnWindowOffset(page, column))))
					}
				}
				if !slices.Equal(lists, tc.Lists) {
					t.Errorf("list bounds = %v, want %v", lists, tc.Lists)
				}
				for i, offset := range [...]int{playerRankLabelOffset_6DE7C8, rankLessonLimitWindowOffset_6DE7D4, rankTimeRemainingWindowOffset_6DE7D0, rankTitleWindowOffset_6DE7CC} {
					win := clientRankWindow(offset)
					text := alloc.GoString16((*gui.StaticTextData)(win.WidgetData).Text)
					if label := (labelLayout{Bounds: bounds(win), Text: text}); label != tc.Labels[i] {
						t.Errorf("label %d = %+v, want %+v", i, label, tc.Labels[i])
					}
				}
			case "headings":
				for i := range rankColumnCount {
					textWindow(rankColumnWindowOffset(tc.Page, i), i, 0)
				}
				result = addRankColumnHeadings_46F8F0(int32(tc.Page), int32(tc.Padding))
			case "addEmptyRow":
				result = addRankLabel_46DC60(textWindow(rankNameColumnWindowOffset_6DE7A0, 0, 0), 9, nil)
			case "teamColumns":
				for i := range rankColumnCount {
					textWindow(rankColumnWindowOffset(0, i), i, 0)
				}
				*memmap.PtrUint8(rankStateBase, rankTeamCountOffset_6DE7D8) = 1
				row := clientRankTeamAt(0)
				*row = clientRankTeamRow{Score: -12, MaterialColor: 3}
				alloc.StrCopyZero16(row.DisplayName[:], "North")
				clientRankDisplayTeams_46F224()
			case "marker":
				var color byte
				canary := memmap.PtrUint32(rankStateBase, rankObjectiveTextOffset_6DE77C+2*rankObjectiveTextUnits)
				oldCanary := *canary
				t.Cleanup(func() { *canary = oldCanary })
				*canary = 0x5678abcd
				label := alloc.GoString16(rankObjectiveLabel_46FB50(int32(tc.Kind), &color))
				if label != tc.Label || color != tc.Color || *canary != 0x5678abcd {
					t.Errorf("marker = %q (%d) with neighbor %#x, want %q (%d) and untouched neighbor", label, color, *canary, tc.Label, tc.Color)
				}
			case "clock", "lessonLimit":
				clock := tc.Name == "clock"
				offset, buffer, id := rankLessonLimitWindowOffset_6DE7D4, rankLessonLimitTextOffset_6DCFD8, 1
				if clock {
					offset, buffer, id = rankTimeRemainingWindowOffset_6DE7D0, rankTimeRemainingTextOffset_6DD038, 0
				}
				initial := textWindow(offset, id, gui.StatusHidden)
				if tc.Replace {
					GetServer = func() Server {
						textWindow(offset, 9, 0)
						return worldServer()
					}
				}
				PlatformTicks = func() uint64 { return 1000 }
				*timer, *deadline, *limit = 1, uint32(tc.Number)+1000, uint16(tc.Number)
				canary := memmap.PtrUint32(rankStateBase, uintptr(buffer+2*rankLabelBufferUnits))
				oldCanary := *canary
				t.Cleanup(func() { *canary = oldCanary })
				*canary = 0x1234abcd
				if clock {
					result = int32(updateRankTimeRemaining_46FC50())
				} else {
					result = updateRankLessonLimit_46FD80()
				}
				if *canary != 0x1234abcd || initial.GetFlags().IsHidden() != (len(tc.Text) == 0) {
					t.Errorf("rank label has flags %v with adjacent word %#x", initial.GetFlags(), *canary)
				}
			case "title":
				activeRankView_6DE7DC, *stage = tc.View, tc.Stage
				if tc.Host {
					noxflags.SetGame(noxflags.GameHost)
				}
				if tc.NoDraw {
					noxflags.SetEngine(noxflags.EngineNoRendering)
				}
				position := textWindow(playerRankLabelOffset_6DE7C8, 0, gui.StatusHidden)
				textWindow(rankTitleWindowOffset_6DE7CC, 1, 0)
				copyLegacyWide(memmap.PtrUint16(rankStateBase, rankPositionTextOffset_6DDA78), alloc.InternCString16("previous"))
				const local = 100
				ClientSetPlayerNetCode(local)
				*memmap.PtrUint8(rankStateBase, rankPlayerCountOffset_6DE7D9) = 2
				*memmap.PtrUint8(rankStateBase, rankCompetitorCountOffset_6DE7DA) = 9
				*clientRankPlayerAt(0) = clientRankPlayerRow{NetCode: local, Score: 3}
				*clientRankPlayerAt(1) = clientRankPlayerRow{NetCode: local + 1, Score: 4}
				var team *server.Team
				if tc.Team {
					team = &server.Team{Score: 8}
					*memmap.PtrUint8(rankStateBase, rankTeamCountOffset_6DE7D8) = 7
					for i := range byte(7) {
						*clientRankTeamAt(i) = clientRankTeamRow{Score: int32(5 + i)}
					}
				}
				if tc.Mutate {
					lookups := 0
					GetServer = func() Server {
						lookups++
						if lookups == 2 {
							*stage = 99
						}
						return worldServer()
					}
				}
				updateClientRankTitleAndPosition_46F66A(team, tc.Show)
				if position.GetFlags().IsHidden() != (len(tc.Text) == 1) {
					t.Errorf("position label flags = %v with expected updates %v", position.GetFlags(), tc.Text)
				}
			default:
				t.Fatalf("unknown test path %q", tc.Name)
			}
			if result != tc.Result || !slices.Equal(got, tc.Text) {
				t.Errorf("return %d, text %v, want %d %v", result, got, tc.Result, tc.Text)
			}
			if world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != other {
				t.Errorf("game RNG = %d, want %d with the other stream unchanged", world.Rand.Logic.Index(), tc.NextRNG)
			}
		})
	}
	if originalOverwrites == 0 {
		t.Fatal("expected original overlong labels that write to the adjacent word")
	}
}
