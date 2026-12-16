package server

import (
	"math"
	"testing"
	"unsafe"

	"github.com/opennox/libs/balance"
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
)

func TestHarpoonCollide4EB6A0NativeLayouts(t *testing.T) {
	ptrSize := unsafe.Sizeof(uintptr(0))
	type layoutCase struct {
		name string
		got  uintptr
		w32  uintptr
		w64  uintptr
	}
	cases := []layoutCase{
		{"collide size", unsafe.Sizeof(HarpoonCollideData{}), 8, 16},
		{"collide reserved word", unsafe.Offsetof(HarpoonCollideData{}.Reserved00), 0, 0},
		{"collide owner", unsafe.Offsetof(HarpoonCollideData{}.Owner), 4, 8},
		{"bolt update size", unsafe.Sizeof(HarpoonBoltUpdateData{}), 4, 8},
		{"bolt homing target", unsafe.Offsetof(HarpoonBoltUpdateData{}.HomingTarget), 0, 0},
		{"player harpoon target", unsafe.Offsetof(PlayerUpdateData{}.HarpoonTarget), 132, 152},
		{"player harpoon bolt", unsafe.Offsetof(PlayerUpdateData{}.HarpoonBolt), 136, 160},
		{"player harpoon first report frame", unsafe.Offsetof(PlayerUpdateData{}.HarpoonFirstReportFrame), 140, 168},
		{"player harpoon sampled target X", unsafe.Offsetof(PlayerUpdateData{}.HarpoonSampledTargetX), 144, 172},
		{"player harpoon sampled target Y", unsafe.Offsetof(PlayerUpdateData{}.HarpoonSampledTargetY), 148, 176},
		{"player harpoon last motion check frame", unsafe.Offsetof(PlayerUpdateData{}.HarpoonLastMotionCheckFrame), 152, 180},
	}
	for _, tc := range cases {
		want := tc.w64
		if ptrSize == 4 {
			want = tc.w32
		}
		if tc.got != want {
			t.Errorf("%s = %d, want %d on pointer size %d", tc.name, tc.got, want, ptrSize)
		}
	}
}

func TestHarpoonCollideNative4EB6A0UsesCachedNativePlayerData(t *testing.T) {
	oldData := &PlayerUpdateData{}
	replacement := &PlayerUpdateData{}
	owner := &Object{UpdateData: unsafe.Pointer(oldData)}
	liveOwner := &Object{}
	source := &Object{ObjOwner: owner, ObjFlags: object.FlagShadow}
	target := &Object{WorldPosition: types.Pointf{X: 12.5, Y: -4.25}}

	var relationOwner, audioOwner *Object
	harpoonCollideNative4EB6A0(source, target, nil, harpoonCollideNativeDeps4EB6A0{
		loadDamage:  func() int32 { return 17 },
		loadBalance: func() float32 { t.Fatal("balance loaded with populated cache"); return 0 },
		floatToInt:  X87TruncateSignedDWORD419A70,
		storeDamage: func(int32) { t.Fatal("damage cache stored") },
		damageMap: func(int32, int32, int32, object.DamageType, *Object) {
			t.Fatal("map damaged on target path")
		},
		disableAbility: func(*Object, Ability) { t.Fatal("ability disabled on attach") },
		delayedDelete:  func(*Object) { t.Fatal("source deleted on attach") },
		markRelation: func(gotOwner, gotTarget *Object) {
			relationOwner = gotOwner
			if gotTarget != target {
				t.Fatalf("relation target = %p, want %p", gotTarget, target)
			}
		},
		findParentPlayer: func(got *Object) *Object {
			if got != source {
				t.Fatalf("parent source = %p, want %p", got, source)
			}
			return owner
		},
		targetDamage: func(gotTarget, parent, gotSource *Object, damage int32, typ object.DamageType) int32 {
			if gotTarget != target || parent != owner || gotSource != source || damage != 17 || typ != object.DamageImpact {
				t.Fatalf("damage args = (%p,%p,%p,%d,%d)", gotTarget, parent, gotSource, damage, typ)
			}
			owner.UpdateData = unsafe.Pointer(replacement)
			target.WorldPosition = types.Pointf{X: 19.5, Y: -8.75}
			source.ObjFlags = object.FlagDead
			source.ObjOwner = liveOwner
			return 0x100
		},
		isEnemy:      func(gotOwner, gotTarget *Object) bool { return gotOwner == owner && gotTarget == target },
		gameplayFlag: func(uint32) bool { t.Fatal("gameplay fallback called for enemy"); return false },
		defaultSound: func(*Object, *Object) { t.Fatal("default sound called on attach") },
		frame:        func() uint32 { return 9876 },
		audio: func(id uint32, gotOwner *Object) {
			if id != harpoonReelSound4EB6A0 {
				t.Fatalf("audio ID = %d, want %d", id, harpoonReelSound4EB6A0)
			}
			audioOwner = gotOwner
		},
	})

	if oldData.HarpoonTarget != target || oldData.HarpoonSampledTargetX != 19.5 || oldData.HarpoonSampledTargetY != -8.75 || oldData.HarpoonLastMotionCheckFrame != 9876 {
		t.Fatalf("cached player data = %+v", oldData)
	}
	if replacement.HarpoonTarget != nil {
		t.Fatalf("replacement player data was modified: %+v", replacement)
	}
	if source.ObjFlags != object.Flags(uint32(object.FlagDead)|harpoonNoCollideFlag4EB6A0) {
		t.Fatalf("source flags = %#x", source.ObjFlags)
	}
	if relationOwner != liveOwner || audioOwner != owner {
		t.Fatalf("relation/audio owners = (%p,%p), want (%p,%p)", relationOwner, audioOwner, liveOwner, owner)
	}
}

func TestHarpoonCollide4EB6A0GameplayDamageAndWallCell(t *testing.T) {
	if got := math.Float32bits(wallDamageGridInverse_583A00); got != 0x3d321643 {
		t.Fatalf("grid inverse bits = %#x, want 0x3d321643", got)
	}
	s := &Server{}
	s.Balance.file = &balance.File{Global: balance.Config{"harpoondamage": balance.Float(7.5)}}
	data := &PlayerUpdateData{}
	owner := &Object{UpdateData: unsafe.Pointer(data)}
	bolt := &Object{ObjOwner: owner, NextPosition: types.Ptf(math.Nextafter32(23, 0), -80.5)}
	data.HarpoonBolt = bolt
	var damage int32
	var mapCalls int
	s.HarpoonCollide4EB6A0(bolt, nil, nil, HarpoonCollideRuntime4EB6A0{
		LoadDamage:  func() int32 { return damage },
		StoreDamage: func(value int32) { damage = value },
		DamageMap: func(x, y, hit int32, typ object.DamageType, source *Object) {
			mapCalls++
			if x != 0 || y != -3 || hit != 7 || typ != object.DamageImpact || source != bolt {
				t.Fatalf("wall hit = (%d, %d, %d, %d, %p)", x, y, hit, typ, source)
			}
		},
		DisableAbility: func(*Object, Ability) {},
		DelayedDelete:  func(*Object) {},
	})
	if mapCalls != 1 || damage != 7 || data.HarpoonBolt != nil {
		t.Fatalf("wall calls = %d, cached damage = %d, active bolt = %p", mapCalls, damage, data.HarpoonBolt)
	}
}
