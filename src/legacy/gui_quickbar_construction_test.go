package legacy

import (
	"slices"
	"testing"
	"unsafe"

	"github.com/opennox/libs/player"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/strman"
	"golang.org/x/image/font"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type quickbarConstructionTestRenderer struct {
	Render2
	fonts noxrender.RenderFonts
}

func (*quickbarConstructionTestRenderer) FontHeight(font.Face) int { return 10 }
func (r *quickbarConstructionTestRenderer) GetFonts() *noxrender.RenderFonts {
	return &r.fonts
}

func TestQuickbarCreation45E190RereadsClassAndBuildsEveryNugget(t *testing.T) {
	windows := gui.NewHigh(nil)
	world := server.NewHigh(nil, nil, strman.New())
	t.Cleanup(world.Close)
	state := memmap.PtrT[[0x6D4A10 - 0x6D4190]byte](0x5D4594, 0x6D4190-0x5D4594)
	suffix := memmap.PtrT[[4]byte](0x587000, quickbarNuggetLitSuffixOffset_5A7F54)
	bounds := quickbarDropBounds_5A7A18()
	oldState, oldSuffix, oldBounds := *state, *suffix, *bounds
	oldControl, oldWindows, oldDisplay := *quickbarControlStorage, *quickbarWindowStorage, *clientDisplayStorageNative
	oldOriginX, oldOriginY, oldTrapTarget := legacyWords.quickbarOriginX_6D4190, legacyWords.quickbarOriginY_6D4194, legacyWords.trapQuickbarTargetY_6D4954
	oldPlayer, oldBar := LocalClientPlayer_853BB0(), worldOwnerStorage.quickbarData_5A7968
	oldClient, oldServer, oldLoad := GetClient, GetServer, Nox_xxx_gLoadImg
	oldInput, oldHooks := ClearLegacyInputSlotFrame_416170, game2QuickbarTestHooks

	players := make(map[player.Class]*server.Player)
	for _, class := range [...]player.Class{player.Warrior, player.Wizard, player.Conjurer} {
		p, free := alloc.NewHigh(server.Player{})
		t.Cleanup(free)
		p.Info().SetPlayerClass(class)
		players[class] = p
	}
	t.Cleanup(func() {
		windows.DestroyAll()
		GetClient, GetServer, Nox_xxx_gLoadImg = oldClient, oldServer, oldLoad
		ClearLegacyInputSlotFrame_416170, game2QuickbarTestHooks = oldInput, oldHooks
		*state, *suffix, *bounds = oldState, oldSuffix, oldBounds
		*quickbarControlStorage, *quickbarWindowStorage, *clientDisplayStorageNative = oldControl, oldWindows, oldDisplay
		legacyWords.quickbarOriginX_6D4190, legacyWords.quickbarOriginY_6D4194, legacyWords.trapQuickbarTargetY_6D4954 = oldOriginX, oldOriginY, oldTrapTarget
		worldOwnerStorage.quickbarData_5A7968 = oldBar
		SetLocalClientPlayer_853BB0(oldPlayer)
	})
	clear(state[:])
	clear(quickbarWindowStorage[:])
	*quickbarControlStorage = quickbarControlState{}
	*suffix = [4]byte{'L', 'i', 't', 0}
	worldOwnerStorage.quickbarData_5A7968 = expandedQuickbarRowData_6D4418(4)
	clientDisplayStorageNative.width, clientDisplayStorageNative.height = 640, 480
	players[player.Conjurer].SpellLvl[spell.SPELL_GLYPH] = 1
	SetLocalClientPlayer_853BB0(players[player.Warrior])
	front := clientMeterWindowTestClient{
		front: &client.Client{GUI: windows, Server: world}, render: &quickbarConstructionTestRenderer{},
	}
	GetClient = func() Client { return front }
	ClearLegacyInputSlotFrame_416170 = func(int) int { return 0 }

	var imageRequests []string
	baseImages, highlightUpdates := 0, 0
	bookTooltipPending, suffixChanged := false, false
	GetServer = func() Server {
		if bookTooltipPending {
			bookTooltipPending = false
			SetLocalClientPlayer_853BB0(players[player.Wizard])
		}
		return &clientStringsTestServer{game: world}
	}
	Nox_xxx_gLoadImg = func(name string) *noxrender.Image {
		imageRequests = append(imageRequests, name)
		switch name {
		case "QuickBarBase":
			baseImages++
			if baseImages == 5 {
				SetLocalClientPlayer_853BB0(players[player.Wizard])
			}
		case "QuickBarTrapButtonLit":
			SetLocalClientPlayer_853BB0(players[player.Conjurer])
		case "QuickBarBomberHit":
			SetLocalClientPlayer_853BB0(players[player.Warrior])
		case "SpellbookButtonLit":
			bookTooltipPending = true
		case "QuickBarNugget1":
			if !suffixChanged {
				*suffix = [4]byte{'A', 'l', 't', 0}
				suffixChanged = true
			}
		}
		return nil
	}
	game2QuickbarTestHooks = &game2QuickbarHooks{
		Style: func(unsafe.Pointer, int32) int32 {
			highlightUpdates++
			switch highlightUpdates {
			case 1:
				SetLocalClientPlayer_853BB0(players[player.Warrior])
			case 2:
				SetLocalClientPlayer_853BB0(players[player.Wizard])
			}
			return 1
		},
		Sound: func(int32, int32) {},
	}
	if !createQuickbarWindows_45E190() {
		t.Fatal("quickbar construction failed")
	}
	if got := quickbarControlStorage.right.GetFlags(); got != 0x488 {
		t.Errorf("right window flags = %#x, want 0x488", uint32(got))
	}
	if quickbarRoot(trapQuickbarData_6D4318()) != nil || quickbarControlStorage.title == nil {
		t.Error("expected the warrior left base without a trap tray and the current wizard spell title")
	}
	wantRight := []string{"QuickBarTrapButton", "QuickBarTrapButtonLit", "QuickBarBomber", "QuickBarBomberHit", "QuickBarWarriorLeft", "QuickBarWarriorLeft"}
	if len(imageRequests) < 11 || !slices.Equal(imageRequests[5:11], wantRight) {
		t.Fatalf("unexpected right and left base art in %v", imageRequests)
	}
	wantNuggets := []string{"QuickBarNugget1", "QuickBarNugget1Alt", "QuickBarWarriorNugget2", "QuickBarWarriorNugget2", "QuickBarNugget3", "QuickBarNugget3Alt", "QuickBarNugget4", "QuickBarNugget4Alt", "QuickBarNugget5", "QuickBarNugget5Alt"}
	if start := slices.Index(imageRequests, wantNuggets[0]); start < 0 || len(imageRequests)-start < len(wantNuggets) ||
		!slices.Equal(imageRequests[start:start+len(wantNuggets)], wantNuggets) {
		t.Fatalf("unexpected first row of nugget art in %v", imageRequests)
	}
	for row := range 5 {
		set := quickbarWindowsFor(expandedQuickbarRowData_6D4418(row), false)
		for slot, child := range set.nuggetChildren {
			if row == 0 && slot == 0 {
				if child != nil {
					t.Error("the first nugget created a caster child after the class changed to warrior")
				}
				continue
			}
			want := uint32(row)<<16 | uint32(slot)
			if child == nil || child.UserDataWord() != want {
				t.Errorf("row %d slot %d lacks a child with selector %#x", row, slot, want)
			}
		}
	}
}
