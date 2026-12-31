package legacy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/things"
	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type originalWeaponGaugeCase struct {
	Maximum, Level int32
	X, Y           int32
	Sequence       uint32
	StampedEvery   int
	Rectangles     int
	Digest         string
	Fraction       *uint32
	PhaseWords     [][2]uint32
}

type originalWeaponTooltipCase struct {
	Name                              string
	Main, Off, Ammo                   []uint32
	BowCache, QuiverCache             uint32
	EndingBowCache, EndingQuiverCache uint32
	Catalog, Text                     string
	FlipSubclass                      bool
}

type weaponHUDOriginal struct {
	ExecutableSHA256 string
	Rows             [][3]uint8
	Gauges           []originalWeaponGaugeCase
	Tooltips         []originalWeaponTooltipCase
}

func readWeaponHUDOriginal(t *testing.T) weaponHUDOriginal {
	t.Helper()
	data, err := os.ReadFile("testdata/weapon_hud_original_4710b0_471250.json")
	if err != nil {
		t.Fatal(err)
	}
	var reference weaponHUDOriginal
	if err := json.Unmarshal(data, &reference); err != nil {
		t.Fatal(err)
	}
	if reference.ExecutableSHA256 != "0040e2c0683b4d73a5fb976e400d5087dca680df2b195c9e27f8edbda2d4974a" ||
		len(reference.Rows) != weaponChargeRowCount || len(reference.Gauges) != 265 || len(reference.Tooltips) != 9 {
		t.Fatal("unexpected GAME.EXE weapon HUD reference")
	}
	return reference
}

type originalWeaponGaugeRenderer struct {
	Render2
	data           noxrender.RenderData
	stream         []byte
	unsignedOrigin bool
	wrongAlpha     bool
}

func (r *originalWeaponGaugeRenderer) Data() *noxrender.RenderData { return &r.data }

func (r *originalWeaponGaugeRenderer) DrawRectFilledOpaquePacked(x, y, width, height int, color uint32) {
	r.unsignedOrigin = r.unsignedOrigin || x != int(int32(x)) || y != int(int32(y))
	r.wrongAlpha = r.wrongAlpha || !r.data.IsAlphaEnabled()
	for _, value := range [...]uint32{uint32(x), uint32(y), uint32(width), uint32(height), color} {
		r.stream = binary.LittleEndian.AppendUint32(r.stream, value)
	}
}

type originalWeaponGaugeClient struct {
	Client
	render     *originalWeaponGaugeRenderer
	sequence   uint
	onSequence func()
}

func (c *originalWeaponGaugeClient) R2() Render2 { return c.render }

func (c *originalWeaponGaugeClient) GetInputSeq() uint {
	if c.onSequence != nil {
		c.onSequence()
	}
	return c.sequence
}

func TestWeaponChargeInvalidatedDuringInput471315(t *testing.T) {
	// 00471315 divides by the maximum reloaded after the input callback.
	// Q84 stops just this draw if the meter changed to a nonpositive value.
	meter := &clientTubeMeters[0]
	oldMeter, oldClient := *meter, GetClient
	t.Cleanup(func() { *meter, GetClient = oldMeter, oldClient })
	front := &originalWeaponGaugeClient{render: &originalWeaponGaugeRenderer{}}
	GetClient = func() Client { return front }
	for _, maximum := range []uint32{0, 0xffffffff} {
		*meter = clientTubeRecord{current: 1, maximum: 2}
		calls := 0
		front.onSequence = func() {
			calls++
			meter.maximum = maximum
		}
		if result := drawWeaponCharges_471250(new(gui.Window), nil); result != 1 || calls != 1 ||
			len(front.render.stream) != 0 || front.render.data.IsAlphaEnabled() {
			t.Fatalf("maximum %#x: draw=%d, callbacks=%d, rendered %d bytes", maximum, result, calls, len(front.render.stream))
		}
	}
}

func TestWeaponChargeRowsMatchGAMEEXE_471250(t *testing.T) {
	reference := readWeaponHUDOriginal(t)
	meter := &clientTubeMeters[0]
	rows := weaponChargeGaugeRows_5AB1C0()
	oldMeter, oldRows, oldClient := *meter, *rows, GetClient
	t.Cleanup(func() { *meter, *rows, GetClient = oldMeter, oldRows, oldClient })
	front := &originalWeaponGaugeClient{render: &originalWeaponGaugeRenderer{}}
	GetClient = func() Client { return front }
	win := new(gui.Window)
	for i, tc := range reference.Gauges {
		t.Run(fmt.Sprintf("%03d-%d-of-%d", i, tc.Level, tc.Maximum), func(t *testing.T) {
			if tc.Fraction != nil {
				_, _, fraction := weaponChargeLayout_47130C(tc.Maximum)
				if bits := math.Float32bits(fraction); bits != *tc.Fraction {
					t.Errorf("fraction = %08x, GAME.EXE = %08x", bits, *tc.Fraction)
				}
				phase := weaponChargePhaseSeed_471334
				for cell, original := range tc.PhaseWords {
					phase, _ = advanceWeaponChargePhase_471381(phase, fraction, 1)
					if bits := math.Float32bits(phase); bits != original[1] {
						t.Errorf("phase after cell %d = %08x, GAME.EXE = %08x", cell, bits, original[1])
					}
				}
			}
			for row, shape := range reference.Rows {
				rows[row] = weaponChargeGaugeRow{x: shape[0], y: shape[1], width: shape[2]}
				if tc.StampedEvery != 0 && row%tc.StampedEvery == 0 {
					rows[row].lastInputSequence = tc.Sequence
				}
			}
			*meter = clientTubeRecord{current: uint32(tc.Level), maximum: uint32(tc.Maximum), color: 0x03e0001f, shadow: 0x0a00180c}
			front.sequence = uint(tc.Sequence)
			*front.render = originalWeaponGaugeRenderer{stream: front.render.stream[:0]}
			win.SetPos(image.Pt(int(tc.X), int(tc.Y)))
			if result := drawWeaponCharges_471250(win, nil); result != 1 {
				t.Fatalf("draw returned %d, GAME.EXE returned 1", result)
			}
			if digest := fmt.Sprintf("%x", sha256.Sum256(front.render.stream)); digest != tc.Digest || len(front.render.stream) != 20*tc.Rectangles {
				t.Errorf("rendered %d rectangles, digest %s, GAME.EXE = %d/%s", len(front.render.stream)/20, digest, tc.Rectangles, tc.Digest)
			}
			if front.render.unsignedOrigin || front.render.wrongAlpha || front.render.data.IsAlphaEnabled() {
				t.Errorf("drawing diverged from original coordinates or alpha: wide=%t opaque draw=%t active at return=%t",
					front.render.unsignedOrigin, front.render.wrongAlpha, front.render.data.IsAlphaEnabled())
			}
		})
	}
}

func TestEquippedWeaponTooltipMatchesGAMEEXE_4710B0(t *testing.T) {
	reference := readWeaponHUDOriginal(t)
	catalog := strman.New()
	world := useLocalizedVariantTestCatalog(t, catalog)
	world.FreeObjectTypes()
	t.Cleanup(world.FreeObjectTypes)
	loaded := weaponHUDTestCatalog(t, `{"lang":0,"entries":[{"id":"guimeter.c:ToolTipCurWeapon","vals":[{"str":"Current Weapon"}]},
		{"id":"guimeter.c:ToolTipCharges","vals":[{"str":"Charges"}]}]}`)
	missing := weaponHUDTestCatalog(t, `{"lang":0,"entries":[]}`)
	unloaded := strman.New()
	for _, name := range []string{"HUDTestDummy", "Quiver"} {
		if err := world.Types.ReadObjectType(&things.Thing{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	front := &client.Client{Server: world, GUI: gui.New(nil)}
	t.Cleanup(front.GUI.DestroyAll)
	front.Things.Nox_things_free_44C580_B()
	t.Cleanup(front.Things.Nox_things_free_44C580_B)
	data, free := alloc.CloneSlice([]byte{3, 'B', 'o', 'w', 0})
	t.Cleanup(free)
	file := binfile.NewMemFile(unsafe.Pointer(&data[0]), len(data))
	err := front.Things.ReadType(file, nil)
	file.Free()
	if err != nil {
		t.Fatal(err)
	}
	bowID, quiverID := uint32(front.Things.IndByID("Bow")), uint32(world.Types.IndByID("Quiver"))
	if bowID == 0 || quiverID == 0 || bowID == quiverID {
		t.Fatalf("test type indices = Bow %d, Quiver %d", bowID, quiverID)
	}
	nativeType := func(id uint32) uint32 {
		switch id {
		case 41:
			return bowID
		case 77:
			return quiverID
		default:
			return id
		}
	}
	// The oracle uses the original address for the Bow and Quiver caches.
	bowCache := memmap.PtrUint32(0x5D4594, inventoryBowTypeOffset_6D806C)
	quiverCache := memmap.PtrUint32(0x5D4594, quiverTooltipTypeOffset_6DFFF8)
	cursor := cursorTooltipBuffer_6E0178()
	scratch := memmap.PtrT[[128]uint16](0x5D4594, equippedWeaponTooltipOffset_6DEF14)
	oldBow, oldQuiver, oldCursor, oldScratch := *bowCache, *quiverCache, *cursor, *scratch
	oldClient, oldEquipment, oldFactory := GetClient, inventoryOwner.equipped, clientItemTooltipDepsFactory_4BF050
	t.Cleanup(func() {
		*bowCache, *quiverCache, *cursor, *scratch = oldBow, oldQuiver, oldCursor, oldScratch
		GetClient, inventoryOwner.equipped, clientItemTooltipDepsFactory_4BF050 = oldClient, oldEquipment, oldFactory
	})
	GetClient = func() Client { return clientMeterWindowTestClient{front: front} }
	for _, tc := range reference.Tooltips {
		t.Run(tc.Name, func(t *testing.T) {
			switch tc.Catalog {
			case "loaded":
				catalog.ReplaceWith(loaded)
			case "missing":
				catalog.ReplaceWith(missing)
			case "unloaded":
				catalog.ReplaceWith(unloaded)
			default:
				t.Fatalf("unknown original catalog state %q", tc.Catalog)
			}
			*bowCache, *quiverCache = nativeType(tc.BowCache), nativeType(tc.QuiverCache)
			names := make(map[uint32]string)
			item := func(data []uint32, name string) *client.Drawable {
				if len(data) == 0 {
					return nil
				}
				drawable := &client.Drawable{TypeIDVal: nativeType(data[0]), ObjSubClass: object.SubClass(data[1])}
				names[drawable.TypeIDVal] = name
				if len(data) == 3 {
					drawable.NextDrawable = &client.Drawable{TypeIDVal: nativeType(data[2]), ObjSubClass: object.SubClass(object.WeaponBow)}
					names[drawable.NextDrawable.TypeIDVal] = "tail"
				}
				return drawable
			}
			main := item(tc.Main, "selected")
			inventoryOwner.equipped = [9]*client.Drawable{0: item(tc.Ammo, "quiver"), 7: main, 8: item(tc.Off, "offhand")}
			deps := oldFactory()
			deps.prettyName = func(id uint32) *uint16 {
				if tc.FlipSubclass && id == main.TypeIDVal {
					main.ObjSubClass = object.SubClass(object.WeaponBow)
				}
				return alloc.InternCString16(names[id])
			}
			clientItemTooltipDepsFactory_4BF050 = func() clientItemTooltipDeps_4BF050 { return deps }
			if result := equippedWeaponMeterTooltip_4710B0(); result != 1 {
				t.Errorf("tooltip returned %d, GAME.EXE returned 1", result)
			}
			if got := alloc.GoString16(&cursor[0]); got != tc.Text {
				t.Errorf("tooltip = %q, GAME.EXE = %q", got, tc.Text)
			}
			if *bowCache != nativeType(tc.EndingBowCache) || *quiverCache != nativeType(tc.EndingQuiverCache) {
				t.Errorf("Bow/Quiver cache = %d/%d, GAME.EXE selects %d/%d", *bowCache, *quiverCache, nativeType(tc.EndingBowCache), nativeType(tc.EndingQuiverCache))
			}
		})
	}
	for _, mode := range []struct {
		catalog *strman.StringManager
		text    string
	}{
		{loaded, "Charges"},
		{missing, "ToolTipCharges"},
		{unloaded, "***FATAL*** String Manager failed to initilaized properly"},
	} {
		catalog.ReplaceWith(mode.catalog)
		win := createMeterWindow(nil, gui.StatusEnabled, 0, 0, 20, 20, weaponChargesTube, clientMeterCallbacks{}, nil, nil, "ToolTipCharges")
		if win == nil {
			t.Fatal("failed to create the weapon charge window")
		}
		if got := win.DrawData().Tooltip(); got != mode.text {
			t.Errorf("charge caption = %q, want %q", got, mode.text)
		}
	}
}

func weaponHUDTestCatalog(t *testing.T, data string) *strman.StringManager {
	t.Helper()
	path := filepath.Join(t.TempDir(), "meter.csf.json")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	sm := strman.New()
	if err := sm.ReadJSON(path); err != nil {
		t.Fatal(err)
	}
	return sm
}
