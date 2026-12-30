package opennox

import (
	"strings"
	"unicode/utf16"

	"github.com/opennox/xwis"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy"
)

// pollWestwoodPagesOutsideLobby_40C7D0 services account messages while the
// chat window is closed. GAME.EXE 0040C80B checks the game-session flag.
func (st *westwoodLobbyScreen) pollWestwoodPagesOutsideLobby_40C7D0() {
	if st == nil || st.chat == nil || legacy.WOLState_41E2F0() == westwoodPhaseChat {
		return
	}
	snapshot, changed := st.chat.Snapshot(st.revision)
	if !changed {
		return
	}
	st.revision = snapshot.Revision
	inGame := noxflags.HasGame(noxflags.GameSessionLoopActive)
	for _, line := range snapshot.Messages {
		if line.Page && st.consumeIncomingPage(line, snapshot.Ignored) && inGame {
			st.showWestwoodPageCenterMessage_43D260(line)
		}
	}
}

func (st *westwoodLobbyScreen) consumeIncomingPage(line xwis.ChatMessage, ignored map[string]bool) bool {
	// A rebuilt lobby can read the existing history again. The same Page
	// has already reached its destination, or was suppressed when received.
	if line.Sequence <= st.lastPageSequence {
		return false
	}
	st.lastPageSequence = line.Sequence
	return !st.profiles.Chat.IgnorePages && !ignored[strings.ToLower(line.From)]
}

// showWestwoodPageCenterMessage_43D260 uses the original WolPage template
// and 256-WCHAR buffer with the current relay's Unicode text.
func (st *westwoodLobbyScreen) showWestwoodPageCenterMessage_43D260(line xwis.ChatMessage) {
	text := line.Text
	if st.profiles.Chat.Filter {
		text = filterWestwoodChat(text)
	}
	format := strings.ReplaceAll(strMan.GetStringInFile("WolPage", "netclint.c"), "%S", "%s")
	var message [256]uint16
	legacy.FormatWideStringNotice_40202F(message[:], format,
		utf16.Encode([]rune(line.From)), utf16.Encode([]rune(text)))
	if message[0] != 0 {
		legacy.PrintCenteredMessageUTF16_445490(&message[0], "")
	}
}
