package input

import (
	"image"
	"log/slog"
	"strconv"
	"testing"

	"github.com/opennox/libs/client/keybind"
	"github.com/opennox/libs/client/seat"
	seatheadless "github.com/opennox/opennox/v1/client/seat/headless"
)

func TestPlatformCompositionCommitsWholeString(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 8)
	h.SetTextInput(true)
	var commits []string
	h.OnInputString(func(text string) {
		if pending := h.GetTextEditBuf(); pending != "" {
			t.Errorf("composition %q visible during commit", pending)
		}
		commits = append(commits, text)
	})
	for _, text := range []string{"한", "한글", "A한글B"} {
		st.QueueInput(&seat.TextEditEvent{Text: text})
		h.Tick()
		if h.GetTextEditBuf() != text || len(commits) != 0 {
			t.Fatalf("pending %q, commits %q", h.GetTextEditBuf(), commits)
		}
	}
	st.QueueInput(&seat.TextInputEvent{Text: "A한글B"})
	h.Tick()
	if len(commits) != 1 || commits[0] != "A한글B" || h.GetTextEditBuf() != "" {
		t.Fatalf("after commit: pending %q, commits %q", h.GetTextEditBuf(), commits)
	}
	st.QueueInput(&seat.TextEditEvent{Text: "끝"})
	h.Tick()
	h.SetTextInput(false)
	if h.GetTextEditBuf() != "" || len(commits) != 1 {
		t.Fatal("turning off text input must discard uncommitted text")
	}
}

func TestTextLanguageAccessor(t *testing.T) {
	for _, code := range []int{-1, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 255} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			h := &Handler{textHandler: textHandler{language: code}}
			if got := h.Language(); got != code {
				t.Fatalf("language = %d, want %d", got, code)
			}
		})
	}
}

func TestTextLanguageSelectedByConstructor(t *testing.T) {
	for code := 0; code <= 9; code++ {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			st := seatheadless.New(image.Pt(640, 480))
			t.Cleanup(func() { _ = st.Close() })
			h := New(slog.Default(), st, false, code)
			if got := h.Language(); got != code {
				t.Fatalf("constructor language = %d, want %d", got, code)
			}
			if got := h.KeyToWChar(keybind.KeySpace); got != ' ' {
				t.Fatalf("generic scan-code map changed: %#04x", got)
			}
		})
	}
}

func TestTextLanguageTracksLiveSelection(t *testing.T) {
	st := seatheadless.New(image.Pt(640, 480))
	t.Cleanup(func() { _ = st.Close() })
	h := New(slog.Default(), st, false, 0)
	for _, code := range []int{6, 8, 0, 1, 2, 3, 4, 5, 7, 9, 6, 0} {
		t.Run(strconv.Itoa(code), func(t *testing.T) {
			h.SetLanguage(code)
			if got := h.Language(); got != code {
				t.Fatalf("selected language = %d, want %d", got, code)
			}
			if got := h.KeyToWChar(keybind.KeySpace); got != ' ' {
				t.Fatalf("generic scan-code map changed after selection: %#04x", got)
			}
		})
	}
}
