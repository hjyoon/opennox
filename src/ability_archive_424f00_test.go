package opennox

import (
	"encoding/binary"
	"errors"
	"io"
	"testing"
	"unsafe"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestAbilityArchiveDefinition_424F00(t *testing.T) {
	if noxflags.HasGame(noxflags.GameClient) {
		noxflags.UnsetGame(noxflags.GameClient)
		t.Cleanup(func() { noxflags.SetGame(noxflags.GameClient) })
	}
	const ability = server.AbilityBerserk
	const name = "ABILITY_BERSERKER_CHARGE"
	for _, suffix := range []string{"", "\x00ignored"} {
		label := "counted names"
		if suffix != "" {
			label = "embedded NUL in counted names"
		}
		t.Run(label, func(t *testing.T) {
			var abilities serverAbilities
			abilities.Init(nil)
			oldIcon := new(noxrender.Image)
			abilities.defs[ability] = AbilityDef{
				cooldown: 175, activeDuration: 83,
				normalIcon: oldIcon, highlightedIcon: oldIcon, alternateIcon: oldIcon,
			}
			wire := append([]byte{byte(len(name + suffix))}, name+suffix...)
			wire = append(wire, 0xA5) // Signed flags.
			wire = binary.LittleEndian.AppendUint32(wire, 31)
			wire = binary.LittleEndian.AppendUint32(wire, 0xFFFFFFFF)
			wire = append(wire, 3, byte(len("ability.pcx"+suffix)))
			wire = append(wire, "ability.pcx"+suffix...)
			wire = binary.LittleEndian.AppendUint32(wire, 0)
			nameID, descriptionID := "ability:Name"+suffix, "ability:Description"+suffix
			wire = append(wire, byte(len(nameID)))
			wire = append(wire, nameID...)
			wire = binary.LittleEndian.AppendUint16(wire, uint16(len(descriptionID)))
			wire = append(wire, descriptionID...)
			for _, soundName := range []string{"berserkerChargeInvoke", "BerserkerChargeOn", "BerserkerChargeOff"} {
				wire = append(wire, byte(len(soundName+suffix)))
				wire = append(wire, soundName+suffix...)
			}
			data, _ := alloc.CloneSlice(wire)
			file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
			defer file.Free()
			if err := abilities.readAbilityDefinition_424F00(file); err != nil {
				t.Fatal(err)
			}
			want := AbilityDef{
				nameID: "ability:Name", descID: "ability:Description",
				cooldown: 175, activeDuration: 83, enabled: 1, loaded: 1, flags: -91,
				invokeSound: sound.SoundBerserkerChargeInvoke, activationSound: sound.SoundBerserkerChargeOn,
				deactivationSound: sound.SoundBerserkerChargeOff,
			}
			if got := abilities.defs[ability]; got != want {
				t.Fatalf("ability definition = %+v, want %+v", got, want)
			}
			if offset, ok := file.CheckedOffset(); !ok || offset != len(wire) {
				t.Fatalf("file offset = %d, valid = %t, want %d", offset, ok, len(wire))
			}
		})
	}

	t.Run("short icon index", func(t *testing.T) {
		var abilities serverAbilities
		abilities.Init(nil)
		wire := append([]byte{byte(len(name))}, name...)
		wire = append(wire, 0xA5, 0x12, 0x34)
		data, _ := alloc.CloneSlice(wire)
		file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
		defer file.Free()
		if err := abilities.readAbilityDefinition_424F00(file); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("read truncated icon: %v, want unexpected EOF", err)
		}
		if got := abilities.defs[ability].loaded; got != 0 {
			t.Fatalf("incomplete definition has loaded flag %d", got)
		}
	})
}
