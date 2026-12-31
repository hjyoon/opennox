package opennox

import (
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/noxrender"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

func TestAbilityDisplayName_425290(t *testing.T) {
	sm := strman.New()
	path := filepath.Join(t.TempDir(), "abilities.json")
	if err := os.WriteFile(path, []byte(`{"entries":[
		{"id":"skill:A","vals":[{"str":"Charge"}]},
		{"id":"skill:B","vals":[{"str":"돌진"}]},
		{"id":"skill:C","vals":[{"str":"Tread 😀"}]}
	]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	world := NewServer(nil, nil, sm)
	t.Cleanup(world.Close)
	a := &world.abilities
	for i, name := range []strman.ID{"skill:A", "skill:A", "skill:B", "skill:A", "skill:C"} {
		a.defs[i+1] = AbilityDef{nameID: name, loaded: 2}
	}
	a.defs[1].loaded = 0
	for _, tc := range []struct {
		label string
		want  server.Ability
	}{
		{"Charge", 2}, {"charge", 0}, {"CHARGE", 0}, {"Charge\x00suffix", 2},
		{"돌진", 3}, {"Tread 😀", 5}, {"Tread", 0}, {"", 0}, {"Unknown", 0},
	} {
		if got := a.findLoadedAbilityByDisplayName_425290(tc.label); got != tc.want {
			t.Errorf("%q: ability %d, want %d", tc.label, got, tc.want)
		}
	}
	a.defs[1].loaded = 1
	if got := a.findLoadedAbilityByDisplayName_425290("Charge"); got != 1 {
		t.Fatalf("first loaded duplicate = %d", got)
	}
}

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
