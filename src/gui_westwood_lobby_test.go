package opennox

import (
	"testing"

	"github.com/opennox/xwis"
)

func TestWestwoodLobbyMessagePalette(t *testing.T) {
	st := &westwoodLobbyScreen{profile: westwoodProfile{Name: "TestNox"}}
	for _, tc := range []struct {
		name string
		line xwis.ChatMessage
		want int
	}{
		{"public message", xwis.ChatMessage{From: "Alice", Text: "Hello"}, 6},
		{"own message", xwis.ChatMessage{From: "TestNox", Text: "Hello"}, 6},
		{"private message", xwis.ChatMessage{From: "Alice", To: "TestNox", Text: "Hello"}, 7},
		{"own private message", xwis.ChatMessage{From: "TestNox", To: "Alice", Text: "Hello"}, 7},
		{"public emote", xwis.ChatMessage{From: "Alice", Text: "waves", Action: true}, 13},
		{"private emote", xwis.ChatMessage{From: "Alice", To: "TestNox", Text: "waves", Action: true}, 13},
		{"own private emote", xwis.ChatMessage{From: "TestNox", To: "Alice", Text: "waves", Action: true}, 13},
		{"page", xwis.ChatMessage{From: "Alice", Text: "Hello", Page: true}, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := st.formatMessage(tc.line); got != tc.want {
				t.Fatalf("palette index = %d, want %d", got, tc.want)
			}
		})
	}
}
