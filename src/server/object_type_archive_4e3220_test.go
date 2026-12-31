package server

import (
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"math"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/spell"
	"github.com/opennox/libs/things"

	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/internal/binfile"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func TestReadObjectTypeRecordNativeAttributes(t *testing.T) {
	var definitions serverObjTypes
	definitions.init(slog.Default())
	definitions.Free()
	t.Cleanup(definitions.Free)
	record := objectTypeRecordText("ArchiveFixture", "WEIGHT = 0", "MASS = 1.4",
		"HEALTH = -2", "CARRYCAPACITY = -1", "EXPERIENCE = 1.4", "MATERIAL = WOOD  MASS = 4",
		"EXTENT = BOX 20 10", "EXTENT = CIRCLE 1.4", "DRAW", "StaticDraw")
	record = append(record, make([]byte, (8-len(record)%8)%8)...)
	record = binary.LittleEndian.AppendUint64(record, 5)
	// The original server skips this client drawing payload at 00536084.
	record = append(record, 255, 255, 255, 255, 255)
	record = append(record, objectTypeRecordText("WORTH = -345")...)
	record = append(record, 0)
	const nextTag = 0x54484E47
	record = binary.LittleEndian.AppendUint32(record, nextTag)
	file := objectTypeRecordFile(t, record)
	if err := definitions.ReadObjectTypeRecord(file); err != nil {
		t.Fatal(err)
	}
	if tag := file.ReadU32(); tag != nextTag {
		t.Fatalf("next tag = %#x, want %#x", tag, nextTag)
	}
	typ := definitions.ByInd(1)
	if typ == nil || typ.ID() != "ArchiveFixture" || typ.Ind2() != 1 {
		t.Fatalf("type = %v", typ)
	}
	if typ.Weight != 0 || typ.CarryCap != 0xffff || typ.Material() != 0 || typ.Worth != -345 {
		t.Fatalf("weight=%d carry=%d material=%#x worth=%d", typ.Weight, typ.CarryCap, typ.Material(), typ.Worth)
	}
	if mass, xp := math.Float32bits(typ.Mass), math.Float32bits(typ.Experience); mass != 0x415fffff || xp != 0x3fb33333 {
		t.Fatalf("mass=%#x experience=%#x", mass, xp)
	}
	if typ.Health() == nil || typ.Health().Cur != 0xfffe || typ.Health().Max != 0xfffe {
		t.Fatalf("health = %+v", typ.Health())
	}
	if typ.Shape.Kind != ShapeKindCircle || typ.Shape.Circle.Radius != 1.4 || typ.Shape.Box.Width != 20 || typ.Shape.Box.Height != 10 {
		t.Fatalf("shape = %+v", typ.Shape)
	}
}

func TestReadObjectTypeRecordASCIIMaterial_535BE0(t *testing.T) {
	var definitions serverObjTypes
	definitions.init(slog.Default())
	definitions.Free()
	t.Cleanup(definitions.Free)
	record := append(objectTypeRecordText("ArchiveMaterialFixture", "MATERIAL = ſTONE+mEtAl+ſNOW"), 0)
	if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
		t.Fatal(err)
	}
	typ := definitions.ByInd(1)
	if typ == nil {
		t.Fatal("archive did not publish the object type")
	}
	if got := typ.Material(); got != object.MaterialMetal {
		t.Errorf("material = %#x, want %#x", uint32(got), uint32(object.MaterialMetal))
	}
}

func TestReadObjectTypeRecordDiscardsUnterminatedDefinition(t *testing.T) {
	var definitions serverObjTypes
	definitions.init(slog.Default())
	definitions.Free()
	t.Cleanup(definitions.Free)
	record := objectTypeRecordText("Unterminated", "HEALTH = 22")
	if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("error = %v", err)
	}
	if definitions.ByID("Unterminated") != nil || definitions.Count() != 1 || definitions.crc != 0 {
		t.Fatalf("unfinished definition published, count=%d checksum=%#x", definitions.Count(), definitions.crc)
	}
	record = append(objectTypeRecordText("Retried"), 0)
	if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
		t.Fatal(err)
	}
	if ind := definitions.IndByID("Retried"); ind != 1 {
		t.Fatalf("retried index = %d, want 1", ind)
	}
}

func TestReadObjectTypeRecordDamageCallbackNames(t *testing.T) {
	const damageName, soundName = "ArchiveDamageFixture", "ArchiveDamageSoundFixture"
	damage, sound := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	RegisterObjectDamage(damageName, damage)
	RegisterObjectDamageSound(soundName, sound)
	t.Cleanup(func() {
		delete(damageFuncs, damageName)
		delete(damageSoundFuncs, soundName)
	})

	for _, test := range []struct {
		attribute string
		wantError string
	}{
		{"DAMAGE = MissingDamageHandler", "unknown damage callback"},
		{"DAMAGESOUND = MissingDamageSoundHandler", "unknown damage sound callback"},
		{"DAMAGESOUND = \t", "missing callback name"},
		{"DAMAGE = " + damageName + "\u00a0extra", "unknown damage callback"},
	} {
		t.Run(test.attribute, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			record := append(objectTypeRecordText("DamageBinding", test.attribute), 0)
			err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record))
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want %q", err, test.wantError)
			}
			if definitions.ByID("DamageBinding") != nil || definitions.Count() != 1 {
				t.Fatal("definition with an invalid callback was published")
			}
			record = append(objectTypeRecordText("DamageBinding", "DAMAGE = "+damageName+" extra", "DAMAGESOUND = "+soundName), 0)
			if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
				t.Fatal(err)
			}
			typ := definitions.ByInd(1)
			if typ == nil || typ.Damage != damage || typ.DamageSound != sound {
				t.Fatalf("registered callbacks were not installed: %v", typ)
			}
		})
	}
}

func TestReadObjectTypeRecordRejectsMissingDimensions(t *testing.T) {
	for _, line := range []string{"ZSIZE = 8", "EXTENT = BOX 9", "EXTENT = CIRCLE"} {
		t.Run(line, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			record := append(objectTypeRecordText("BrokenShape", "ZSIZE = 1 4", "EXTENT = BOX 12 15", line, "HEALTH = 37"), 0)
			file := objectTypeRecordFile(t, record)
			if err := definitions.ReadObjectTypeRecord(file); err == nil || definitions.ByID("BrokenShape") != nil {
				t.Fatalf("expected a rejected definition, got %v", err)
			}
			if next, err := file.ReadString8(); err != nil || next != "HEALTH = 37" {
				t.Fatalf("next attribute = %q, %v", next, err)
			}
		})
	}
}

func TestReadObjectTypeRecordMissingCallbackName(t *testing.T) {
	for _, kind := range []string{"CREATE", "XFER", "USE", "INIT", "UPDATE"} {
		t.Run(kind, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			record := append(objectTypeRecordText("MissingCallback", kind+" = \r\t\n "), 0)
			err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record))
			if err == nil || !strings.Contains(err.Error(), "missing callback name") || definitions.ByID("MissingCallback") != nil {
				t.Fatalf("empty %s name: expected a rejected definition, got %v", kind, err)
			}
		})
	}
}

func TestReadObjectTypeRecordCreateAndTransferCallbackNames(t *testing.T) {
	const transferName = "ArchiveTransferFixture"
	playerCreate, _ := ObjectCreateHandler("PlayerCreate")
	transfer := unsafe.Pointer(new(byte))
	RegisterObjectXfer(transferName, transfer)
	t.Cleanup(func() { delete(xferFuncs, transferName) })

	for _, test := range []struct {
		name         string
		attributes   []string
		wantCreate   unsafe.Pointer
		wantTransfer unsafe.Pointer
		wantError    string
	}{
		{name: "unregistered create", attributes: []string{"CREATE = UnknownHandler"}},
		{name: "unregistered create after registered", attributes: []string{"CREATE = PlayerCreate\textra", "CREATE = playercreate"}, wantCreate: playerCreate},
		{name: "explicitly clear create", attributes: []string{"CREATE = PlayerCreate", "CREATE = NoCreate"}},
		{name: "nonbreaking space in create name", attributes: []string{"CREATE = PlayerCreate\u00a0extra"}},
		{name: "registered transfer", attributes: []string{"XFER = " + transferName + "\textra"}, wantTransfer: transfer},
		{name: "unregistered transfer", attributes: []string{"XFER = UnknownHandler"}, wantError: "unsupported xfer"},
		{name: "nonbreaking space in transfer name", attributes: []string{"XFER = " + transferName + "\u00a0extra"}, wantError: "unsupported xfer"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			lines := append([]string{"ArchiveCreateTransfer"}, test.attributes...)
			record := append(objectTypeRecordText(lines...), 0)
			err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record))
			if test.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantError) {
					t.Fatalf("error = %v, want %q", err, test.wantError)
				}
				if definitions.ByID("ArchiveCreateTransfer") != nil {
					t.Fatal("definition with an invalid transfer callback was published")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if typ := definitions.ByInd(1); typ == nil || typ.Create != test.wantCreate ||
				test.wantTransfer != nil && typ.Xfer != test.wantTransfer {
				t.Fatalf("callback binding mismatch: %v", typ)
			}
		})
	}
}

func TestReadObjectTypeRecordCollisionAndDeathCallbackNames(t *testing.T) {
	const collideName, deathName = "ArchiveCollisionFixture", "ArchiveDeathFixture"
	collide, death := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	RegisterObjectCollide(collideName, collide, 0)
	RegisterObjectDeath(deathName, death, 0)
	t.Cleanup(func() {
		delete(collideFuncs, collideName)
		delete(deathFuncs, deathName)
	})

	for _, test := range []struct {
		attribute string
		wantError string
	}{
		{"COLLIDE = MissingCollisionHandler", "unknown collision callback"},
		{"DIE = MissingDeathHandler", "unknown death callback"},
		{"COLLIDE = nocollide", "unknown collision callback"},
		{"DIE = " + strings.ToLower(deathName), "unknown death callback"},
		{"COLLIDE = " + collideName + "\u00a0extra", "unknown collision callback"},
		{"DIE = " + deathName + "\u00a0extra", "unknown death callback"},
	} {
		t.Run(test.attribute, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			record := append(objectTypeRecordText("CallbackBinding", test.attribute), 0)
			err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record))
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("error = %v, want %q", err, test.wantError)
			}
			if definitions.ByID("CallbackBinding") != nil || definitions.Count() != 1 || definitions.crc != 0 {
				t.Fatal("definition with an invalid callback was published")
			}
			record = append(objectTypeRecordText("CallbackBinding", "COLLIDE = "+collideName+"\tunused", "DIE = "+deathName), 0)
			if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
				t.Fatal(err)
			}
			if typ := definitions.ByInd(1); typ == nil || typ.Collide != collide || typ.Death != death {
				t.Fatalf("registered callbacks were not installed: %v", typ)
			}
		})
	}
}

func TestReadObjectTypeRecordPreservesCollisionAndDeathParserData(t *testing.T) {
	const collideName, deathName, noDataDeathName = "ArchiveCollisionWithData", "ArchiveDeathWithData", "ArchiveDeathWithoutData"
	collide, death, noDataDeath := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	RegisterObjectCollide(collideName, collide, 8)
	RegisterObjectDeath(deathName, death, 132)
	RegisterObjectDeath(noDataDeathName, noDataDeath, 0)
	var collideData, deathData unsafe.Pointer
	const arguments = " \t15\tignored  DAMAGE_FLAME\t"
	RegisterObjectCollideParse(collideName, func(typ *ObjectType, args []string) error {
		if got := strings.Join(args, " "); got != arguments {
			t.Errorf("collision arguments = %q, want %q", got, arguments)
		}
		collideData = typ.CollideData
		return nil
	})
	RegisterObjectDeathParse(deathName, func(typ *ObjectType, args []string) error {
		if got := strings.Join(args, " "); got != arguments {
			t.Errorf("death arguments = %q, want %q", got, arguments)
		}
		deathData = typ.DeathData
		return nil
	})
	t.Cleanup(func() {
		delete(collideFuncs, collideName)
		delete(collideParseFuncs, collideName)
		delete(deathFuncs, deathName)
		delete(deathParseFuncs, deathName)
		delete(deathFuncs, noDataDeathName)
	})

	var definitions serverObjTypes
	definitions.init(slog.Default())
	definitions.Free()
	t.Cleanup(definitions.Free)
	record := append(objectTypeRecordText("CallbackBinding", "COLLIDE = "+collideName+" "+arguments,
		"DIE = "+deathName+" "+arguments, "COLLIDE = NoCollide", "DIE = "+noDataDeathName), 0)
	if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
		t.Fatal(err)
	}
	typ := definitions.ByInd(1)
	if typ == nil || typ.Collide != nil || typ.CollideDataSize != 0 || typ.Death != noDataDeath {
		t.Fatalf("callbacks without data were not installed: %v", typ)
	}
	if collideData == nil || typ.CollideData != collideData || deathData == nil || typ.DeathData != deathData {
		t.Fatal("callback parameter data was discarded")
	}
}

func TestReadObjectTypeRecordUseAttributes(t *testing.T) {
	registrations := map[string]uintptr{
		"ConsumeUse": 4, "ConsumeConfuseUse": 4, "PotionUse": 4, "CastUse": 4, "EnchantUse": 8, "MushroomUse": 0,
	}
	callbacks := make(map[string]unsafe.Pointer, len(registrations))
	for name, size := range registrations {
		callback := unsafe.Pointer(new(byte))
		RegisterObjectUseC(name, callback, size)
		callbacks[name] = callback
	}
	t.Cleanup(func() {
		for name := range registrations {
			delete(useFuncs, name)
		}
	})

	for _, test := range []struct {
		name       string
		attributes []string
		callback   string
		words      []int32
		wantError  bool
	}{
		{name: "consume signed prefix", attributes: []string{"USE = ConsumeUse -7health"}, callback: "ConsumeUse", words: []int32{-7}},
		{name: "confusion consume zero", attributes: []string{"USE = ConsumeConfuseUse unknown"}, callback: "ConsumeConfuseUse", words: []int32{0}},
		{name: "potion DWORD wrap", attributes: []string{"USE = PotionUse\t \t4294967297"}, callback: "PotionUse", words: []int32{1}},
		{name: "known cast", attributes: []string{"USE = CastUse SPELL_FIREBALL"}, callback: "CastUse", words: []int32{int32(spell.SPELL_FIREBALL)}},
		{name: "unknown cast", attributes: []string{"USE = CastUse UNKNOWN_SPELL"}, callback: "CastUse", words: []int32{0}},
		{name: "tab in spell name", attributes: []string{"USE = CastUse SPELL_FIREBALL\tignored"}, callback: "CastUse", words: []int32{0}},
		{name: "enchantment duration prefix", attributes: []string{"USE = EnchantUse ENCHANT_LIGHT 12ticks"},
			callback: "EnchantUse", words: []int32{int32(ENCHANT_LIGHT), 12}},
		{name: "tab in enchantment name", attributes: []string{"USE = EnchantUse ENCHANT_LIGHT\t12"}, wantError: true},
		{name: "missing enchantment duration", attributes: []string{"USE = EnchantUse ENCHANT_LIGHT"}, wantError: true},
		{name: "missing potion amount", attributes: []string{"USE = PotionUse"}, wantError: true},
		{name: "nonbreaking space in handler name", attributes: []string{"USE = PotionUse\u00a014"}},
		{name: "unknown handler after potion", attributes: []string{"USE = PotionUse 20", "USE = UnknownUse"},
			callback: "PotionUse", words: []int32{20}},
		{name: "handler without data after potion", attributes: []string{"USE = PotionUse 20", "USE = MushroomUse"},
			callback: "MushroomUse", words: []int32{20}},
	} {
		t.Run(test.name, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			lines := append([]string{"ArchiveUseBinding"}, test.attributes...)
			record := append(objectTypeRecordText(lines...), 0)
			err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record))
			typ := definitions.ByID("ArchiveUseBinding")
			if test.wantError {
				if err == nil || typ != nil {
					t.Fatalf("invalid USE published an object: error = %v, type = %v", err, typ)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if typ == nil || typ.Use.Ptr != callbacks[test.callback] || typ.UseDataSize != registrations[test.callback] {
				t.Fatalf("unexpected USE binding: %v", typ)
			}
			if len(test.words) == 0 {
				if typ.UseData.Ptr != nil {
					t.Fatal("unexpected USE data")
				}
				return
			}
			if typ.UseData.Ptr == nil {
				t.Fatal("missing USE data")
			}
			if got := unsafe.Slice((*int32)(typ.UseData.Ptr), len(test.words)); !slices.Equal(got, test.words) {
				t.Fatalf("USE data = %v, want %v", got, test.words)
			}
		})
	}
}

func TestReadObjectTypeRecordPickupAndDropAttributes(t *testing.T) {
	audioPickup, defaultPickup := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	audioDrop, defaultDrop := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	RegisterObjectPickupC("AudEventPickup", audioPickup)
	RegisterObjectPickupC("DefaultPickup", defaultPickup)
	RegisterObjectDropC("AudEventDrop", audioDrop)
	RegisterObjectDropC("DefaultDrop", defaultDrop)
	t.Cleanup(func() {
		delete(pickupFuncs, "AudEventPickup")
		delete(pickupFuncs, "DefaultPickup")
		delete(dropFuncs, "AudEventDrop")
		delete(dropFuncs, "DefaultDrop")
	})

	for _, test := range []struct {
		name      string
		lines     []string
		pickup    unsafe.Pointer
		drop      unsafe.Pointer
		wantSound sound.ID
	}{
		{
			name:   "original whitespace and case insensitive sound names",
			lines:  []string{"PICKUP = AudEventPickup\t  aPpLePickup\nignored", "DROP = AudEventDrop\r  aPpLePickup\tignored"},
			pickup: audioPickup, drop: audioDrop, wantSound: sound.SoundApplePickup,
		},
		{
			name: "nonbreaking space stays in handler name",
			lines: []string{"PICKUP = DefaultPickup", "DROP = DefaultDrop",
				"PICKUP = AudEventPickup\u00a0ApplePickup", "DROP = AudEventDrop\u00a0ApplePickup"},
			pickup: defaultPickup, drop: defaultDrop,
		},
		{
			name:   "nonbreaking space stays in sound name",
			lines:  []string{"PICKUP = AudEventPickup ApplePickup\u00a0ignored", "DROP = AudEventDrop ApplePickup\u00a0ignored"},
			pickup: audioPickup, drop: audioDrop,
		},
		{
			name:   "vertical tab stays in sound name",
			lines:  []string{"PICKUP = AudEventPickup \vApplePickup", "DROP = AudEventDrop \vApplePickup"},
			pickup: audioPickup, drop: audioDrop,
		},
		{
			name:   "no sound argument still installs callback",
			lines:  []string{"PICKUP = AudEventPickup \t", "DROP = AudEventDrop"},
			pickup: audioPickup, drop: audioDrop,
		},
		{
			name: "handler name is case sensitive and previous sound row stays",
			lines: []string{"PICKUP = AudEventPickup ApplePickup", "DROP = AudEventDrop ApplePickup",
				"PICKUP = defaultpickup", "DROP = defaultdrop"},
			pickup: audioPickup, drop: audioDrop, wantSound: sound.SoundApplePickup,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			lines := append([]string{"ArchivePickupDropBinding"}, test.lines...)
			record := append(objectTypeRecordText(lines...), 0)
			if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
				t.Fatal(err)
			}
			typ := definitions.ByID("ArchivePickupDropBinding")
			if typ == nil || typ.Pickup.Ptr != test.pickup || typ.Drop.Ptr != test.drop {
				t.Fatalf("unexpected PICKUP and DROP bindings: %v", typ)
			}
			wantEntry := test.wantSound != sound.SoundNone
			if got, ok := definitions.pickupSoundTable.first(typ.ind); ok != wantEntry || sound.ID(got) != test.wantSound {
				t.Errorf("pickup sound = %d/%t, want %d/%t", got, ok, test.wantSound, wantEntry)
			}
			if got, ok := definitions.dropSoundTable.first(typ.ind); ok != wantEntry || sound.ID(got) != test.wantSound {
				t.Errorf("drop sound = %d/%t, want %d/%t", got, ok, test.wantSound, wantEntry)
			}
		})
	}
}

func TestReadObjectTypeRecordInitAndUpdateAttributes(t *testing.T) {
	const updateName = "ArchiveUpdateArgumentFixture"
	initCallback, updateCallback := unsafe.Pointer(new(byte)), unsafe.Pointer(new(byte))
	RegisterObjectInit("DirectionInit", initCallback, unsafe.Sizeof(DirectionInitData{}))
	RegisterObjectUpdate(updateName, updateCallback, 4)
	var argumentText string
	RegisterObjectUpdateParse(updateName, func(typ *ObjectType, args []string) error {
		argumentText = strings.Join(args, " ")
		*(*uint32)(typ.UpdateData) = 91
		return nil
	})
	t.Cleanup(func() {
		delete(initFuncs, "DirectionInit")
		delete(updateFuncs, updateName)
		delete(updateParseFuncs, updateName)
		delete(updateDataLayouts, updateCallback)
	})

	for _, test := range []struct {
		name     string
		tail     []string
		disabled bool
	}{
		{name: "raw arguments"},
		{name: "unknown name preserves preceding definition", tail: []string{
			"INIT = DirectionInit\u00a0 5 7", "UPDATE = " + updateName + "\u00a0 different arguments",
		}},
		{name: "zero size leaves preceding data on type", tail: []string{"INIT = NoInit", "UPDATE = NoUpdate"}, disabled: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			argumentText = ""
			var definitions serverObjTypes
			definitions.init(slog.Default())
			definitions.Free()
			t.Cleanup(definitions.Free)
			const input = " \talpha\tbeta  gamma\u00a0delta "
			lines := append([]string{"InitAndUpdateFixture", "INIT = DirectionInit 17\t23 9", "UPDATE = " + updateName + " " + input}, test.tail...)
			record := append(objectTypeRecordText(lines...), 0)
			if err := definitions.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
				t.Fatal(err)
			}
			typ := definitions.ByID("InitAndUpdateFixture")
			if typ == nil || typ.InitData == nil || typ.UpdateData == nil {
				t.Fatalf("missing parsed init or update data: %v", typ)
			}
			if got := *(*DirectionInitData)(typ.InitData); got != (DirectionInitData{X: 17, Y: 9}) {
				t.Errorf("direction = %+v, want {17 9}", got)
			}
			if got := *(*uint32)(typ.UpdateData); got != 91 || argumentText != input {
				t.Errorf("update data and arguments = %d, %q, want 91, %q", got, argumentText, input)
			}
			if test.disabled {
				if typ.Init != nil || typ.Update != nil || typ.InitDataSize != 0 || typ.UpdateDataSize != 0 {
					t.Fatalf("zero-size registrations did not clear the callbacks and sizes: %v", typ)
				}
			} else if typ.Init != initCallback || typ.Update != updateCallback || typ.InitDataSize != 8 || typ.UpdateDataSize != 4 {
				t.Fatalf("unexpected init or update callback or size: %v", typ)
			}
		})
	}
}

func TestZeroSizeUpdateRetainsOwnedMonsterAnimations(t *testing.T) {
	callback := unsafe.Pointer(new(byte))
	RegisterObjectUpdate("MonsterUpdate", callback, unsafe.Sizeof(MonsterUpdateData{}))
	t.Cleanup(func() {
		delete(updateFuncs, "MonsterUpdate")
		delete(updateDataLayouts, callback)
	})
	for _, replacement := range []string{"NoUpdate", "HomingProjectileUpdate"} {
		t.Run(replacement, func(t *testing.T) {
			typ := ObjectType{class: object.ClassMonster}
			t.Cleanup(typ.freeUpdateData)
			if err := typ.parseUpdateCallback_536620(&things.ProcFunc{Name: "MonsterUpdate"}); err != nil {
				t.Fatal(err)
			}
			if err := typ.parseDraw_535CD0(things.MonsterDraw{}); err != nil {
				t.Fatal(err)
			}
			updateData := typ.UpdateData
			animations := unsafe.Pointer(typ.UpdateDataMonster().AnimationTable)
			if err := typ.parseUpdateCallback_536620(&things.ProcFunc{Name: "NoUpdate"}); err != nil {
				t.Fatal(err)
			}
			if typ.UpdateData != updateData || typ.UpdateDataSize != 0 || typ.Update != nil {
				t.Fatal("NoUpdate did not retain the previous definition data")
			}
			if _, ok := alloc.AllocationSize(animations); !ok {
				t.Fatal("NoUpdate freed the retained animation table")
			}
			if replacement == "NoUpdate" {
				typ.freeUpdateData()
			} else if err := typ.parseUpdateCallback_536620(&things.ProcFunc{Name: replacement}); err != nil {
				t.Fatal(err)
			}
			for _, previous := range []unsafe.Pointer{updateData, animations} {
				size, live := alloc.AllocationSize(previous)
				// The allocator may reuse the address for the new four-byte record.
				if live && (typ.UpdateData != previous || size != 4) {
					t.Errorf("previous allocation %p still has %d live bytes", previous, size)
				}
			}
		})
	}
}

func TestCheckTypesValidatesArchiveUpdateBindings(t *testing.T) {
	const unboundName = "ArchiveUnboundUpdateFixture"
	RegisterObjectUpdate(unboundName, unsafe.Pointer(new(byte)), 0)
	t.Cleanup(func() { delete(updateFuncs, unboundName) })

	var s Server
	s.Types.init(slog.Default())
	s.Types.Free()
	t.Cleanup(s.Types.Free)
	load := func(name, update string) {
		t.Helper()
		record := append(objectTypeRecordText(name, "UPDATE = "+update), 0)
		if err := s.Types.ReadObjectTypeRecord(objectTypeRecordFile(t, record)); err != nil {
			t.Fatal(err)
		}
	}
	load("ArchiveNoUpdate", "WeaponArmorUpdate")
	load("ArchiveBoundUpdate", "HomingProjectileUpdate")
	if err := s.CheckTypes(); err != nil {
		t.Fatalf("valid archive: %v", err)
	}

	load("ArchiveUnboundType", unboundName)
	err := s.CheckTypes()
	if objUpdate.HasFallback() {
		if err != nil {
			t.Fatalf("archive with a foreign update fallback: %v", err)
		}
	} else if err == nil || !strings.Contains(err.Error(), `object type "ArchiveUnboundType": update "ArchiveUnboundUpdateFixture" has no native Go binding`) {
		t.Fatalf("archive with an unbound native update: %v", err)
	}
}

func objectTypeRecordText(values ...string) []byte {
	var record []byte
	for _, value := range values {
		record = append(record, byte(len(value)))
		record = append(record, value...)
	}
	return record
}

func objectTypeRecordFile(t *testing.T, data []byte) *binfile.MemFile {
	t.Helper()
	buf, _ := alloc.Make(data, len(data))
	file := binfile.NewMemFile(unsafe.Pointer(&buf[0]), len(buf))
	t.Cleanup(file.Free)
	return file
}
