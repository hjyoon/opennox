package gui

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/opennox/libs/client/seat"

	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestEntryFieldCharacterKeepsCompositionUntilCommit(t *testing.T) {
	// Server and character names accept composed text through SDL even
	// when the original widget takes the direct-key path.
	f := newEntryTextFixture(t, 6, EntryFieldData{TextCapacity: 2, DirectKeyInput: 1})
	d := entryFieldData(f.win)
	f.poll(&seat.TextInputEvent{Text: "한"})
	d.Text[entryFieldTextBlockUnits] = 'ㄱ'
	d.TextLengths |= 1 << 16
	d.CharacterInputPending = 0
	f.poll(&seat.TextInputEvent{Text: "\t"})
	if d.CharacterInputPending != 1 || d.TextLengths != 1<<16|1 {
		t.Fatalf("ignored character left pending = %d, lengths = %#x", d.CharacterInputPending, d.TextLengths)
	}
	f.poll(&seat.TextInputEvent{Text: "\r"})
	if d.CharacterInputPending != 0 || d.TextLengths != 1<<16|1 {
		t.Fatalf("return left pending = %d, lengths = %#x", d.CharacterInputPending, d.TextLengths)
	}
	f.poll(&seat.TextInputEvent{Text: "글"})
	if got := EntryFieldValue(f.win); got != "한" || d.TextLengths != 1 || d.Text[entryFieldTextBlockUnits] != 0 {
		t.Fatalf("commit at capacity left text = %q, lengths = %#x, composition = %#x",
			got, d.TextLengths, d.Text[entryFieldTextBlockUnits])
	}
}

func TestEntryFieldOnCharOriginal(t *testing.T) {
	file := os.Getenv("NOX_ORIGINAL_ENTRY_CHAR")
	if file == "" {
		t.Skip("set NOX_ORIGINAL_ENTRY_CHAR to compare against GAME.EXE")
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name                  string
		Language              int
		Char, Capacity        uint16
		Text, Preedit         string
		Pending               uint32
		Result, ResultPreedit string
		ResultLengths         uint32
		ResultPending         uint32
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) == 0 {
		t.Fatal("empty GAME.EXE entry character fixture")
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			f := newEntryTextFixture(t, tc.Language, EntryFieldData{TextCapacity: tc.Capacity})
			d := entryFieldData(f.win)
			textUnits := alloc.StrCopyZero16(d.Text[:entryFieldTextBlockUnits], tc.Text)
			preeditUnits := alloc.StrCopyZero16(d.Text[entryFieldTextBlockUnits:], tc.Preedit)
			d.TextLengths = uint32(preeditUnits)<<16 | uint32(textUnits)
			d.CharacterInputPending = tc.Pending

			f.poll(&seat.TextInputEvent{Text: string(rune(tc.Char))})
			if got := EntryFieldValue(f.win); got != tc.Result {
				t.Errorf("committed text = %q, GAME.EXE %q", got, tc.Result)
			}
			if got := alloc.GoString16S(d.Text[entryFieldTextBlockUnits:]); got != tc.ResultPreedit {
				t.Errorf("composition = %q, GAME.EXE %q", got, tc.ResultPreedit)
			}
			if d.TextLengths != tc.ResultLengths || d.CharacterInputPending != tc.ResultPending {
				t.Errorf("lengths = %#x, pending = %d, GAME.EXE %#x, %d",
					d.TextLengths, d.CharacterInputPending, tc.ResultLengths, tc.ResultPending)
			}
		})
	}
}
