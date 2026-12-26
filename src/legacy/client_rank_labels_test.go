package legacy

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/opennox/libs/strman"
	"github.com/opennox/opennox/v1/client/gui"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestRankLabels46FC50And46FD80DispatchToTheCurrentWindow(t *testing.T) {
	stringsPath := filepath.Join(t.TempDir(), "rank-labels.json")
	if err := os.WriteFile(stringsPath, []byte(`{"entries":[
		{"id":"guirank.c:TimeRemaining","vals":[{"str":"Clock %d:%02d"}]},
		{"id":"guirank.c:LessonLimit","vals":[{"str":"Limit %d"}]}
	]}`), 0600); err != nil {
		t.Fatal(err)
	}
	strings := strman.New()
	if err := strings.ReadJSON(stringsPath); err != nil {
		t.Fatal(err)
	}
	world := server.NewHigh(nil, nil, strings)
	t.Cleanup(world.Close)
	t.Cleanup(pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{World: world}))
	for _, tc := range []struct {
		name   string
		offset int
		timer  bool
		want   string
	}{
		{"clock load replaces the time label", rankTimeRemainingWindowOffset_6DE7D0, true, "Clock 1:23"},
		{"localization replaces the lesson label after reading the limit", rankLessonLimitWindowOffset_6DE7D4, false, "Limit 17"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			windows := gui.New(nil)
			t.Cleanup(windows.DestroyAll)
			previous := windows.NewWindowRaw(nil, gui.StatusEnabled|gui.StatusHidden, 0, 0, 1, 1, nil)
			current := windows.NewWindowRaw(nil, gui.StatusEnabled, 0, 0, 1, 1, nil)
			oldWindow, oldServer, oldClock := clientRankWindow(tc.offset), GetServer, PlatformTicks
			oldFlags := noxflags.GetGame()
			settings := (*server.GameSettingsRecord)(gameSettingsRecordPointer_416590(0))
			enabled := memmap.PtrUint32(0x587000, MatchTimerEnabledOffset_588234)
			deadline := memmap.PtrUint32(0x5D4594, MatchTimerDeadlineMillisOffset_5D5320)
			oldLimit, oldEnabled, oldDeadline := settings.ScoreLimit, *enabled, *deadline
			t.Cleanup(func() {
				clientRankStoreWindow(tc.offset, oldWindow)
				GetServer, PlatformTicks = oldServer, oldClock
				noxflags.ResetGame()
				noxflags.SetGame(oldFlags)
				settings.ScoreLimit, *enabled, *deadline = oldLimit, oldEnabled, oldDeadline
			})
			noxflags.ResetGame()
			settings.ScoreLimit, *enabled, *deadline = 17, 1, 84000
			clientRankStoreWindow(tc.offset, previous)
			GetServer = func() Server {
				if !tc.timer {
					settings.ScoreLimit = 35
					clientRankStoreWindow(tc.offset, current)
				}
				return &clientStringsTestServer{game: world}
			}
			PlatformTicks = func() uint64 {
				clientRankStoreWindow(tc.offset, current)
				return 1000
			}
			previous.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() == gui.EventStaticTextSetText {
					t.Error("text reached the replaced label")
				}
				return nil
			})
			var displayed string
			current.SetMessageProc(func(_ *gui.Window, event gui.WindowEvent) gui.WindowEventResp {
				if event.EventCode() != gui.EventStaticTextSetText {
					return nil
				}
				text, _ := event.EventArgsC()
				displayed = alloc.GoString16((*uint16)(alloc.PointerFromNativeWord(text)))
				return gui.RawEventResp(42)
			})
			var result int
			if tc.timer {
				result = int(updateRankTimeRemaining_46FC50())
			} else {
				result = int(updateRankLessonLimit_46FD80())
			}
			if result != 42 || displayed != tc.want || previous.GetFlags().IsHidden() {
				t.Errorf("result=%d, text=%q, initial label hidden=%t", result, displayed, previous.GetFlags().IsHidden())
			}
		})
	}
}
