package opennox

import (
	"bytes"
	"encoding/binary"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy"
)

func TestGameSettingsRecordPE32IndexKeepsFullWord(t *testing.T) {
	oldIndex := legacy.ActiveGameSettingsIndex_416580()
	t.Cleanup(func() { legacy.SetActiveGameSettingsIndex_62F17C(oldIndex) })
	// The original 58-byte multiplication drops the high bit of 0x80000001.
	index := int32(-2147483647)
	want := gameSettingsRecord_416590(1)
	if selected := selectGameSettingsRecord_4165D0(int(index)); selected != want ||
		activeGameSettingsRecord_4165B0() != want || legacy.ActiveGameSettingsIndex_416580() != index {
		t.Fatalf("selected %p, active %p, index %#x, want record %p and index %#x",
			selected, activeGameSettingsRecord_4165B0(), uint32(legacy.ActiveGameSettingsIndex_416580()), want, uint32(index))
	}
}

func TestDedicatedHostSettingsPackedNativeCopyAndSelection(t *testing.T) {
	consoleCommandTestFlags(t)
	const size = 3 * 58
	raw := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380)), size)
	before, oldIndex := bytes.Clone(raw), legacy.ActiveGameSettingsIndex_416580()
	t.Cleanup(func() { copy(raw, before); legacy.SetActiveGameSettingsIndex_62F17C(oldIndex) })
	for _, initial := range []int32{0, 1, 2, -1} {
		for _, pattern := range []byte{0, 0x5a, 0xff} {
			for _, mode := range []noxflags.GameFlag{noxflags.GameModeChat, noxflags.GameModeCTF, noxflags.GameModeKOTR, noxflags.GameModeQuest} {
				for i := range raw {
					raw[i] = pattern ^ byte(i*13)
				}
				legacy.SetActiveGameSettingsIndex_62F17C(initial)
				noxflags.ResetGame()
				noxflags.SetGame(noxflags.GameHost | noxflags.GameOnline | mode)
				noxflags.SetEngine(noxflags.EngineNoRendering)
				game, engine := noxflags.GetGame(), noxflags.GetEngine()
				guard := bytes.Clone(raw[116:])
				calls := 0
				initDedicatedHostSettings(func() {
					calls++
					if legacy.ActiveGameSettingsIndex_416580() != 0 || activeGameSettingsRecord_4165B0() != gameSettingsRecord_416590(0) {
						t.Fatal("refresh did not see active slot0")
					}
					// The declared refresh service writes all58 bytes, including the
					// last two bytes that a padded60-byte Go assignment would overrun.
					for i := 0; i < 58; i++ {
						raw[i] = pattern ^ byte(i*17+7)
					}
					binary.LittleEndian.PutUint16(raw[52:], uint16(mode))
				})
				if calls != 1 || legacy.ActiveGameSettingsIndex_416580() != 1 || activeGameSettingsRecord_4165B0() != gameSettingsRecord_416590(1) {
					t.Fatal("dedicated settings not refreshed/copied/selected once")
				}
				if !bytes.Equal(raw[:58], raw[58:116]) || !bytes.Equal(raw[116:], guard) {
					t.Fatal("native packed copy did not preserve exact58-byte boundary")
				}
				if noxflags.GetGame() != game || noxflags.GetEngine() != engine {
					t.Fatal("settings selection changed gameplay or engine flags")
				}
			}
		}
	}
	t.Log("actual packed C copy/native selection: 48 initial-index/mode/guard conditions")
}

func TestDedicatedHostSettingsRefreshFaultKeepsOriginalOrdering(t *testing.T) {
	raw := unsafe.Slice((*byte)(memmap.PtrOff(0x5D4594, 371380)), 116)
	before, oldIndex := bytes.Clone(raw), legacy.ActiveGameSettingsIndex_416580()
	t.Cleanup(func() { copy(raw, before); legacy.SetActiveGameSettingsIndex_62F17C(oldIndex) })
	for i := range raw {
		raw[i] = byte(i ^ 0x5a)
	}
	destination := bytes.Clone(raw[58:])
	legacy.SetActiveGameSettingsIndex_62F17C(1)
	var caught any
	func() {
		defer func() { caught = recover() }()
		initDedicatedHostSettings(func() {
			if legacy.ActiveGameSettingsIndex_416580() != 0 {
				t.Fatal("refresh was called before selecting slot0")
			}
			panic("controlled refresh fault")
		})
	}()
	if caught != "controlled refresh fault" || legacy.ActiveGameSettingsIndex_416580() != 0 || !bytes.Equal(raw[58:], destination) {
		t.Fatal("failed refresh still copied or selected slot1")
	}
}
