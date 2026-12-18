package legacy

import (
	"encoding/binary"
	"testing"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestRefreshGameSettingsPackedComparison4161E0(t *testing.T) {
	const mapName, serverName = "bludeath", "Original Room"
	const mode = uint16(noxflags.GameModeArena | noxflags.GameClanLadder)
	fullMask := [4]byte{0xff, 0x80, 0x7f, 0xff}
	lessMask := [4]byte{0xff, 0x80, 0x7f, 0xfb}
	tests := []struct {
		name          string
		beforeMask    [4]byte
		gameMask      [4]byte
		beforeScore   uint16
		scoreReplies  [2]uint16
		initialDirty  uint32
		host          bool
		wantMask      [4]byte
		wantScore     uint16
		wantDirty     uint32
		wantScoreRead int
	}{
		{"unchanged full-width weapon bytes", fullMask, fullMask, 20, [2]uint16{20, 20}, 0, true, fullMask, 20, 0, 1},
		{"unchanged full-width score limit", lessMask, lessMask, 32768, [2]uint16{32768, 32768}, 0, true, lessMask, 32768, 0, 1},
		{"unchanged rules preserve pending updates", fullMask, fullMask, 65535, [2]uint16{65535, 65535}, 0x80000001, true, fullMask, 65535, 0x80000001, 1},
		{"one changed weapon bit", fullMask, lessMask, 20, [2]uint16{20, 20}, 0, true, lessMask, 20, 1, 1},
		{"changed score uses second read", fullMask, fullMask, 32767, [2]uint16{32768, 65535}, 0, true, fullMask, 65535, 1, 2},
		{"remote client retains weapon mask", fullMask, lessMask, 20, [2]uint16{20, 20}, 0, false, fullMask, 20, 0, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var live [256]byte
			copy(live[:server.SettingsMapNameSize], mapName)
			copy(live[server.SettingsMapNameSize:server.SettingsSpellMaskOffset], serverName)
			copy(live[server.SettingsWeaponMaskOffset:server.SettingsArmorMaskOffset], tt.beforeMask[:])
			binary.LittleEndian.PutUint16(live[server.SettingsModeFlagsOffset:], mode)
			binary.LittleEndian.PutUint16(live[server.SettingsScoreLimitOffset:], tt.beforeScore)
			dirty, scoreReads := tt.initialDirty, 0

			restore := pushGameSettingsNativeObserver4161E0(&gameSettingsNativeObserver4161E0{
				Region: unsafe.Pointer(&live[0]),
				Dirty:  unsafe.Pointer(&dirty),
				Word: func(service int, argument int32) (uint32, bool) {
					switch service {
					case gameSettingsFlags4161E0:
						return uint32(mode), true
					case gameSettingsGameData4161E0:
						if argument != int32(mode) {
							t.Errorf("score mode argument = %#x, want %#x", argument, mode)
						}
						value := tt.scoreReplies[min(scoreReads, 1)]
						scoreReads++
						return uint32(int32(int16(value))), true
					case gameSettingsModeByte4161E0:
						if argument != int32(mode) {
							t.Errorf("time mode argument = %#x, want %#x", argument, mode)
						}
					case gameSettingsCheckFlag4161E0:
						if tt.host {
							return 1, true
						}
					}
					return 0, true
				},
				Fill: func(service int, output []byte) bool {
					if service == gameSettingsWeaponMask4161E0 {
						copy(output, tt.gameMask[:])
					}
					return true
				},
				String: func(service int) (unsafe.Pointer, bool) {
					if service == gameSettingsServerName4161E0 {
						return unsafe.Pointer(alloc.InternCString(serverName)), true
					}
					return unsafe.Pointer(alloc.InternCString(mapName)), true
				},
			})
			defer restore()

			result := refreshGameSettings_4161E0()
			if uint32(result) != tt.wantDirty || dirty != tt.wantDirty {
				t.Errorf("result and dirty flag = %#x and %#x, want both %#x", uint32(result), dirty, tt.wantDirty)
			}
			if got := [4]byte(live[server.SettingsWeaponMaskOffset:server.SettingsArmorMaskOffset]); got != tt.wantMask {
				t.Errorf("weapon mask = %x, want %x", got, tt.wantMask)
			}
			if got := binary.LittleEndian.Uint16(live[server.SettingsScoreLimitOffset:]); got != tt.wantScore || scoreReads != tt.wantScoreRead {
				t.Errorf("score and lookup count = %#x and %d, want %#x and %d", got, scoreReads, tt.wantScore, tt.wantScoreRead)
			}
		})
	}
}
