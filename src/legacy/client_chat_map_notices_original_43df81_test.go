package legacy

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

type chatMapNoticeTestClient struct {
	Client
	CtrlEventHandler
	key      string
	keyCalls [][3]uint32
}

func (c *chatMapNoticeTestClient) GetCtrlEvent() CtrlEventHandler { return c }

func (c *chatMapNoticeTestClient) BindingTitle_42E8E0(event keybind.Event, index int) string {
	c.keyCalls = append(c.keyCalls, [3]uint32{uint32(event), uint32(index), clientItemStorageNative.newestCenterMessageSlot_69DF1C})
	return c.key
}

func TestChatMapEntryMessagesOriginal43DF81(t *testing.T) {
	var original struct {
		ExecutableSHA256 string
		Cases            []struct {
			Name                 string
			MapFlags             uint32
			StartIndex, EndIndex uint32
			Intro, Format        *string
			Key                  string
			Frame, FPS           uint32
			KeyCalls             [][3]uint32
			Text                 [centerMessageSlotCount]string
			Expiration           [centerMessageSlotCount]uint32
			Console              []string
		}
	}
	data, err := os.ReadFile("testdata/client_chat_map_notices_original_43df81.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &original); err != nil {
		t.Fatal(err)
	}
	if original.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" || len(original.Cases) != 7 {
		t.Fatal("unexpected GAME.EXE reference")
	}

	world := server.NewHigh(nil, console.NewMultiPrinter(), strman.New())
	oldClient, oldServer, oldConsole := GetClient, GetServer, GetConsole
	oldFrame, oldFPS := gameFrameHook, gameFPSHook
	oldIndex, oldSources := clientItemStorageNative.newestCenterMessageSlot_69DF1C, centerMessageSources
	var oldSlots [centerMessageSlotCount]centerMessageSlot
	for index := range oldSlots {
		oldSlots[index] = *centerMessageSlotAt_69D790(centerMessageMemory, uint32(index))
	}
	t.Cleanup(func() {
		for index := range oldSlots {
			*centerMessageSlotAt_69D790(centerMessageMemory, uint32(index)) = oldSlots[index]
		}
		clientItemStorageNative.newestCenterMessageSlot_69DF1C, centerMessageSources = oldIndex, oldSources
		GetClient, GetServer, GetConsole = oldClient, oldServer, oldConsole
		gameFrameHook, gameFPSHook = oldFrame, oldFPS
		world.Close()
	})
	GetServer = func() Server { return clientInformTestServer{core: world} }
	for _, tc := range original.Cases {
		if tc.MapFlags&0x80000000 == 0 {
			// The map loader selects the chat route based on the current map type.
			continue
		}
		t.Run(tc.Name, func(t *testing.T) {
			c := &chatMapNoticeTestClient{key: tc.Key}
			printer := new(resultNoticeTestPrinter)
			GetClient = func() Client { return c }
			GetConsole = func() *console.Console { return console.New(printer) }
			gameFrameHook = func() uint32 { return tc.Frame }
			gameFPSHook = func() uint32 { return tc.FPS }
			catalog := map[string][]string{"guimsg.c:systemmsg": {"System: %s"}}
			if tc.Intro != nil {
				catalog["cdecode.c:EnterChat"] = []string{*tc.Intro}
			}
			if tc.Format != nil {
				catalog["cdecode.c:KeyToChat"] = []string{*tc.Format}
			}
			world.Strings().ReplaceWith(serverOptionModeTestCatalog(t, catalog))
			clientItemStorageNative.newestCenterMessageSlot_69DF1C = tc.StartIndex
			clear(centerMessageSources[:])
			for index := range oldSlots {
				slot := centerMessageSlotAt_69D790(centerMessageMemory, uint32(index))
				*slot = centerMessageSlot{expirationFrame: tc.Frame + uint32(index) + 1}
				alloc.StrCopyZero16(slot.text[:], fmt.Sprintf("previous-%d", index))
			}

			ShowChatMapEntryMessages_43DF81()

			if got := clientItemStorageNative.newestCenterMessageSlot_69DF1C; got != tc.EndIndex {
				t.Errorf("newest slot %d, GAME.EXE %d", got, tc.EndIndex)
			}
			if !slices.Equal(c.keyCalls, tc.KeyCalls) {
				t.Errorf("binding queries %v, GAME.EXE %v", c.keyCalls, tc.KeyCalls)
			}
			for index := range oldSlots {
				slot := centerMessageSlotAt_69D790(centerMessageMemory, uint32(index))
				if text := alloc.GoString16S(slot.text[:]); text != tc.Text[index] || slot.expirationFrame != tc.Expiration[index] {
					t.Errorf("slot %d text %q expires %d, GAME.EXE %q expires %d",
						index, text, slot.expirationFrame, tc.Text[index], tc.Expiration[index])
				}
			}
			wantConsole := make([]resultNoticeConsoleLine, len(tc.Console))
			for i, line := range tc.Console {
				wantConsole[i] = resultNoticeConsoleLine{Color: console.ColorRed, Text: line}
			}
			if !slices.Equal(printer.lines, wantConsole) {
				t.Errorf("console %v, GAME.EXE %v", printer.lines, wantConsole)
			}
		})
	}
}
