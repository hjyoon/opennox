package server

import (
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/script"
	"github.com/opennox/libs/strman"
	"github.com/opennox/libs/types"
	ns4 "github.com/opennox/noxscript/ns/v4"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	defaultFirstObjectScriptID = ObjectScriptID(1000000000)
)

var (
	_ Obj                 = &Object{}
	_ script.Identifiable = &Object{}
)

type Obj interface {
	SObj() *Object
}

func ToObject(p Obj) *Object {
	if p == nil {
		return nil
	}
	return p.SObj()
}

func toObjectC(p Obj) unsafe.Pointer {
	if p == nil {
		return nil
	}
	return p.SObj().CObj()
}

func asObjectP(p unsafe.Pointer) *Object {
	return (*Object)(p)
}

func (s *Server) GetUnitNetCode(p Obj) int {
	return ObjectNetCode(ToObject(p))
}

// ObjectNetCode returns the unit's encoded wire identifier.
func ObjectNetCode(obj *Object) int {
	if obj == nil {
		return 0
	}
	if obj.NetCode >= 0x8000 {
		return 0
	}
	ext := obj.Extent
	if ext >= 0x8000 {
		return 0
	}
	if !obj.Class().HasAny(object.ClassClientPersist | object.ClassImmobile) {
		return int(obj.NetCode)
	}
	ext |= 0x8000
	return int(ext)
}

// CanSee checks the perception rules at GAME.EXE 00536FB0.
func (s *Server) CanSee(observer, target *Object, visibilityFlags int) bool {
	const (
		ignoreInvisibility_53700B      = 1
		invisibleTargetMaxSpeed_5CA8FC = 6
	)
	if observer.HasEnchant(ENCHANT_BLINDED) {
		return false
	}
	if visibilityFlags&ignoreInvisibility_53700B == 0 && target.HasEnchant(ENCHANT_INVISIBLE) {
		if noxflags.HasGame(noxflags.GameModeQuest) {
			switch int(observer.TypeInd) {
			case s.Types.HecubahID(), s.Types.NecromancerID():
				goto checkBomberStealth
			}
		} else if observer.HasEnchant(ENCHANT_INFRAVISION) {
			goto checkBomberStealth
		}
		if int(observer.TypeInd) != s.Types.PixieID() || observer.ObjOwner == nil || !observer.ObjOwner.HasEnchant(ENCHANT_INFRAVISION) {
			if math.Abs(float64(target.HorizontalVelocity.X)) <= invisibleTargetMaxSpeed_5CA8FC && math.Abs(float64(target.HorizontalVelocity.Y)) <= invisibleTargetMaxSpeed_5CA8FC {
				return false
			}
		}
	}
checkBomberStealth:
	visible := true
	if observer.Class().Has(object.ClassMonster) && observer.SubClass().AsMonster().Has(object.MonsterBomber) {
		if s.Abils.HasAbilityExecution_4FC250(target, AbilityTreadLightly) {
			visible = false
		}
	}
	return visible
}

// CanInteract combines perception and a map sight trace at GAME.EXE 005370E0.
func (s *Server) CanInteract(observer, target *Object, visibilityFlags int) bool {
	visible := s.CanSee(observer, target, visibilityFlags)
	if visible {
		visible = s.MapTraceVision(observer, target)
	}
	return visible
}

func (s *Server) CanSeeDir(obj, targ *Object) bool {
	return s.CanInteract(obj, targ, 0) && MonsterSightFacingDot(obj, targ) > 0.5
}

type serverObjects struct {
	handle              uintptr
	alloc               alloc.ClassT[Object] // GAME.EXE 00752064. Pool pointer published at 004E3381.
	highAddresses       bool
	ext                 map[uintptr]*ObjectExt
	extLast             uintptr
	Alive               int     // GAME.EXE 00752290. 004E37F8 increments it and 004E39BA decrements it.
	MaxAlive            int     // GAME.EXE 0075228C. 004E37FF records the peak live count.
	Created             int     // GAME.EXE 00752280. 004E37F0 counts completed constructions.
	CreatedSimple       int     // GAME.EXE 00752284. 004E37C8 counts the live Simple class after creation.
	CreatedImmobile     int     // GAME.EXE 00752288. 004E37D7 counts Immobile when Simple is absent.
	List                *Object // GAME.EXE 00750700. Non-missile world objects.
	Pending             *Object // GAME.EXE 00750710. Objects awaiting publication by 004DAC00.
	MissileList         *Object // GAME.EXE 00750704. World missiles.
	UpdatableList       *Object // GAME.EXE 00750708. Objects scheduled for updates.
	PendingDeletionList *Object // GAME.EXE 00752928. 004E5D7A stores the latest object marked for deletion.

	firstObjectScriptID_5B82A4 ObjectScriptID // Optional reset value. PE32 file offset 0x1B82A4.
	nextObjectScriptID_5B82A0  ObjectScriptID // ID assigned before increment at 004F4603. PE32 file offset 0x1B82A0.

	PendingActions []func()
	netCodeCache   objectNetCodeCache4ECCB0

	monsterActionRefs   sync.Map // *Object to *MonsterActionRefs
	instanceAllocations map[*Object]objectInstanceAllocations

	XFerInvLight  unsafe.Pointer
	DefaultPickup PickupFunc
}

func (s *serverObjects) init(h uintptr) {
	s.handle = h
	s.ext = make(map[uintptr]*ObjectExt)
	s.extLast = 0
}

func (s *serverObjects) getExt(h uintptr) *ObjectExt {
	ext := s.ext[h]
	if ext == nil {
		panic("object extension id is set, but cannot find it!")
	}
	return ext
}

func (s *serverObjects) newExt(obj *Object) *ObjectExt {
	s.extLast++
	h := s.extLast
	ext := &ObjectExt{s: obj.Server(), h: h, Object: obj}
	ext.defaults()
	obj.objectHandle = h
	s.ext[obj.objectHandle] = ext
	return ext
}

func (s *Server) SendIncomingExt(pli ntype.PlayerInd) {
	var batch []NetXferExt
	for _, obj := range s.Objs.ext {
		batch = s.appendIncomingXfer(batch, obj)
	}
	s.NetXferSendExt(pli, batch...)
}

// LastObjectScriptID returns the next ID that the original counter will issue.
// GAME.EXE 004DB090 reads 005B82A0 (PE32 file offsets 0xDB090 and 0x1B82A0).
func (s *serverObjects) LastObjectScriptID() ObjectScriptID {
	return s.nextObjectScriptID_5B82A0
}

func (s *serverObjects) NextObjectScriptID() ObjectScriptID {
	scriptID := s.nextObjectScriptID_5B82A0
	s.nextObjectScriptID_5B82A0++
	return scriptID
}

func (s *serverObjects) SetLastObjectScriptID(id ObjectScriptID) {
	s.nextObjectScriptID_5B82A0 = id
}

func (s *serverObjects) SetFirstObjectScriptID(id ObjectScriptID) {
	s.firstObjectScriptID_5B82A4 = id
}

// ResetObjectScriptIDs restores the start ID at GAME.EXE 004E3C70.
// PE32 file offset 0xE3C70.
func (s *serverObjects) ResetObjectScriptIDs() {
	s.SetLastObjectScriptID(defaultFirstObjectScriptID)
	if s.firstObjectScriptID_5B82A4 != 0 {
		s.SetLastObjectScriptID(s.firstObjectScriptID_5B82A4)
	}
}

// First reads the non-missile world head at GAME.EXE 004DA790.
func (s *serverObjects) First() *Object {
	return s.List
}

// FirstPending reads the unpublished object head at GAME.EXE 004DA870.
func (s *serverObjects) FirstPending() *Object {
	return s.Pending
}

// GetAndZeroObjects detaches the world list at GAME.EXE 004DA3C0.
func (s *serverObjects) GetAndZeroObjects() *Object {
	worldHead := s.List
	s.List = nil
	return worldHead
}

// SetObjects installs the world list at GAME.EXE 004DA3E0.
func (s *serverObjects) SetObjects(worldHead *Object) {
	s.List = worldHead
}

func (s *serverObjects) Init(cnt int) bool {
	return s.initAllocator(cnt, false)
}

// InitHigh explicitly selects high foreign addresses for native-pointer
// fixtures, including the object's owned data. Ordinary Init keeps the C heap.
func (s *serverObjects) InitHigh(cnt int) bool {
	return s.initAllocator(cnt, true)
}

func (s *serverObjects) initAllocator(cnt int, high bool) bool {
	s.FreeObjects()
	s.highAddresses = high
	if high {
		s.alloc = alloc.NewClassTHigh("objectMemClass", Object{}, cnt)
	} else {
		s.alloc = alloc.NewClassT("objectMemClass", Object{}, cnt)
	}
	s.alloc.Keep(unsafe.Offsetof(Object{}.NetCode))
	if cnt == 0 {
		s.alloc.ResetStats()
		return true
	}
	var last *Object
	for i := 1; i <= cnt; i++ {
		obj := s.alloc.NewObject()
		if obj == nil {
			var next *Object
			for it := last; it != nil; it = next {
				next = it.ObjNext
				s.alloc.FreeObjectFirst(it)
			}
			return false
		}
		obj.NetCode = uint32(i)
		obj.ObjNext = last
		last = obj
	}
	var next *Object
	for it := last; it != nil; it = next {
		next = it.ObjNext
		code := it.NetCode
		s.alloc.FreeObjectFirst(it)
		it.NetCode = code
	}
	s.alloc.ResetStats()
	return true
}

// FreeObjects releases the object pool through GAME.EXE 004E3420
// (PE32 file offset 0x0E3420).
func (s *serverObjects) FreeObjects() {
	for obj, owned := range s.instanceAllocations {
		owned.release(obj)
	}
	clear(s.instanceAllocations)
	s.monsterActionRefs.Clear()
	s.alloc.Free()
}

// FreeObject releases an instance at GAME.EXE 004E38A0 (PE32 file offset
// 0x0E38A0). The pool slot keeps its network code for the next allocation.
func (s *serverObjects) FreeObject(obj *Object) int {
	// Destroyed objects are skipped by normal update ticks. Unlink a Sentry
	// before the allocator poisons/releases it; its update cannot do this.
	// Check the current list, not only FlagMarked: map reset drops its head
	// without clearing the individual markers, and other classes reuse it.
	sentry := &obj.Server().sentryGlobe510E60
	for linked := sentry.head_81B018; linked != nil; linked = linked.InvNextItem {
		if linked == obj {
			sentry.remove(obj)
			break
		}
	}
	if obj.Class().Has(object.ClassMonsterGenerator) {
		update := obj.UpdateDataMonsterGen()
		for slot := range update.SpawnTemplates {
			if spawnTemplate := update.SpawnTemplates[slot]; spawnTemplate != nil {
				s.FreeObject(spawnTemplate)
			}
		}
	}
	if !noxflags.HasGame(noxflags.GameMapEditor) {
		var nextItem *Object
		for item := obj.InvFirstItem; item != nil; item = nextItem {
			nextItem = item.InvNextItem
			s.FreeObject(item)
		}
	}
	obj.IDPtr = nil
	obj.ScriptVars = nil
	s.instanceAllocations[obj].release(obj)
	delete(s.instanceAllocations, obj)
	obj.HealthData = nil
	obj.ExtendedMapData = nil
	obj.InitData = nil
	obj.CollideData = nil
	obj.UpdateData = nil
	obj.Server().Map.releaseIndexState(obj)
	s.monsterActionRefs.Delete(obj)
	if obj.objectHandle != 0 {
		delete(s.ext, obj.objectHandle)
		obj.objectHandle = 0
	}
	netCode := obj.NetCode
	s.alloc.FreeObjectLast(obj)
	obj.NetCode = netCode
	s.Alive--
	return s.Alive
}

func (s *serverObjects) AllObjects() []*Object {
	var out []*Object
	for p := s.List; p != nil; p = p.ObjNext {
		out = append(out, p)
	}
	for p := s.MissileList; p != nil; p = p.ObjNext {
		out = append(out, p)
	}
	return out
}

func (s *serverObjects) AllNonMissiles() []*Object {
	var out []*Object
	for p := s.List; p != nil; p = p.ObjNext {
		out = append(out, p)
	}
	return out
}

func (s *serverObjects) AllMissiles() []*Object {
	var out []*Object
	for p := s.MissileList; p != nil; p = p.ObjNext {
		out = append(out, p)
	}
	return out
}

// AddToUpdatable registers the object at GAME.EXE 004DA8D0 (PE32 offset 0xDA8D0).
func (s *serverObjects) AddToUpdatable(updateObject *Object) {
	if updateObject.InUpdateList == 0 && !updateObject.Class().Has(object.ClassMissile) {
		updateObject.UpdatablePrev = nil
		updateObject.UpdatableNext = s.UpdatableList
		if previousHead := s.UpdatableList; previousHead != nil {
			previousHead.UpdatablePrev = updateObject
		}
		s.UpdatableList = updateObject
		updateObject.InUpdateList = 1
		updateObject.DamageSource = nil
	}
}

// RemoveFromUpdatable unlinks the object at GAME.EXE 004DA920 (PE32 offset 0xDA920).
func (s *serverObjects) RemoveFromUpdatable(updateObject *Object) {
	if updateObject.InUpdateList == 0 {
		return
	}
	previousObject := updateObject.UpdatablePrev
	if previousObject != nil {
		previousObject.UpdatableNext = updateObject.UpdatableNext
	} else {
		s.UpdatableList = updateObject.UpdatableNext
	}
	if nextObject := updateObject.UpdatableNext; nextObject != nil {
		nextObject.UpdatablePrev = previousObject
	}
	updateObject.InUpdateList = 0
	updateObject.DamageSource = nil
}

func (s *serverObjects) GetObjectByInd(ind int) *Object { // aka nox_xxx_netGetUnitByExtent_4ED020
	// The historical entry point accepted one ABI32 word. Preserve its low
	// 32 bits when callers use int on either 32- or 64-bit hosts.
	return s.objectByExtent4ED020(uint32(ind))
}

func (s *serverObjects) getPending() []*Object {
	var out []*Object
	for p := s.Pending; p != nil; p = p.ObjNext {
		out = append(out, p)
	}
	return out
}

// GetObjectByID uses suffix matching for the OpenNox script compatibility API.
func (s *serverObjects) GetObjectByID(query string) *Object {
	for _, listHead := range [2]*Object{s.First(), s.FirstPending()} {
		for root := listHead; root != nil; root = root.Next() {
			if found := root.FindByID(query); found != nil {
				return found
			}
		}
	}
	return nil
}

func (s *serverObjects) QueueAction(fnc func()) {
	s.PendingActions = append(s.PendingActions, fnc)
}

// ObjectsClearPending merges pending objects directly into the world list.
// GAME.EXE 004DB030 (PE32 offset 0xDB030) uses this link-only path during map generation.
func (s *serverObjects) ObjectsClearPending() {
	for pendingObject := s.Pending; pendingObject != nil; {
		nextPendingObject := pendingObject.ObjNext
		pendingObject.ObjFlags &^= object.FlagPending
		if previousWorldHead := s.List; previousWorldHead != nil {
			previousWorldHead.ObjPrev = pendingObject
		}
		pendingObject.ObjNext = s.List
		pendingObject.ObjPrev = nil
		s.List = pendingObject
		pendingObject = nextPendingObject
	}
	s.Pending = nil
}

func (s *serverObjects) PendingByScriptID(sid int) *Object {
	for it := s.Pending; it != nil; it = it.Next() {
		if int(it.ScriptIDVal) == sid {
			return it
		}
	}
	return nil
}

// Dir16 stores the full direction word. Vector lookups use its low byte.
type Dir16 uint16

func (v Dir16) Vec() types.Pointf {
	x, y := SinCosDir(byte(v))
	return types.Pointf{X: x, Y: y}
}

type ObjectIndex struct {
	X      uint16       // PE32 +0x00. Cell column read at 00517908.
	Y      uint16       // PE32 +0x02. Cell row read at 0051790B.
	Next   *ObjectIndex // PE32 +0x04. Read at 00517914.
	Prev   *ObjectIndex // PE32 +0x08. Read at 005178F1.
	Object *Object      // PE32 +0x0C. Owner of this index node.
}

type ScriptCallback struct {
	Flags uint32 // PE32 +0x00. GAME.EXE 0050249E reads the execution flags.
	Func  int32  // PE32 +0x04. GAME.EXE 005024A8 reads the script function index.
}

var _ = [1]struct{}{}[8-unsafe.Sizeof(ScriptCallback{})]
var _ = [1]struct{}{}[4-unsafe.Offsetof(ScriptCallback{}.Func)]

// ObjectExt is a Go-allocated extension for Object structure. See Object.SetExt.
type ObjectExt struct {
	s *Server
	h uintptr
	*Object

	objectHandlers objectHandlers

	// triggerCollideTarget widens TriggerUpdate's transient PE32 pointer slot.
	// The on-disk/update-data record stays fixed at 60 bytes on every target.
	triggerCollideTarget *Object

	// elevatorLink widens ElevatorUpdateData Field_1 without changing either
	// elevator record serialized by the original 32-bit map format. The data
	// identity preserves the entry-time UpdateData cache used by legacy code.
	elevatorUpdateData unsafe.Pointer
	elevatorLink       *Object

	// transporterTarget widens TransporterUpdateData.TargetPE32 without
	// overlapping the adjacent fixed-width TargetExtent. The data identity
	// keeps the original entry-time UpdateData cache observable to xfer code.
	transporterUpdateData *TransporterUpdateData
	transporterTarget     *Object

	// The NPC weapon compatibility word stays PE32. Keep a native reference
	// for each exact update record, including a record cached across callbacks.
	npcWeaponByUpdate532130 map[*MonsterUpdateData]*Object

	// mover pointers widen the three transient PE32 pointer slots in the
	// fixed 36-byte MoverUpdate record. The data identity preserves the
	// entry-time UpdateData cache used by MoverXfer.
	moverUpdateData          *MoverUpdateData
	moverDestinationWaypoint *Waypoint
	moverPreviousWaypoint    *Waypoint
	moverTarget              *Object

	HealthRegenToMax    time.Duration
	HealthRegenPerFrame float32
	HealthFraction      float32 // float fraction of health; 0 <= v < 1

	Label      string
	LabelColor color.Color
}

func (obj *ObjectExt) defaults() {
	obj.HealthRegenPerFrame = -1 // disable
}

type Object struct {
	IDPtr            unsafe.Pointer  // PE32 +0x00. Script name read at 004DA5CC and 004DA66C and written at 004F42DA, 004F4760 and 00542C56.
	TypeInd          uint16          // PE32 +0x04. The registered type index replaces the initial copy at 004E3554.
	TypeIndexPadding uint16          // PE32 +0x06. Padding after the type index written at 004E34AC.
	ObjClass         object.Class    // PE32 +0x08. Class bits read at 004DAC43 and 004DAD3E.
	ObjSubClass      object.SubClass // PE32 +0x0C. The initial visibility check at 004DAD49 uses its low byte.
	ObjFlags         object.Flags    // PE32 +0x10. Publication clears the pending bit at 004DADB3.
	XStatusFlags     uint32          // PE32 offset 20. Object status flags written at 004E4811 and reported at 004D8254.
	Material         uint16          // PE32 +0x18. Material mask copied at 004E34CC.
	MaterialPadding  uint16          // PE32 +0x1A. Padding after the material written at 004E34CC.
	Experience       float32         // PE32 +0x1C. Experience award copied at 004E34D3.
	Worth            uint32          // PE32 +0x20. Worth copied at 004E34D9.
	NetCode          uint32          // PE32 +0x24. The pool's code is restored at 004E3732 and 004E39AE.
	Extent           uint32          // 10, 40
	ScriptIDVal      int32           // PE32 +0x2C. Written at 004E37B0 and matched against the handle at 00511BCD.
	TeamVal          ObjectTeam      // 12, 48

	WorldPosition      types.Pointf `json:"PosVec"`   // PE32 +0x38. GAME.EXE 0051B821 and 0051B824 store the current world position.
	NextPosition       types.Pointf `json:"NewPos"`   // PE32 +0x40. GAME.EXE 0051B840 and 0051B84A store the proposed position.
	PreviousPosition   types.Pointf `json:"PrevPos"`  // PE32 +0x48. GAME.EXE 0051B45C and 0051B46B save the position before committing the move.
	HorizontalVelocity types.Pointf `json:"VelVec"`   // PE32 +0x50. GAME.EXE 0051B82A and 0051B83A store the drag-scaled XY velocity.
	MovementForce      types.Pointf `json:"ForceVec"` // PE32 +0x58. Classic script stores at 005137FE and 00513808. Movement reads it at 0051B815 and 0051B82D.
	ExternalAccel      types.Pointf // PE32 offset 96. Force divided by mass accumulates here at 00548600.
	Elevation          float32      // PE32 +0x68. Binary32 height written by the raise operation at 004E4710.
	VerticalSpeed      float32      // PE32 offset 108. Added to height at 0051B977.
	LinearDrag         float32      // PE32 offset 112. Horizontal drag used at 005119F8 and 0051B827.
	BounceScaleBits    uint32       // PE32 offset 116. Binary32 multiplier for rebound speed at 0051B9A5.
	Mass               float32      // PE32 +0x78. The type's scaled mass is copied at 004E34F3.

	FacingDirection       Dir16                     `json:"Direction1"` // PE32 +0x7C. Committed by GAME.EXE 0051B47F.
	NextFacingDirection   Dir16                     `json:"Direction2"` // PE32 +0x7E. Read for commitment at 0051B46E.
	LifetimeStartFrame    uint32                    // PE32 offset 128. Age origin set at 004DAB2B. Map loading stages remaining decay frames here at 004F496E.
	SyncAnimFrame         uint32                    // PE32 offset 132. The animation frame reported by 004D81F0, stored at 004E4892.
	StateFrame            uint32                    // PE32 +0x88. State start or deadline, initialized at 004DAB1B and refreshed at 004D239C. Decay writes the deadline at 0051168E. Map loading stages the inventory count here at 004F47E9.
	FriendListDirtyMask   uint32                    // PE32 +0x8C. Recipients awaiting a friend-list update, tested at 0051945E.
	FriendListPlayerMask  uint32                    // PE32 +0x90. Recipients that should add this object as a friend, tested at 00519466.
	KnownPlayerMask       uint32                    // PE32 +0x94. Recipients that know this object, tested at 004E4534 and 0051952B.
	PendingSyncMask       uint32                    // PE32 +0x98. Recipients awaiting object updates, set at 004DE446 and 004DE4F3.
	ReferencePos          types.Pointf              // PE32 offset 156. Reference point for falls, spell origins, and the sentry beam endpoint.
	WarpDestXBits         uint32                    // PE32 offset 164. Binary32 relocation X coordinate, stored at 004EAC20.
	WarpDestYBits         uint32                    // PE32 offset 168. Binary32 relocation Y coordinate, stored at 004EAC29.
	Shape                 Shape                     // PE32 +0xAC. Shape read by the GAME.EXE collider update at 004E7290.
	CollisionHeightMin    float32                   `json:"ZSize1"`    // PE32 +0xE0. The lower ZSIZE bound copied at 004E34F8.
	CollisionHeightMax    float32                   `json:"ZSize2"`    // PE32 +0xE4. The upper ZSIZE bound copied at 004E34F8.
	CollisionBoundsMin    types.Pointf              `json:"CollideP1"` // PE32 +0xE8. Minimum world X and Y read by the rectangle query at 00517D22 and 00517D41.
	CollisionBoundsMax    types.Pointf              `json:"CollideP2"` // PE32 +0xF0. Maximum world X and Y read by the rectangle query at 00517D32 and 00517D51.
	RectVisitGenerations  [maxRectQueryDepth]uint32 // PE32 +0xF8. GAME.EXE 00517D1D marks this object visited at the active query depth.
	legacyMapIndex        [21]uint32                // PE32 +0x100. Position/overlap nodes and their count are owned by serverMap.
	Buffs                 uint32                    // PE32 +0x154. GAME.EXE 004FF50B loads the active enchantment bits.
	BuffsDur              [32]uint16                // PE32 +0x158. GAME.EXE 004FF4FC stores each duration in frames.
	BuffsPower            [32]uint8                 // PE32 +0x198. GAME.EXE 004FF504 stores each enchantment's power.
	EquipmentEnchantFlags uint32                    // PE32 offset 440. Equipment modifier flags reported at 004D884D.
	ObjNext               *Object                   // PE32 +0x1BC. Successor in the current world or pending list.
	ObjPrev               *Object                   // PE32 +0x1C0. Predecessor in the current world or pending list.
	NextPendingDeletion   *Object                   // PE32 +0x1C4. 004E5D6E links the next object marked for deletion.
	DeletionMarkedFrame   uint32                    // PE32 +0x1C8. 004E5D80 records when deletion was requested.

	CollisionNextPE32   uint32 // PE32 offset 460. Original collision link, with the removal marker set by 005375F8.
	CollisionQueueFlags uint32 // PE32 offset 464. Bit 0 indicates queue membership at 00537584.
	ShadowNextPE32      uint32 // PE32 offset 468. Original shadow successor stored by 004DA9C8.
	ShadowPrevPE32      uint32 // PE32 offset 472. Original shadow predecessor stored by 004DA9D8.

	UpdatableNext           *Object        // PE32 +0x1DC. Successor read at 004DA939.
	UpdatablePrev           *Object        // PE32 +0x1E0. Predecessor read at 004DA92E.
	InUpdateList            uint32         // PE32 +0x1E4. 004DA926 gates removal on this word.
	Weight                  uint8          // PE32 +0x1E8. Type weight copied at 004E3508.
	WeightPadding           uint8          // PE32 +0x1E9. Between weight and carrying capacity written at 004E3508 and 004E3512.
	CarryCapacity           uint16         // PE32 +0x1EA. Type carry capacity copied at 004E3512.
	InvHolder               *Object        // PE32 +0x1EC. GAME.EXE 004D832B reads the holder for the equipment report.
	InvNextItem             *Object        // PE32 +0x1F0. GAME.EXE 004DDE70 advances the inventory scan.
	InvPrevItem             *Object        // PE32 offset 500. Previous inventory item, relinked at 004ED213.
	InvFirstItem            *Object        // PE32 +0x1F8. GAME.EXE 004DDE40 reads the first item for the join scan.
	ObjOwner                *Object        // PE32 +0x1FC. Immediate owner, checked by 004DAC13.
	OwnedNext               *Object        // PE32 +0x200. 004EC2C7 links the next child and 004F481F follows it when saving.
	OwnedFirst              *Object        // PE32 +0x204. 004EC2CD links the first child and 004F47EF reads it when saving.
	DamageSource            *Object        // PE32 offset 520. Weapon or source of the latest hit, stored at 004E0F83 or 004E0F8B.
	DamageType              uint32         // PE32 offset 524. Raw damage type written at 004E0F94.
	DamageOrigin            types.Pointf   // PE32 offset 528. Previous source or weapon position, written at 004E0EAD through 004E0ECA.
	DamageFrame             uint32         // PE32 offset 536. Server frame of the hit, written at 004E0FA2.
	PoisonLevel             byte           // PE32 offset 540. Poison dose updated at 004EEAD0.
	SlowStacks              byte           // PE32 offset 541. Slow stacks added at 004EA35A and consumed at 0051B516.
	StatusTimer             uint16         // PE32 +0x21E. Signed countdown at 0051B4FB. ManaDrain uses the raw word at 004E94F7.
	MovementSpeed           float32        `json:"SpeedCur"`   // PE32 +0x220. GAME.EXE 0051B4B9 stores the speed for the next tick.
	BaseMovementSpeed       float32        `json:"SpeedBase"`  // PE32 +0x224. GAME.EXE 0051B492 adds the unit's base speed.
	MovementSpeedBonus      float32        `json:"SpeedBonus"` // PE32 +0x228. GAME.EXE 0051B48C loads the additive speed modifier.
	HealthData              *HealthData    // PE32 +0x22C. Instance-owned copy of the template allocated at 004E3566.
	RecipientSyncFlags      [32]uint32     // PE32 +0x230. 004E4500 updates baseline bits 0–11 and pending field bits from bit 16.
	Init                    unsafe.Pointer // PE32 +0x2B0. Initialization callback read at 004DAD2D.
	InitData                unsafe.Pointer // PE32 +0x2B4. Instance-owned init data copied at 004E35D1.
	Collide                 unsafe.Pointer // PE32 +0x2B8. func(obj, other *Object, collision unsafe.Pointer)
	CollideData             unsafe.Pointer // PE32 +0x2BC. Instance-owned collision data copied at 004E361E.
	Xfer                    unsafe.Pointer // PE32 +0x2C0. Transfer callback copied at 004E362D.
	Pickup                  PickupFuncPtr  // PE32 offset 708. Pickup callback loaded at 004F374B.
	Drop                    DropFuncPtr    // PE32 +0x2C8. Drop callback copied at 004E36E4.
	Damage                  unsafe.Pointer // PE32 +0x2CC. func(target, source, weapon *Object, damage int32, damageType uint32) int32
	DamageSound             unsafe.Pointer // PE32 +0x2D0. Damage sound callback copied at 004E36FC.
	Death                   unsafe.Pointer // PE32 +0x2D4. Death callback copied at 004E370C.
	DeathData               unsafe.Pointer // PE32 +0x2D8. Data borrowed from the type at 004E3722.
	Use                     UseFuncPtr     // PE32 +0x2DC. Use callback copied at 004E3639.
	UseData                 UseDataPtr     // PE32 +0x2E0. Owned use data copied at 004E3677.
	ReservedAfterUseData    uint32         // PE32 +0x2E4. Reserved word after the use data pointer stored at 004E3654.
	Update                  unsafe.Pointer // PE32 +0x2E8. Update callback checked at 004DACB3.
	UpdateData              unsafe.Pointer // PE32 +0x2EC. Update data copied at 004E36C4, which can later be rebound.
	ReservedAfterUpdateData uint32         // PE32 +0x2F0. Reserved word after the update data pointer stored at 004E36A1.
	ExtendedMapData         unsafe.Pointer // PE32 +0x2F4. 004E376E stores the pointer to the 2572-byte callback and map data block.
	ScriptVars              unsafe.Pointer // PE32 +0x2F8. Script storage starts empty at 004E3718.
	ScriptPickup            ScriptCallback // PE32 +0x2FC. Function index at +0x300 starts at -1 at 004E3728.
	serverHandle            uintptr        // EXT
	objectHandle            uintptr        // EXT
}

func (obj *Object) CObj() unsafe.Pointer {
	return unsafe.Pointer(obj)
}

// SObj unwraps server object type.
//
// Deprecated: This object is already unwrapped.
func (obj *Object) SObj() *Object {
	if obj == nil {
		return nil
	}
	return obj
}

func (obj *Object) Server() *Server {
	if obj == nil {
		return nil
	}
	return getServer(obj.serverHandle)
}

// SetExt gets or creates an extended object data and returns it.
// Only use this when you want to write something to this data. Otherwise, see GetExt.
func (obj *Object) SetExt() *ObjectExt {
	if obj == nil {
		return nil
	}
	s := obj.Server()
	if obj.objectHandle != 0 {
		return s.Objs.getExt(obj.objectHandle)
	}
	return s.Objs.newExt(obj)
}

// GetExt returns an extended object data.
// If there's no extended data, it returns nil. If you want to write to data, see SetExt.
func (obj *Object) GetExt() *ObjectExt {
	if obj == nil {
		return nil
	}
	s := obj.Server()
	if obj.objectHandle != 0 {
		return s.Objs.getExt(obj.objectHandle)
	}
	return s.Objs.newExt(obj)
}

func (obj *Object) ScriptID() int {
	if obj == nil {
		return 0
	}
	return int(obj.ScriptIDVal)
}

func (obj *Object) ObjScriptID() int {
	if obj == nil {
		return 0
	}
	return int(obj.ScriptIDVal)
}

// ScriptVarPtr addresses a word in the object storage at PE32 +0x2F8.
// GAME.EXE 0050741B reads it for a scalar and 0050880D for an indexed load.
func (obj *Object) ScriptVarPtr(wordOffset int) *uint32 {
	if obj == nil || obj.ScriptVars == nil {
		return nil
	}
	return (*uint32)(unsafe.Add(obj.ScriptVars, 4*wordOffset))
}

func (obj *Object) Ind() int { // aka "extent"
	return int(obj.Extent)
}

func (obj *Object) ID() string {
	if obj == nil {
		return ""
	}
	return alloc.GoString((*byte)(obj.IDPtr))
}

func (obj *Object) EqualID(query string) bool {
	storedName := obj.ID()
	if storedName == "" {
		return false
	}
	return storedName == query || strings.HasSuffix(storedName, ":"+query)
}

func (obj *Object) ObjectTypeC() *ObjectType {
	if obj == nil {
		return nil
	}
	return obj.Server().Types.ByInd(int(obj.TypeInd))
}

func (obj *Object) FindByID(query string) *Object {
	if obj.EqualID(query) {
		return obj
	}
	for item := obj.InvFirstItem; item != nil; item = item.InvNextItem {
		if item.EqualID(query) {
			return item
		}
	}
	return nil
}

// Next reads the world or pending successor at GAME.EXE 004DA7A0 and 004DA880.
func (obj *Object) Next() *Object {
	if obj == nil {
		return nil
	}
	return obj.ObjNext
}

func (obj *Object) Prev() *Object {
	if obj == nil {
		return nil
	}
	return obj.ObjPrev
}

func (obj *Object) FirstItem() *Object {
	if obj == nil {
		return nil
	}
	return obj.InvFirstItem
}

func (obj *Object) NextItem() *Object {
	if obj == nil {
		return nil
	}
	return obj.InvNextItem
}

// HasItem checks the item's holder and then the holder's inventory links.
// GAME.EXE 004F78E0, PE32 file offset 0x0F78E0.
func (obj *Object) HasItem(item *Object) bool {
	if item == nil || item.InvHolder != obj {
		return false
	}
	for p := obj.InvFirstItem; p != nil; p = p.InvNextItem {
		if p == item {
			return true
		}
	}
	return false
}

func (obj *Object) CountInventory(filter func(it *Object) bool) int {
	if obj == nil {
		return 0
	}
	var cnt int
	for it := obj.InvFirstItem; it != nil; it = it.InvNextItem {
		if it.Flags().Has(object.FlagDestroyed) {
			continue
		}
		if filter == nil || filter(it) {
			cnt++
		}
	}
	return cnt
}

func (obj *Object) NextOwned() *Object {
	return obj.OwnedNext
}

func (obj *Object) FirstOwned() *Object {
	return obj.OwnedFirst
}

func (obj *Object) stringAs(typ string) string {
	if obj == nil {
		return fmt.Sprintf("%s(<nil>)", typ)
	}
	var oid string
	if id := obj.ID(); id != "" {
		oid = fmt.Sprintf("%q", id)
	} else if ind := obj.Ind(); ind != 0 {
		oid = fmt.Sprintf("#%d", ind)
	}
	if obj.Class().Has(object.ClassPlayer) {
		// TODO: better way
		for _, p := range obj.Server().Players.List() {
			if u := p.PlayerUnit; u != nil && u == obj {
				oid += fmt.Sprintf(",P:%q", p.Name())
			}
		}
	}
	if t := obj.ObjectTypeC(); t != nil {
		return fmt.Sprintf("%s(%s,T:%q)", typ, oid, t.ID())
	}
	return fmt.Sprintf("%s(%s)", typ, oid)
}

func (obj *Object) String() string {
	return obj.stringAs("Object")
}

func (obj *Object) Pos() types.Pointf {
	if obj == nil {
		return types.Pointf{}
	}
	return obj.WorldPosition
}

func (obj *Object) Z() float32 {
	return obj.Elevation
}

func (obj *Object) Vel() types.Pointf {
	if obj == nil {
		return types.Pointf{}
	}
	return obj.HorizontalVelocity
}

func (obj *Object) Force() types.Pointf {
	if obj == nil {
		return types.Pointf{}
	}
	return obj.MovementForce
}

func (obj *Object) Class() object.Class {
	if obj == nil {
		return 0
	}
	return object.Class(obj.ObjClass)
}

func (obj *Object) SubClass() object.SubClass {
	if obj == nil {
		return 0
	}
	return object.SubClass(obj.ObjSubClass)
}

func (obj *Object) MonsterClass() object.MonsterClass {
	if !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	return obj.SubClass().AsMonster()
}

func (obj *Object) ArmorClass() object.ArmorClass {
	if !obj.Class().Has(object.ClassArmor) {
		return 0
	}
	return obj.SubClass().AsArmor()
}

func (obj *Object) WeaponClass() object.WeaponClass {
	if !obj.Class().Has(object.ClassWeapon) {
		return 0
	}
	return obj.SubClass().AsWeapon()
}

func (obj *Object) OtherClass() object.OtherClass {
	if !obj.Class().HasAny(object.ClassMonster | object.ClassArmor | object.ClassWeapon) {
		return 0
	}
	return obj.SubClass().AsOther()
}

func (obj *Object) Flags() object.Flags {
	if obj == nil {
		return 0
	}
	return object.Flags(obj.ObjFlags)
}

func (obj *Object) SetFlags(v object.Flags) {
	// TODO: do we need to update any cheksums?
	obj.ObjFlags = v
}

func (obj *Object) FlagsEnable(v object.Flags) {
	obj.SetFlags(obj.Flags() | v)
}

func (obj *Object) FlagsDisable(v object.Flags) {
	obj.SetFlags(obj.Flags() &^ v)
}

func (obj *Object) IsEnabled() bool {
	if obj == nil {
		return false
	}
	return obj.Flags().Has(object.FlagEnabled)
}

func (obj *Object) IsMovable() bool {
	if obj.Flags().HasAny(object.FlagNotMovableMask) {
		return false
	}
	return !obj.Class().Has(object.ClassImmobile)
}

// Dir1 returns the unit's committed facing direction.
func (obj *Object) Dir1() Dir16 {
	if obj == nil {
		return 0
	}
	return obj.FacingDirection
}

// Dir2 returns the facing direction staged for the current movement update.
func (obj *Object) Dir2() Dir16 {
	if obj == nil {
		return 0
	}
	return obj.NextFacingDirection
}

func (obj *Object) Owner() *Object {
	if obj == nil {
		return nil
	}
	return obj.ObjOwner
}

func initDataAs[T any](obj *Object) *T {
	if alloc.IsDead(obj.InitData) {
		panic("object already deleted")
	}
	// TODO: verify this conversion by checking ObjectType
	return (*T)(obj.InitData)
}

func (obj *Object) InitDataModifier() *ModifierInitData {
	return initDataAs[ModifierInitData](obj)
}

func (obj *Object) InitDataGlyph() *GlyphInitData {
	return initDataAs[GlyphInitData](obj)
}

func (obj *Object) InitDataGold() *GoldInitData {
	return initDataAs[GoldInitData](obj)
}

func (obj *Object) InitDataShopkeeper() *ShopkeeperInitData {
	return initDataAs[ShopkeeperInitData](obj)
}

func updateDataAs[T any](obj *Object) *T {
	if alloc.IsDead(obj.UpdateData) {
		panic("object already deleted")
	}
	// TODO: verify this conversion by checking ObjectType
	return (*T)(obj.UpdateData)
}

func (obj *Object) UpdateDataPlayer() *PlayerUpdateData {
	if !obj.Class().Has(object.ClassPlayer) {
		panic(obj.Class().String())
	}
	return updateDataAs[PlayerUpdateData](obj)
}

func (obj *Object) ControllingPlayer() *Player {
	if obj == nil {
		return nil
	}
	ud := obj.UpdateDataPlayer()
	return ud.Player
}

func (obj *Object) UpdateDataMonster() *MonsterUpdateData {
	if !obj.Class().Has(object.ClassMonster) {
		panic(obj.Class().String())
	}
	return updateDataAs[MonsterUpdateData](obj)
}

func (obj *Object) UpdateDataTrigger() *TriggerUpdateData {
	if !obj.Class().Has(object.ClassTrigger) {
		panic(obj.Class().String())
	}
	return updateDataAs[TriggerUpdateData](obj)
}

func (obj *Object) UpdateDataMonsterGen() *MonsterGenUpdateData {
	if !obj.Class().Has(object.ClassMonsterGenerator) {
		panic(obj.Class().String())
	}
	return updateDataAs[MonsterGenUpdateData](obj)
}

func (obj *Object) UpdateDataObelisk() *ObeliskUpdateData {
	if !obj.Class().Has(object.ClassImmobile) {
		panic(obj.Class().String())
	}
	if !obj.SubClass().AsOther().HasAny(object.OtherVisibleObelisk | object.OtherInvisibleObelisk) {
		panic(obj.SubClass().AsOther().String())
	}
	return updateDataAs[ObeliskUpdateData](obj)
}

// SetUpdate switches an instance's callback while keeping its update record.
// The raw bot morph entries temporarily project the linked monster record
// without changing this callback.
func (obj *Object) SetUpdate(callback unsafe.Pointer) {
	if s := obj.Server(); s != nil {
		if err := s.Objs.validateObjectUpdateData(obj, callback); err != nil {
			panic(err)
		}
	}
	obj.Update = callback
}

// SetUse transfers ownership of an allocator-backed use record to the object.
// Update the pool's ownership record when a script replaces a template clone.
func (obj *Object) SetUse(callback unsafe.Pointer, data UseData) {
	ptr := checkObjectUseReplacement(callback, data)
	if s := obj.Server(); s != nil {
		if owned, ok := s.Objs.instanceAllocations[obj]; ok {
			owned.use.SetPtr(ptr)
			s.Objs.instanceAllocations[obj] = owned
			obj.UseData = owned.use
			obj.Use.Ptr = callback
			return
		}
	}
	obj.UseData.SetPtr(ptr)
	obj.Use.Ptr = callback
}

func (obj *Object) UseDataCast() *CastUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsCast()
}

func (obj *Object) UseDataPotion() *PotionUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsPotion()
}

func (obj *Object) UseDataAmmo() *AmmoUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsAmmo()
}

func (obj *Object) UseDataConsume() *ConsumeUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsConsume()
}

func (obj *Object) UseDataEnchant() *EnchantUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsEnchant()
}

func (obj *Object) UseDataSpellReward() *SpellRewardUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsSpellReward()
}

func (obj *Object) UseDataAbilityReward() *AbilityRewardUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsAbilityReward()
}

func (obj *Object) UseDataFieldGuide() *FieldGuideUseData {
	// TODO: verify this conversion by checking ObjectType
	return obj.UseData.AsFieldGuide()
}

func (obj *Object) TeamPtr() *ObjectTeam {
	if obj == nil {
		return nil
	}
	return &obj.TeamVal
}

func (obj *Object) HasTeam() bool {
	if obj == nil {
		return false
	}
	return obj.TeamVal.Has()
}

func (obj *Object) Team() *Team {
	if obj == nil {
		return nil
	}
	if !obj.HasTeam() {
		return nil
	}
	return obj.Server().Teams.ByID(obj.TeamVal.ID)
}

func (obj *Object) Push(p types.Pointf, force float32) {
	vec := obj.Pos().Sub(p).Normalize()
	obj.ApplyForce(vec.Mul(force))
}

// ApplyForce accumulates the force used by the horizontal velocity update.
func (obj *Object) ApplyForce(force types.Pointf) {
	obj.MovementForce = obj.MovementForce.Add(force)
}

func (obj *Object) PushTo(p types.Pointf) {
	obj.ApplyForce(p)
}

func (obj *Object) SetDir(v Dir16) {
	obj.FacingDirection = v
	obj.NextFacingDirection = v
}

func (obj *Object) LookAt(p types.Pointf) {
	p = p.Sub(obj.Pos())
	v := DirFromVec(p)
	obj.SetDir(v)
}

func (obj *Object) LookWithAngle(angle int) {
	obj.SetDir(RoundDir(angle))
}

func (obj *Object) LookAtObject(targ ns4.Positioner) {
	if targ == nil {
		return
	}
	dir := DirFromVec(targ.Pos().Sub(obj.Pos()))
	obj.SetDir(dir)
}

func (obj *Object) ApplyExternalForce_548600(force types.Pointf) {
	// Original 00548600 retains each division through its accumulation and
	// only then stores binary32, using startup PC53/ToZero locally.
	x := objectForceDiv53_52DF80(objectForceMemory32_52DF80(force.X), float64(obj.Mass))
	obj.ExternalAccel.X = experienceSpill32TowardZero(objectForceAdd53_52DF80(x, objectForceMemory32_52DF80(obj.ExternalAccel.X)))
	y := objectForceDiv53_52DF80(objectForceMemory32_52DF80(force.Y), float64(obj.Mass))
	obj.ExternalAccel.Y = experienceSpill32TowardZero(objectForceAdd53_52DF80(y, objectForceMemory32_52DF80(obj.ExternalAccel.Y)))
}

func (obj *Object) Health() (cur, max int) {
	if obj == nil {
		return
	}
	h := obj.HealthData
	if h == nil || alloc.IsDead(unsafe.Pointer(h)) {
		return
	}
	cur = int(h.Cur)
	max = int(h.Max)
	return
}

func (obj *Object) Speed() float32 {
	if obj == nil {
		return 0
	}
	return obj.MovementSpeed
}

func (obj *Object) SetHealthRegenToMaxDur(t time.Duration) {
	obj.SetExt().HealthRegenToMax = t
}

func (obj *Object) SetHealthRegenPerFrame(v float32) {
	obj.SetExt().HealthRegenPerFrame = v
}

func (obj *Object) Mana() (cur, max int) {
	if obj == nil {
		return
	}
	if obj.Class().Has(object.ClassPlayer) {
		p := obj.UpdateDataPlayer()
		if p == nil {
			return
		}
		cur = int(p.ManaCur)
		max = int(p.ManaMax)
		return
	} else if obj.Class().Has(object.ClassImmobile) && obj.SubClass().AsOther().HasAny(object.OtherVisibleObelisk|object.OtherInvisibleObelisk) {
		ud := obj.UpdateDataObelisk()
		if ud == nil {
			return
		}
		// TODO: looks like max mana for obelisks is hardcoded; so set max to max(50, cur)
		cur, max = int(ud.Mana), 50
		if cur > max {
			max = cur
		}
		return
	} else {
		return
	}
}

func (obj *Object) CurrentSpeed() float32 {
	if obj == nil {
		return 0
	}
	return obj.MovementSpeed
}

func (obj *Object) BaseSpeed() float32 {
	if obj == nil {
		return 0
	}
	return obj.BaseMovementSpeed
}

func (obj *Object) SetBaseSpeed(v float32) {
	// TODO: do we need to update any cheksums?
	obj.BaseMovementSpeed = v
}

func (obj *Object) Strength() int {
	if obj == nil {
		return 0
	}
	cl := obj.Class()
	switch {
	case cl.Has(object.ClassPlayer):
		ud := obj.UpdateDataPlayer()
		pl := ud.Player
		return int(pl.Info().Strength())
	case cl.Has(object.ClassMonster):
		ud := obj.UpdateDataMonster()
		sub := obj.SubClass().AsMonster()
		switch {
		case sub.Has(object.MonsterNPC):
			return int(uint8(ud.NPCStrength))
		default:
			return 30
		}
	default:
		return 0
	}
}

func (obj *Object) SetStrength(v int) {
	cl := obj.Class()
	switch {
	case cl.Has(object.ClassPlayer):
		ud := obj.UpdateDataPlayer()
		pl := ud.Player
		// TODO: do we need to update any cheksums?
		pl.Info().SetStrength(uint32(v))
	case cl.Has(object.ClassMonster):
		ud := obj.UpdateDataMonster()
		sub := obj.SubClass().AsMonster()
		switch {
		case sub.Has(object.MonsterNPC):
			// TODO: do we need to update any cheksums?
			ud.NPCStrength = uint32(uint8(v))
		}
	}
}

func (obj *Object) HasEnchant(v EnchantID) bool { // nox_xxx_testUnitBuffs_4FF350
	return obj.UnitBuffTest4FF350(int32(v)) != 0
}

func (obj *Object) EnchantDur(v EnchantID) int { // nox_xxx_unitGetBuffTimer_4FF550
	return int(obj.UnitBuffTimer4FF550(int32(v)))
}

func (obj *Object) EnchantPower(v EnchantID) int { // nox_xxx_buffGetPower_4FF570
	return int(obj.UnitBuffPower4FF570(int32(v)))
}

func (obj *Object) Aggression() float32 {
	if !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	ud := obj.UpdateDataMonster()
	return ud.Aggression // TODO: which one?
}

// SetAggression applies the two monster aggression writes at GAME.EXE 00515980.
// PE32 file offset 0x115980.
func (obj *Object) SetAggression(level float32) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().SetAggression(level)
	}
}

func (obj *Object) RetreatLevel() float32 {
	if !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	ud := obj.UpdateDataMonster()
	return ud.RetreatLevel
}

// SetRetreatLevel writes the retreat health threshold at GAME.EXE 00515E20.
// PE32 file offset 0x115E20.
func (obj *Object) SetRetreatLevel(healthFraction float32) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().RetreatLevel = healthFraction
	}
}

func (obj *Object) RegroupLevel() float32 {
	if !obj.Class().Has(object.ClassMonster) {
		return 0
	}
	ud := obj.UpdateDataMonster()
	return ud.ResumeLevel
}

// SetRegroupLevel writes the resume health threshold at GAME.EXE 00515EB0.
// PE32 file offset 0x115EB0.
func (obj *Object) SetRegroupLevel(healthFraction float32) {
	if obj.Class().Has(object.ClassMonster) {
		obj.UpdateDataMonster().ResumeLevel = healthFraction
	}
}

func (obj *Object) HasOwner(owner *Object) bool {
	return unitHasThatParentNative4EC4F0(obj, owner)
}

func (obj *Object) FindOwnerChainPlayer() *Object {
	return findOwnerChainPlayer4EC580(obj, findOwnerChainPlayerHooks4EC580[*Object]{
		owner: func(current *Object) *Object {
			return ownerChainPlayerOwner4EC580(current)
		},
		classLow: func(current *Object) uint8 {
			return ownerChainPlayerClassLow4EC580(current)
		},
	})
}

func (obj *Object) NeedSync() { // nox_xxx_unitNeedSync_4E44F0
	obj.PendingSyncMask = math.MaxUint32
}

func (obj *Object) MakeUnseen() { // nox_xxx_objectMakeUnseenByNoone_4E44E0
	obj.PendingSyncMask = 0
}

func (obj *Object) SetDialogPortrait(name string) {
	if !obj.Class().Has(object.ClassMonster) {
		return
	}
	obj.UpdateDataMonster().setDialogPortraitName_514E63(name)
}

func (obj *Object) CallInit() {
	CallObjectInit(obj.Init, obj)
}

func (obj *Object) CallUpdate() {
	if obj.Update == nil {
		return
	}
	CallObjectUpdate(obj.Update, obj)
}

func (obj *Object) CallCollide(otherAddress, collisionAddress int) {
	CallObjectCollide(
		obj.Collide,
		obj,
		(*Object)(unsafe.Pointer(uintptr(otherAddress))),
		unsafe.Pointer(uintptr(collisionAddress)),
	)
}

func (obj *Object) SetPickup(cfnc unsafe.Pointer) {
	obj.Pickup.Ptr = cfnc
}

func (obj *Object) CallPickup(owner *Object, reportPickup, reportEquip int) bool {
	if obj.Pickup.Ptr == nil {
		return obj.Server().Objs.DefaultPickup(owner, obj, reportPickup, reportEquip)
	}
	return obj.Pickup.Get()(owner, obj, reportPickup, reportEquip)
}

func (obj *Object) CallDamage(source, weapon Obj, damage int, damageType object.DamageType) bool {
	return CallObjectDamage(
		obj.Damage, obj, ToObject(source), ToObject(weapon), int32(damage), damageType,
	)
}

func (obj *Object) CallDrop(it Obj, pos types.Pointf) bool {
	item := ToObject(it)
	if item == nil {
		return false
	}
	// nox_xxx_drop_4ED790 dispatches through the dropped item's +712
	// callback, while passing the acting object as the first argument.
	fnc := item.Drop.Get()
	if fnc == nil {
		return false
	}
	return fnc(obj, item, &pos) != 0
}

func (obj *Object) CallXfer(context unsafe.Pointer) error {
	addr := obj.Xfer
	var result int32
	if xfer := objXfer[addr]; xfer != nil {
		result = xfer(obj, context)
	} else {
		result = callForeignObjectXfer(addr, obj, context)
	}
	if result == 0 {
		return fmt.Errorf("xfer for %s failed", obj.String())
	}
	return nil
}

func (obj *Object) SetOwner(owner *Object) {
	s := obj.Server()
	if owner == nil {
		s.ObjClearOwner(obj)
		return
	}
	s.ObjSetOwner(owner, obj)
}

func (obj *Object) DisplayName() string {
	ext := obj.GetExt()
	if ext == nil {
		return ""
	}
	return ext.Label
}

func (obj *Object) setDisplayName(name string, cl color.Color) {
	ext := obj.SetExt()
	ext.Label = name
	ext.LabelColor = cl
}

func (obj *Object) SetDisplayName(name string, cl color.Color) {
	obj.setDisplayName(name, cl)
	obj.Server().netSendObjectLabel(obj, name, cl)
}

func (obj *Object) DestroyChat() {
	obj.Server().Nox_xxx_netKillChat_528D00(obj)
}

// ZombieStayDown sets the stay-dead bit on a monster at GAME.EXE 00516C90.
// PE32 file offset 0x116C90.
func (unit *Object) ZombieStayDown() {
	if unit.Class().Has(object.ClassMonster) {
		unit.UpdateDataMonster().StatusFlags |= object.MonStatusStayDead
	}
}

func (obj *Object) IsLocked() bool {
	return obj.Class().Has(object.ClassDoor) && obj.UpdateDataDoor().LockCode != 0
}

func (obj *Object) Lock(lock bool) {
	if !obj.Class().Has(object.ClassDoor) {
		return
	}
	flag, snd := byte(0), sound.SoundUnlock
	if lock {
		flag, snd = 5, sound.SoundLock
	}
	obj.UpdateDataDoor().LockCode = flag
	obj.Server().Audio.EventObj(snd, obj, 0, 0)
}

func (s *Server) IsFish(obj *Object) bool {
	return obj != nil && s.Types.isFish_534B10(obj)
}

// IsRat evaluates GAME.EXE 00534B60, PE32 file offset 0x134B60.
func (s *Server) IsRat(obj *Object) bool {
	if obj == nil {
		return false
	}
	return int(obj.TypeInd) == s.Types.RatID()
}

// IsFrog evaluates GAME.EXE 00534B90, PE32 file offset 0x134B90.
func (s *Server) IsFrog(obj *Object) bool {
	if obj == nil {
		return false
	}
	return int(obj.TypeInd) == s.Types.GreenFrogID()
}

func (s *Server) IsPlant(obj *Object) bool {
	if obj == nil {
		return false
	}
	return UnitIsPlant534A10(obj, s.TypePredicateRuntime534A10()) != 0
}

func (s *Server) IsMimic(obj *Object) bool {
	if obj == nil {
		return false
	}
	// The original predicate loads the object's WORD after name lookup.
	index := s.Types.MimicID()
	return int(obj.TypeInd) == index
}

func (s *Server) ObjClearOwner(obj *Object) {
	s.unitClearOwner4EC300(obj)
}

func (s *Server) ObjSetOwner(owner, obj *Object) {
	s.unitSetOwner4EC290(owner, obj)
}

func (s *Server) IsZombie(obj *Object) bool { // nox_xxx_unitIsZombie_534A40
	if obj == nil {
		return false
	}
	return UnitIsZombie534A40(obj, s.TypePredicateRuntime534A10()) != 0
}

// IsEnemyTo checks the relationship from this object to the target.
func (obj *Object) IsEnemyTo(target *Object) bool {
	if obj == nil || target == nil {
		return false
	}
	if obj == target {
		return false
	}
	return obj.Server().IsEnemyTo(obj, target)
}

// IsEnemyTo evaluates GAME.EXE 005330C0, PE32 file offset 0x1330C0.
func (s *Server) IsEnemyTo(observer, target *Object) bool {
	// The original uses the CarnivorousPlant index to decide when to resolve
	// all three types, before examining either object.
	if s.Types.fast.enemyPlantType_833E54 == 0 {
		s.Types.fast.enemyPlantType_833E54 = uint32(s.Types.IndByID("CarnivorousPlant"))
		s.Types.fast.enemyPolypType_833E58 = uint32(s.Types.IndByID("Polyp"))
		s.Types.fast.enemyWispType_833E5C = uint32(s.Types.IndByID("WillOWisp"))
	}
	if observer == nil || target == nil {
		return false
	}
	if observer == target {
		return false
	}
	if target.Class().HasAny(object.ClassMonster) {
		if targetUpdate := target.UpdateDataMonster(); targetUpdate.StatusFlags.Has(object.MonStatusMorphed) {
			return false
		}
	}
	if observer.Class().HasAny(object.ClassPlayer) && uint32(target.TypeInd) == s.Types.fast.enemyPolypType_833E58 {
		return true
	}
	if observer.Class().HasAny(object.ClassPlayer) && target.Class().HasAny(object.ClassMonsterGenerator) {
		return true
	}
	if observer.Class().HasAny(object.ClassMonster) && target.Class().HasAny(object.ClassMonsterGenerator) {
		return false
	}
	if observer.Class().HasAny(object.ClassPlayer) && target.Class().HasAny(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		return false
	}
	if observer.Class().HasAny(object.ClassMonster) && target.Class().HasAny(object.ClassPlayer) && observer.SubClass().AsMonster().Has(object.MonsterFemaleNPC) {
		return false
	}
	if s.IsFish(observer) || s.IsFrog(observer) {
		return !s.IsFish(target) && !s.IsFrog(target)
	}
	if s.IsRat(observer) {
		return !s.IsRat(target)
	}
	if s.IsFish(target) {
		return false
	}
	if target.Class().HasAny(object.ClassMonster) && target.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		return false
	}
	if observer.Class().HasAny(object.ClassMonster) && observer.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		return false
	}
	if observer.HasEnchant(ENCHANT_CHARMING) || target.HasEnchant(ENCHANT_CHARMING) {
		return false
	}
	if target.Class().HasAny(object.ClassPlayer) {
		if player := target.ControllingPlayer(); player.StatusFlags&PlayerStatusObserver != 0 {
			return false
		}
	}
	// GAME.EXE 00533264 resolves both owner chains after the Charming and
	// observer gates. The effective controllers determine team affiliation.
	observerController := observer.FindOwnerChainPlayer()
	targetController := target.FindOwnerChainPlayer()
	if observerController == targetController {
		return false
	}
	if observerController.TeamPtr().SameAs(targetController.TeamPtr()) {
		return false
	}
	if observerController.Class().HasAny(object.ClassPlayer) && targetController.Class().HasAny(object.ClassMonsterGenerator) {
		return true
	}
	if observerController.Class().HasAny(object.ClassMonster) && targetController.Class().HasAny(object.ClassMonsterGenerator) {
		return false
	}
	if !noxflags.HasGame(noxflags.GameModeQuest) && observer.Class().HasAny(object.ClassMonster) && uint32(target.TypeInd) == s.Types.fast.enemyWispType_833E5C {
		return target.UpdateDataMonster().HasAction(ai.ACTION_FIGHT)
	}
	if observerController.HasTeam() || targetController.HasTeam() {
		return true
	}
	if observerController.Class().HasAny(object.ClassMonster) && targetController.Class().HasAny(object.ClassMonster) {
		return false
	}
	return true
}

func (obj *Object) IsAttackedBy(attacker *Object) bool {
	if attacker == nil {
		return false
	}
	return obj.Server().IsEnemyTo(obj, attacker)
}

func (obj *Object) CanSee(obj2 *Object) bool {
	if obj == nil || obj2 == nil {
		return false
	}
	p1 := obj.Pos()
	p2 := obj2.Pos()
	if abs(p1.X-p2.X) > 512.0 || abs(p1.Y-p2.Y) > 512.0 {
		return false
	}
	return obj.Server().CanInteract(obj, obj2, 0)
}

// MarkObjectsForPlayerResync_4DE4D0 refreshes object visibility after a
// player moves abruptly. GAME.EXE at PE32 file offset 0xDE4D0 preserves the
// known bit for map objects, players, monsters, and destroyed objects.
func (s *Server) MarkObjectsForPlayerResync_4DE4D0(recipientIndex int) {
	const keepKnownClasses = ObjectMapSyncClasses | object.ClassPlayer | object.ClassMonster
	recipientBit := uint32(1) << (uint32(recipientIndex) & 31)
	for worldObject := s.Objs.First(); worldObject != nil; worldObject = worldObject.Next() {
		worldObject.PendingSyncMask |= recipientBit
		if !worldObject.ObjFlags.Has(object.FlagDestroyed) && !worldObject.ObjClass.HasAny(keepKnownClasses) {
			worldObject.KnownPlayerMask &^= recipientBit
		}
	}
}

// ResolvePendingMapObjectLinks_4DAF10 resolves the first matching elevator
// shaft or transporter in the pending list. GAME.EXE PE32 file offset 0xDAF10.
func (s *Server) ResolvePendingMapObjectLinks_4DAF10() {
	for pendingObject := s.Objs.Pending; pendingObject != nil; pendingObject = pendingObject.Next() {
		if pendingObject.Class().Has(object.ClassElevator) {
			elevatorData := pendingObject.UpdateDataElevator()
			for shaft := s.Objs.Pending; shaft != nil; shaft = shaft.Next() {
				if shaft.Class().Has(object.ClassElevatorShaft) && elevatorData.ShaftExtent == shaft.Extent {
					// GAME.EXE 004DAF59 and 004DAF5C store the reciprocal pointers.
					pendingObject.SetElevatorLinkFor(pendingObject.UpdateData, shaft)
					shaft.SetElevatorLinkFor(shaft.UpdateData, pendingObject)
					break
				}
			}
		}
		if pendingObject.Class().Has(object.ClassTransporter) {
			transporterData := pendingObject.UpdateDataTransporter()
			targetExtent := transporterData.TargetExtent
			var targetTransporter *Object
			if targetExtent != 0 {
				for candidate := s.Objs.Pending; candidate != nil; candidate = candidate.Next() {
					if candidate.Class().Has(object.ClassTransporter) && candidate.Extent == targetExtent {
						targetTransporter = candidate
						break
					}
				}
			}
			// The OpenNox fix in 667814f25 also clears the serialized ID for
			// a missing target. GAME.EXE 004DAF7A clears the pointer slot.
			if targetTransporter == nil {
				transporterData.TargetExtent = 0
			}
			pendingObject.SetTransporterTargetFor(transporterData, targetTransporter)
		}
	}
}

// Deprecated: Use ResolvePendingMapObjectLinks_4DAF10.
func (s *Server) AttachPending() {
	s.ResolvePendingMapObjectLinks_4DAF10()
}

// NearestEnemyDistance_5336D0 measures the closest live hostile unit within 1,000 units.
// GAME.EXE 005336DF registers the distance callback at 00533720.
func (s *Server) NearestEnemyDistance_5336D0(searcher *Object) float64 {
	const (
		searchRadius_5336E7    = 1000.0
		noEnemyDistance_583094 = -1.0
	)
	var (
		nearestEnemy           *Object          // PE32 00833C44, saved at 00533774.
		nearestDistanceSquared = float32(1.0e8) // PE32 00833C40, initialized at 005336ED.
	)
	s.Map.EachObjInCircle(searcher.Pos(), searchRadius_5336E7, func(candidate *Object) bool {
		if candidate.Class().HasAny(object.MaskUnits) && s.IsEnemyTo(searcher, candidate) && !candidate.Flags().HasAny(object.FlagDead|object.FlagDestroyed) {
			distanceSquared := pointDistanceSquared53(searcher.Pos(), candidate.Pos())
			// 00533761 compares before the binary32 store and tests x87 C0.
			if !(distanceSquared >= float64(nearestDistanceSquared)) {
				nearestDistanceSquared = pointOnLineSpill57C8A0(distanceSquared)
				nearestEnemy = candidate
			}
		}
		return true
	})
	if nearestEnemy == nil {
		return noEnemyDistance_583094
	}
	return monsterMoveForceSqrtChop53_50D50C(float64(nearestDistanceSquared))
}

func (obj *Object) GetOwnerUnit() *Object {
	for it := obj; it != nil; it = it.ObjOwner {
		if it.Class().HasAny(object.MaskUnits) {
			return it
		}
	}
	return nil
}

const (
	// ObjectMapSyncClasses keep their known bit and refresh their fields at 004DE410.
	ObjectMapSyncClasses = object.ClassImmobile | object.ClassClientPersist
	// ObjectSyncBaselineMask selects the field differences kept by 004DE467 and 00527E13.
	ObjectSyncBaselineMask = uint32(0x0fff)
	// ObjectSyncPendingShift maps a field mask to its pending report bit at 004DE480.
	ObjectSyncPendingShift = 16

	// GAME.EXE 004E4C90 (PE32 0xE4C90) tests these fields individually.
	objectSyncFieldAnimFrame     = uint32(0x001)
	objectSyncFieldHealth        = uint32(0x002)
	objectSyncFieldEnabled       = uint32(0x004)
	objectSyncFieldXStatus       = uint32(0x008)
	objectSyncFieldElevation     = uint32(0x040)
	objectSyncFieldBuffs         = uint32(0x080)
	objectSyncFieldModifierAttrs = uint32(0x200)
	objectSyncFieldNPCAppearance = uint32(0x400)

	objectModifierClasses         = object.ClassFlag | object.ClassWeapon | object.ClassArmor | object.ClassWand
	objectAllRecipientSyncClasses = ObjectMapSyncClasses | object.ClassPlayer // Class mask at 004E469B.
	objectXStatusMinimap          = uint32(0x1)                               // 00417258 marks this bit for minimap tracking.
)

// NeedsSyncField_4E4C90 tests whether an object needs the selected field
// reported when a recipient starts tracking it.
func (obj *Object) NeedsSyncField_4E4C90(fieldMask uint32) bool {
	defaultType := obj.Server().Types.ByInd(int(obj.TypeInd))
	switch fieldMask {
	case objectSyncFieldAnimFrame:
		return obj.SyncAnimFrame != 0
	case objectSyncFieldHealth:
		health := obj.HealthData
		if health == nil || defaultType == nil || defaultType.Health() == nil {
			return false
		}
		return defaultType.Health().Cur != health.Cur
	case objectSyncFieldEnabled:
		return (obj.Flags() ^ defaultType.Flags()).Has(object.FlagEnabled)
	case objectSyncFieldXStatus:
		return defaultType.DefaultXStatusFlags != obj.XStatusFlags
	case objectSyncFieldElevation:
		// GAME.EXE tests only x87 C3 after comparing with zero, so both
		// equal and unordered (NaN) values return false.
		return obj.Elevation < 0.0 || obj.Elevation > 0.0
	case objectSyncFieldBuffs:
		return obj.Buffs != 0
	case objectSyncFieldModifierAttrs:
		return obj.Class().HasAny(objectModifierClasses)
	case objectSyncFieldNPCAppearance:
		return obj.Class().Has(object.ClassMonster) &&
			obj.SubClass().AsMonster().HasAny(object.MonsterNPC|object.MonsterFemaleNPC)
	default:
		return false
	}
}

// UpdateSyncFlags_4E4500 records a field's difference from its baseline and
// marks updates for recipients that already know the object. PE32 0xE4500.
func (obj *Object) UpdateSyncFlags_4E4500(pendingFieldMask, baselineFieldMask uint32, differsFromBaseline bool) {
	for recipientIndex := range obj.RecipientSyncFlags {
		reportFlags := &obj.RecipientSyncFlags[recipientIndex]
		if differsFromBaseline {
			*reportFlags |= baselineFieldMask
		} else {
			*reportFlags &^= baselineFieldMask
		}
		if obj.KnownPlayerMask&(uint32(1)<<recipientIndex) != 0 {
			*reportFlags |= pendingFieldMask
		} else if *reportFlags&baselineFieldMask == 0 {
			*reportFlags &^= pendingFieldMask
		}
	}
}

// 004E46B2 clears the whole baseline before queuing the field for each slot.
func (obj *Object) markSyncFieldForAllRecipients(pendingFieldMask uint32) {
	for recipientIndex := range obj.RecipientSyncFlags {
		reportFlags := &obj.RecipientSyncFlags[recipientIndex]
		*reportFlags = *reportFlags&^ObjectSyncBaselineMask | pendingFieldMask
	}
}

func (obj *Object) markSyncField(fieldMask uint32) {
	pendingFieldMask := fieldMask << ObjectSyncPendingShift
	if obj.Class().HasAny(objectAllRecipientSyncClasses) {
		obj.markSyncFieldForAllRecipients(pendingFieldMask)
		return
	}
	obj.UpdateSyncFlags_4E4500(pendingFieldMask, fieldMask, obj.NeedsSyncField_4E4C90(fieldMask))
}

func (obj *Object) SetOnOff(enabled bool) { // nox_xxx_unitSetOnOff_4E4670
	obj.NeedSync()
	if enabled {
		obj.ObjFlags |= object.FlagEnabled
	} else {
		obj.ObjFlags &^= object.FlagEnabled
	}
	obj.markSyncField(objectSyncFieldEnabled)
}

func (obj *Object) Raise(elevation float32) { // nox_xxx_unitRaise_4E46F0
	// The original x87 FCOMP path tests C3 only. Both equal and unordered
	// (NaN) comparisons leave the object untouched.
	if !(obj.Elevation < elevation || obj.Elevation > elevation) {
		return
	}
	obj.NeedSync()
	obj.Elevation = elevation
	obj.markSyncField(objectSyncFieldElevation)
}

func (obj *Object) MarkAnimFrame(frame uint32) { // nox_xxx_servMarkObjAnimFrame_4E4880
	obj.NeedSync()
	obj.SyncAnimFrame = frame
	obj.markSyncField(objectSyncFieldAnimFrame)
}

func (obj *Object) SetXStatus(statusMask uint32) { // nox_xxx_unitSetXStatus_4E4800
	obj.XStatusFlags |= statusMask
	if statusMask == objectXStatusMinimap {
		return
	}
	obj.NeedSync()
	obj.markSyncField(objectSyncFieldXStatus)
}

func (obj *Object) UnsetXStatus(statusMask uint32) { // nox_xxx_unitUnsetXStatus_4E4780
	if obj.XStatusFlags&statusMask == 0 {
		return
	}
	obj.XStatusFlags &^= statusMask
	if statusMask == objectXStatusMinimap {
		return
	}
	obj.NeedSync()
	obj.markSyncField(objectSyncFieldXStatus)
}

// SetBuffFlags implements nox_xxx_setUnitBuffFlags_4E48F0. The callback keeps
// the legacy protection table outside server while resolving Player through
// the native runtime layout instead of the original 32-bit byte offsets.
func (obj *Object) SetBuffFlags(buffMask uint32, resetPlayerProtection func(*Player, uint32)) {
	obj.NeedSync()
	obj.Buffs = buffMask
	if obj.Class().Has(object.ClassPlayer) {
		resetPlayerProtection(obj.UpdateDataPlayer().Player, buffMask)
	}
	obj.markSyncField(objectSyncFieldBuffs)
}

// SetModifierAttrs applies the state-changing part of
// nox_xxx_modifSetItemAttrs_4E4990. The legacy wrapper keeps the original
// TeamBase cache and mixed pointer/integer return convention; this method owns
// the pointer-width-independent eligibility, copy, and synchronization rules.
func (obj *Object) SetModifierAttrs(attrs *ModifierInitData, teamBase uint32) bool {
	// 004E49A3 tests mask 0x047F0000 before checking the modifier slots.
	const wandsAllowingEmptyModifiers = object.WeaponStaffSulphorousFlare | object.WeaponStaffSulphorousShower |
		object.WeaponStaffLightning | object.WeaponStaffFireball | object.WeaponStaffTripleFireball |
		object.WeaponStaffForceOfNature | object.WeaponStaffDeathRay | object.WeaponStaffOblivionOrb
	allowEmptyModifiers := obj.Class().Has(object.ClassWand) && obj.SubClass().AsWeapon().HasAny(wandsAllowingEmptyModifiers)
	if !allowEmptyModifiers && !attrs.HasModifiers() {
		return false
	}
	if !obj.Class().HasAny(objectModifierClasses) && uint32(obj.TypeInd) != teamBase {
		return false
	}

	obj.NeedSync()
	*obj.InitDataModifier() = *attrs
	obj.markSyncField(objectSyncFieldModifierAttrs)
	return true
}

// ClearMonsterPaths_5346D0 clears the detailed and waypoint path counts at
// PE32 MonsterUpdateData offsets +0x08 and +0x128.
func (obj *Object) ClearMonsterPaths_5346D0() {
	ud := obj.UpdateDataMonster()
	ud.DetailedPathCount = 0
	ud.WaypointCount = 0
}

func (obj *Object) SetColor(ind int, cl color.Color) {
	if obj.Class().Has(object.ClassMonster) {
		ud := obj.UpdateDataMonster()
		if ind >= 0 && ind < len(ud.Color) {
			ccl := AsColor3(cl)
			obj.SetNPCColor_4E4A90(byte(ind), &ccl)
		}
	} else if obj.Class().Has(object.ClassPlayer) {
		if obj.UpdateData == nil {
			return
		}
		if p := obj.ControllingPlayer(); p != nil {
			p.setMaterialColor(ind, cl)
		}
	}
}

func (obj *Object) SetShopText(id strman.ID) {
	if obj == nil {
		return
	}
	if !obj.Class().Has(object.ClassMonster) {
		return
	} else if !obj.SubClass().AsMonster().Has(object.MonsterShopkeeper) {
		return
	}
	idata := obj.InitDataShopkeeper()
	alloc.StrCopyZero(idata.ShopText[:], string(id))
}

func (obj *Object) Inventory() []*Object {
	var out []*Object
	for p := obj.FirstItem(); p != nil; p = p.NextItem() {
		out = append(out, p)
	}
	return out
}

func (obj *Object) Equipment() []*Object {
	var out []*Object
	for p := obj.FirstItem(); p != nil; p = p.NextItem() {
		if p.Flags().Has(object.FlagEquipped) {
			out = append(out, p)
		}
	}
	return out
}

func (obj *Object) HasEquipment(item *Object) bool {
	if !obj.HasItem(item) {
		return false
	}
	return item.Flags().Has(object.FlagEquipped)
}

func (obj *Object) OwnedObjects() []*Object {
	var out []*Object
	for p := obj.FirstOwned(); p != nil; p = p.NextOwned() {
		out = append(out, p)
	}
	return out
}

// ClearPendingSyncFlags_527E00 keeps the low twelve baseline bits for each recipient.
func (obj *Object) ClearPendingSyncFlags_527E00() {
	for recipientIndex := range obj.RecipientSyncFlags {
		obj.RecipientSyncFlags[recipientIndex] &= ObjectSyncBaselineMask
	}
}

type debugObjectHealth struct {
	Current uint16 `json:"current"`
	Maximum uint16 `json:"maximum"`
}

func (obj *Object) debugHealth() *debugObjectHealth {
	if obj.HealthData == nil {
		return nil
	}
	return &debugObjectHealth{Current: obj.HealthData.Cur, Maximum: obj.HealthData.Max}
}

type debugObject struct {
	Ind                 int                 `json:"ind"`
	ID                  string              `json:"id,omitempty"`
	ScriptID            int                 `json:"script_id,omitempty"`
	Enabled             bool                `json:"enabled"`
	Class               object.Class        `json:"class"`
	Flags               object.Flags        `json:"flags,omitempty"`
	MonsterClass        object.MonsterClass `json:"monster_class,omitempty"`
	ArmorClass          object.ArmorClass   `json:"armor_class,omitempty"`
	WeaponClass         object.WeaponClass  `json:"weapon_class,omitempty"`
	OtherClass          object.OtherClass   `json:"other_class,omitempty"`
	Type                *debugObjectType    `json:"type"`
	FacingDirection     Dir16               `json:"dir1,omitempty"`
	NextFacingDirection Dir16               `json:"dir2,omitempty"`
	Pos                 types.Pointf        `json:"pos"`
	Z                   float32             `json:"z,omitempty"`
	Vel                 types.Pointf        `json:"vel,omitempty"`
	Force               types.Pointf        `json:"force,omitempty"`
	Mass                float32             `json:"mass,omitempty"`
	Health              *debugObjectHealth  `json:"health,omitempty"`
	Team                *debugTeamInfo      `json:"team,omitempty"`
	Inventory           []*debugObject      `json:"inventory,omitempty"`
	Equipment           []*debugObject      `json:"equipment,omitempty"`
	OwnedObjects        []*debugObject      `json:"field_516,omitempty"` // The legacy JSON key uses the PE32 owned-list offset.
}

func (obj *Object) dump() *debugObject {
	if obj == nil {
		return nil
	}
	var inv []*debugObject
	for _, it := range obj.Inventory() {
		inv = append(inv, it.dump())
	}
	var euip []*debugObject
	for _, it := range obj.Equipment() {
		euip = append(euip, it.dump())
	}
	var ownedObjects []*debugObject
	for _, it := range obj.OwnedObjects() {
		ownedObjects = append(ownedObjects, it.dump())
	}
	return &debugObject{
		Ind:                 obj.Ind(),
		ScriptID:            int(obj.ScriptIDVal),
		ID:                  obj.ID(),
		Enabled:             obj.IsEnabled(),
		Class:               obj.Class(),
		Flags:               obj.Flags(),
		MonsterClass:        obj.MonsterClass(),
		ArmorClass:          obj.ArmorClass(),
		WeaponClass:         obj.WeaponClass(),
		OtherClass:          obj.OtherClass(),
		Type:                obj.ObjectTypeC().dump(),
		FacingDirection:     obj.Dir1(),
		NextFacingDirection: obj.Dir2(),
		Pos:                 obj.Pos(),
		Z:                   obj.Elevation,
		Vel:                 obj.Vel(),
		Force:               obj.Force(),
		Mass:                obj.Mass,
		Health:              obj.debugHealth(),
		Team:                obj.Team().dump(),
		Inventory:           inv,
		Equipment:           euip,
		OwnedObjects:        ownedObjects,
	}
}

func (obj *Object) MarshalJSON() ([]byte, error) {
	return json.Marshal(obj.dump())
}
