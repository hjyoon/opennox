package legacy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/opennox/libs/datapath"
	"github.com/opennox/libs/player"
	spelllib "github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type castActionMessage struct {
	Color         console.Color
	Console, HUD  string
	Index, Expiry uint32
}

type castActionTooltip struct {
	Slot int
	Text string
}

type originalCastAction struct {
	Name, Route, Catalog                     string
	Seed, NextRNG, Return, ID, Hidden        int
	Flags                                    noxflags.GameFlag
	X, Y, Page                               *int
	Pending                                  *uint32
	CastFlags                                byte
	MainBar, NoPlayer, NoAnimation           bool
	Studied, Paused, Force, Guide, Immediate bool
	BookOpened                               bool
	KnowsGlyph                               *bool
	Row, SlotWords, State, BookState         []uint32
	Messages                                 []castActionMessage
	Audio                                    [][5]int
	Packets                                  [][]byte
	TitleQueries, HitSlots                   []int
	Tooltips                                 []castActionTooltip
	InputFrameMarks                          [][3]uint32
	EndSlot                                  uint32
}

func TestClientCastActionsAgainstGAMEEXE(t *testing.T) {
	const child = "OPENNOX_TEST_CAST_ACTIONS"
	if os.Getenv(child) != "1" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestClientCastActionsAgainstGAMEEXE$", "-test.count=1", "-test.timeout=45s")
		cmd.Env = append(os.Environ(), child+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("isolated cast actions: %v\n%s", err, out)
		}
		return
	}
	InitBlobData()
	catalogs, cases := loadOriginalScreenCatalogs[originalCastAction](t, "client_cast_feedback_original.json", 155)
	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	t.Cleanup(world.Close)
	loadCastActionSpells(t, world)
	world.SetFrame(37)
	world.SetTickRate(30)
	gameFrameHook, gameFPSHook = world.Frame, world.TickRate
	GetServer = func() Server { return clientInformTestServer{core: world} }
	windows := gui.NewHigh(nil)
	t.Cleanup(windows.DestroyAll)
	front := clientMeterWindowTestClient{
		front:  &client.Client{GUI: windows, Server: world},
		render: &quickbarConstructionTestRenderer{},
	}
	GetClient = func() Client { return front }
	playerRecord := world.Players.ResetInd(3)
	playerRecord.Info().SetPlayerClass(player.Wizard)
	drawable, free := alloc.NewHigh(client.Drawable{})
	t.Cleanup(free)
	*memmap.PtrPtr(0x852978, 8) = unsafe.Pointer(drawable)
	trapBar := trapQuickbarData_6D4318()
	mainBar := expandedQuickbarRowData_6D4418(0)
	buttons := [5]*gui.Window{}
	for i := range buttons {
		buttons[i] = windows.NewWindowRaw(nil, gui.StatusEnabled, 10+16*i, 8, 10, 10, nil)
	}
	quickbarWindowsFor(trapBar, true).buttons = buttons
	quickbarWindowsFor(mainBar, true).buttons = buttons

	pending := game2BookU(PendingQuickbarSpellOffset_6D4300)
	pendingByte := game2BookU(pendingQuickbarSpellByteOffset_6D4304)
	castFlags := game2BookU(pendingQuickbarCastFlagsOffset_6D4308)
	spellTargeting := game2BookU(quickbarSpellTargetingOffset_6D430C)
	targetSpell := game2BookU(quickbarTargetSpellOffset_6D4198)
	trapWord := game2BookU(quickbarTrapWordOffset_6D491C)
	trapBytes := game2BookU(quickbarTrapByteOffset_6D4924)
	otherRNG := world.Rand.Other.Index()
	for _, tc := range cases {
		if tc.Route == "spell" || tc.Route == "ability" {
			continue // Exercised by the public client packet entry in the engine package.
		}
		t.Run(tc.Name, func(t *testing.T) {
			world.Strings().ReplaceWith(catalogs[tc.Catalog])
			world.Rand.Logic.Reset(tc.Seed)
			noxflags.ResetGame()
			noxflags.SetGame(tc.Flags)
			ResetCenterMessages_445450()
			SetLocalClientPlayer_853BB0(playerRecord)
			if tc.NoPlayer {
				SetLocalClientPlayer_853BB0(nil)
			}
			drawable.AnimationState = 0
			if tc.NoAnimation {
				drawable.AnimationState = 1
			}
			clear(playerRecord.SpellLvl[:])
			if tc.KnowsGlyph == nil || *tc.KnowsGlyph {
				playerRecord.SpellLvl[spelllib.SPELL_GLYPH] = 1
			}
			if tc.Studied {
				playerRecord.SpellLvl[spelllib.SPELL_FIREBALL] = 1
			}
			*game2BookU(InGameHUDHiddenOffset_6E0174) = uint32(tc.Hidden)
			*clientBookStateStorage = clientBookState{playerWord: uintptr(unsafe.Pointer(playerRecord))}
			clientBookStateStorage.guideMode = uint32(bool2int(tc.Guide))
			bookWindowStorage.list = windows.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 1, 1, nil)
			t.Cleanup(bookWindowStorage.list.Destroy)
			pauseFXStateNative57AF30.active = tc.Paused
			for _, button := range buttons {
				button.DrawData().SetTooltip(world.Strings(), "")
			}

			page := 2
			if tc.Page != nil {
				page = *tc.Page
			}
			data := trapBar
			if tc.MainBar {
				data = mainBar
			}
			row := tc.Row
			if row == nil {
				row = []uint32{3, 0, 6, 13, 7}
			}
			*quickbarByteAt(data, quickbarSelectedRowFieldOffset) = byte(page)
			slots := quickbarSelectedRow(data)
			for i, spellID := range row {
				*quickbarWordAt(slots, 8*uintptr(i)) = spellID
				*quickbarWordAt(slots, 8*uintptr(i)+4) = 0xb0a09080 + uint32(i)
			}
			*pending, *pendingByte, *castFlags = 55, 0x81726354, 0x223341a0
			if tc.Pending != nil {
				*pending = *tc.Pending
			}
			*spellTargeting, *targetSpell, *trapWord, *trapBytes = 9, 23, 47, 0x44332211
			quickbarControlStorage.targetingAbility, quickbarControlStorage.ability = 12, 45
			abilities := clientAbilityStates()
			abilities[0] = clientAbilityState{abilityID: 1}
			abilities[1] = clientAbilityState{abilityID: 2, castImmediately: uint32(bool2int(tc.Immediate))}

			printer := new(resultNoticeTestPrinter)
			cn := console.New(printer)
			GetConsole = func() *console.Console { return cn }
			var sent [][]byte
			game2BookCursor = func() int32 { return int32(tc.Hidden) }
			game2BookSend = func(packet []byte) int32 {
				sent = append(sent, slices.Clone(packet))
				return 1
			}
			var hits, titleQueries []int
			game2QuickbarTestHooks = &game2QuickbarHooks{PointIn: func(p unsafe.Pointer, x, y int32) bool {
				win := (*gui.Window)(p)
				hits = append(hits, slices.Index(buttons[:], win))
				return quickbarWindowContains(win, x, y)
			}}
			Nox_xxx_spellTitle_424930 = func(id int) (string, bool) {
				titleQueries = append(titleQueries, id)
				return fmt.Sprintf("Title %d", id), true
			}
			var marks [][3]uint32
			MarkLegacyInputSlotFrame_4160D0 = func(slot byte) {
				marks = append(marks, [3]uint32{uint32(slot), *pending, *pendingByte})
			}
			readTooltips := func() []castActionTooltip {
				var current []castActionTooltip
				for i, button := range buttons {
					if text := button.DrawData().Tooltip(); text != "" {
						current = append(current, castActionTooltip{Slot: i, Text: text})
					}
				}
				return current
			}
			var audio [][5]int
			ClientPlaySoundSpecial = func(id sound.ID, volume int) {
				audio = append(audio, [5]int{int(id), volume, len(printer.lines), len(sent), len(readTooltips())})
			}

			var result int
			switch tc.Route {
			case "eligibility":
				result = bool2int(world.Spells.CanUseInTraps(spelllib.ID(tc.ID)))
			case "put":
				x, y := 28, 10
				if tc.X != nil {
					x = *tc.X
				}
				if tc.Y != nil {
					y = *tc.Y
				}
				result = int(putQuickbarSpellInBox_45DEB0(data, int32(tc.ID), int32(x), int32(y)))
			case "build":
				Nox_client_buildTrap_45E040()
			case "book":
				Nox_xxx_bookShowMB_45AD70(bool2int(tc.Force))
				if got := []uint32{clientBookStateStorage.openRequested, clientBookStateStorage.pageMode}; !slices.Equal(got, tc.BookState) {
					t.Errorf("book state %v, want %v", got, tc.BookState)
				}
				if opened := !bookWindowStorage.list.GetFlags().IsHidden(); opened != tc.BookOpened {
					t.Errorf("book visible %t, want %t", opened, tc.BookOpened)
				}
			case "spellCursor":
				result = int(setQuickbarSpellCursor_45DF60(int32(tc.ID), tc.CastFlags))
			case "abilityCursor":
				result = int(setQuickbarAbilityCursor_45DFC0(int32(tc.ID)))
			default:
				t.Fatalf("unknown action %q", tc.Route)
			}
			if result != tc.Return {
				t.Errorf("result %d, want %d", result, tc.Return)
			}
			if len(tc.SlotWords) != 0 {
				actual := (*[10]uint32)(slots)
				if !slices.Equal(actual[:], tc.SlotWords) {
					t.Errorf("slots %x, want %x", *actual, tc.SlotWords)
				}
			}
			state := []uint32{*pending, *pendingByte, *castFlags, *spellTargeting, *targetSpell,
				quickbarControlStorage.targetingAbility, quickbarControlStorage.ability, *trapWord, *trapBytes}
			if !slices.Equal(state, tc.State) || !slices.Equal(marks, tc.InputFrameMarks) {
				t.Errorf("cast state %x, marks %v; want %x, %v", state, marks, tc.State, tc.InputFrameMarks)
			}
			if !slices.EqualFunc(sent, tc.Packets, slices.Equal[[]byte]) || !slices.Equal(audio, tc.Audio) {
				t.Errorf("packets %x, audio %v; want %x, %v", sent, audio, tc.Packets, tc.Audio)
			}
			if !slices.Equal(hits, tc.HitSlots) || !slices.Equal(readTooltips(), tc.Tooltips) || !slices.Equal(titleQueries, tc.TitleQueries) {
				t.Errorf("hit slots %v, tooltips %v, title lookups %v; want %v, %v, %v", hits, readTooltips(), titleQueries, tc.HitSlots, tc.Tooltips, tc.TitleQueries)
			}
			var wantConsole []resultNoticeConsoleLine
			for _, msg := range tc.Messages {
				wantConsole = append(wantConsole, resultNoticeConsoleLine{Color: msg.Color, Text: msg.Console})
				slot := centerMessageSlotAt_69D790(centerMessageMemory, msg.Index)
				if text := alloc.GoString16S(slot.text[:]); text != msg.HUD || slot.expirationFrame != msg.Expiry {
					t.Errorf("HUD slot %d = %q until %d, want %q until %d", msg.Index, text, slot.expirationFrame, msg.HUD, msg.Expiry)
				}
			}
			if !slices.Equal(printer.lines, wantConsole) || clientItemStorageNative.newestCenterMessageSlot_69DF1C != tc.EndSlot {
				t.Errorf("console %v, HUD cursor %d; want %v, %d", printer.lines, clientItemStorageNative.newestCenterMessageSlot_69DF1C, wantConsole, tc.EndSlot)
			}
			if world.Rand.Logic.Index() != tc.NextRNG || world.Rand.Other.Index() != otherRNG {
				t.Errorf("logic RNG at %d, want %d with other stream unchanged", world.Rand.Logic.Index(), tc.NextRNG)
			}
		})
	}
}

func loadCastActionSpells(t *testing.T, world *server.Server) {
	t.Helper()
	dir := t.TempDir()
	datapath.SetData(dir) // The fixture runs in an isolated process.
	defs := []things.Spell{
		{ID: spelllib.SPELL_BLINK.String(), Flags: things.SpellClassWizard},
		{ID: spelllib.ID(6).String(), Flags: things.SpellNoTrap},
		{ID: spelllib.SPELL_FIREBALL.String(), Flags: things.SpellClassWizard},
		{ID: spelllib.ID(75).String(), Flags: things.SpellSummonCreature},
	}
	if err := things.WriteSpellsYAML(filepath.Join(dir, "spells.yml"), defs); err != nil {
		t.Fatal(err)
	}
	section, _ := alloc.Make([]byte{}, 4)
	file := binfile.NewMemFile(unsafe.Pointer(&section[0]), len(section))
	defer file.Free()
	if err := world.Spells.Read(file, nil, false); err != nil {
		t.Fatal(err)
	}
}
