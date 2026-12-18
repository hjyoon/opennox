package legacy

import (
	"encoding/binary"
	"runtime"
	"unsafe"

	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

// Only external service boundaries are replaceable. Object fields and wire
// widths below always use the actual native layouts and original DWORDs.
type worldPlayerRuntime40A830 struct {
	PlayerFirst              func() *server.Player
	PlayerNext               func(*server.Player) *server.Player
	UnitFirst                func() *server.Object
	UnitNext                 func(*server.Object) *server.Object
	TeamFirst                func() *server.Team
	TeamNext                 func(*server.Team) *server.Team
	TeamContains             func(*server.ObjectTeam, server.TeamID) bool
	EngineNoRendering        func() bool
	GameplayTeams            func() bool
	GameFlag                 func(uint32) uint32
	GameFlags                func() uint32
	MatchTimerEnabled        func() int32
	GameModeTimeLimitMinutes func(int16) byte
	ResetMatchTimerDeadline  func()
	SetMatchTimerEnabled     func(int32) int32
	Send                     func(int32, []byte) int32
	ReportPlayerScore        func(*server.Object)
	Minimap                  func(mark bool, index byte, object *server.Object, flags uint32)
	WallCreate               func(int32, int32) *server.Wall
	WallAttach               func(*server.Wall, *server.Object) unsafe.Pointer
	ArmorDefinition          func(uint16) *server.Modifier
	CompareNames             func(*uint16, *uint16) int32
}

type worldPlayerRuntimeFrame40A830 struct {
	value    *worldPlayerRuntime40A830
	previous *worldPlayerRuntimeFrame40A830
}

var worldPlayerRuntimeStack40A830 *worldPlayerRuntimeFrame40A830

// Serial scopes, including nested callbacks. These are service hooks, not a
// substitute for the entry algorithms or a PE/native physical-fault model.
func pushWorldPlayerRuntime40A830(value *worldPlayerRuntime40A830) func() {
	frame := &worldPlayerRuntimeFrame40A830{value, worldPlayerRuntimeStack40A830}
	worldPlayerRuntimeStack40A830 = frame
	return func() {
		if worldPlayerRuntimeStack40A830 != frame {
			panic("world/player runtime LIFO")
		}
		worldPlayerRuntimeStack40A830 = frame.previous
	}
}
func worldPlayerRuntimeCurrent40A830() *worldPlayerRuntime40A830 {
	if f := worldPlayerRuntimeStack40A830; f != nil {
		return f.value
	}
	return &worldPlayerDefaults40A830
}

func worldPlayerForUnit40A830(unit *server.Object) *server.Player {
	return (*server.PlayerUpdateData)(unit.UpdateData).Player
}
func countNonEliminatedNative40A830(team *server.Team) int32 {
	r := worldPlayerRuntimeCurrent40A830()
	var count int32
	for unit := r.UnitFirst(); unit != nil; unit = r.UnitNext(unit) {
		if r.TeamContains(&unit.TeamVal, team.IDVal) {
			player := worldPlayerForUnit40A830(unit)
			if player.StatusFlags&1 == 0 && (player.PlayerInd != 31 || !r.EngineNoRendering()) {
				count++
			}
		}
	}
	runtime.KeepAlive(team)
	return count
}

// hasMatchOpponentsNative40A8A0 tests whether at least two players or teams
// qualify as participants under the active team rules.
func hasMatchOpponentsNative40A8A0() int32 {
	r := worldPlayerRuntimeCurrent40A830()
	count := int32(0)
	if !r.GameplayTeams() {
		for p := r.PlayerFirst(); p != nil; p = r.PlayerNext(p) {
			if p.PlayerUnit != nil {
				flags := p.StatusFlags
				if flags&1 == 0 || flags&0x20 != 0 {
					count++
				}
			}
		}
	} else {
		for team := r.TeamFirst(); team != nil; team = r.TeamNext(team) {
			unit := r.UnitFirst()
			for unit != nil {
				if r.TeamContains(&unit.TeamVal, team.IDVal) {
					flags := worldPlayerForUnit40A830(unit).StatusFlags
					if flags&1 == 0 || flags&0x20 != 0 {
						break
					}
				}
				unit = r.UnitNext(unit)
			}
			if unit != nil {
				count++
			}
		}
	}
	if count > 1 {
		return 1
	}
	return 0
}
func cliCanTalkNative4100F0(text *uint16) int32 {
	defer runtime.KeepAlive(text)
	for p := unsafe.Pointer(text); ; p = unsafe.Add(p, 2) {
		value := *(*uint16)(p)
		if value == 0 {
			return 1
		}
		if value&0xff00 != 0 {
			return 0
		}
	}
}
func doorAttachWallNative410360(object *server.Object, x, y int32) unsafe.Pointer {
	r := worldPlayerRuntimeCurrent40A830()
	wall := r.WallCreate(x, y)
	result := r.WallAttach(wall, object)
	runtime.KeepAlive(object)
	return result
}
func modifierNextNative4133C0(modifier *server.ModifierEff) *server.ModifierEff {
	return modifier.Next()
}
func checkPauseNative413A50() int32 {
	return int32(worldPlayerRuntimeCurrent40A830().GameFlag(0x40000))
}
func itemDefendNative415C00(item *server.Object) float64 {
	if item == nil || uint32(item.ObjClass)&0x02000000 == 0 {
		return 0
	}
	attributes := (*server.ModifierInitData)(item.InitData)
	definition := worldPlayerRuntimeCurrent40A830().ArmorDefinition(item.TypeInd)
	if definition == nil {
		return 0
	}
	value := definition.DamageCoefficientOrArmor
	var effect *server.ModifierEff
	if attributes != nil {
		effect = attributes.Modifiers[0]
	}
	if effect != nil && effect.Defend.Callback != nil {
		worldPlayerCallDefend415C00(effect.Defend.Callback, effect, item, &value)
	}
	runtime.KeepAlive(definition)
	runtime.KeepAlive(item)
	runtime.KeepAlive(effect)
	return float64(value)
}

// GAME.EXE 00416590 (PE32 file offset 0x16590) indexes the records at 0062F048.
func gameSettingsRecordOffset_416590(index int32) uintptr {
	// Preserve the 32-bit offset arithmetic before computing a native pointer.
	off := int32(uint32(GameSettingsRecordTableOffset_62F048) + server.SettingsRecordSizePE32*uint32(index))
	return uintptr(int64(off))
}

func gameSettingsRecordPointer_416590(index int32) unsafe.Pointer {
	return memmap.PtrOff(0x5D4594, gameSettingsRecordOffset_416590(index))
}
func settingsAcquiredNative4169D0(value int32) int32 {
	*(*uint32)(memmap.PtrOff(0x5D4594, clientGameSettingsAcquiredOffset_62F18C)) = uint32(value)
	return value
}

// GAME.EXE 00416E50 (PE32 file offset 0x16E50) clears each player's score and deaths.
func resetPlayerScores_416E50(reportScores int32) unsafe.Pointer {
	runtime := worldPlayerRuntimeCurrent40A830()
	for player := runtime.PlayerFirst(); player != nil; player = runtime.PlayerNext(player) {
		player.Score, player.DeathCount = 0, 0
		if reportScores != 0 && player.PlayerUnit != nil {
			runtime.ReportPlayerScore(player.PlayerUnit)
		}
	}
	return nil
}
func playerByNameNative4170D0(name *uint16) *server.Player {
	if name == nil {
		return nil
	}
	r := worldPlayerRuntimeCurrent40A830()
	defer runtime.KeepAlive(name)
	for p := r.PlayerFirst(); p != nil; p = r.PlayerNext(p) {
		if r.CompareNames(&p.NameFinal[0], name) == 0 {
			return p
		}
	}
	return nil
}
func minimapAllNative417470(object *server.Object, flags uint32, mark bool) unsafe.Pointer {
	r := worldPlayerRuntimeCurrent40A830()
	defer runtime.KeepAlive(object)
	for p := r.PlayerFirst(); p != nil; p = r.PlayerNext(p) {
		r.Minimap(mark, p.PlayerInd, object, flags)
	}
	return nil
}
func playerUnsetNative417530(player *server.Player, mask uint32) byte {
	r := worldPlayerRuntimeCurrent40A830()
	player.StatusFlags &^= mask // before every service
	result := r.GameFlag(1)
	if result != 0 {
		if mask&1 != 0 {
			result = r.GameFlag(128)
			if result == 0 {
				result = uint32(hasMatchOpponentsNative40A8A0())
				if result != 0 {
					result = uint32(r.MatchTimerEnabled())
					if result == 0 {
						mode := r.GameModeTimeLimitMinutes(int16(uint16(r.GameFlags())))
						result = result&0xffffff00 | uint32(mode)
						if mode != 0 {
							r.ResetMatchTimerDeadline()
							result = result&0xffffff00 | uint32(byte(r.SetMatchTimerEnabled(1)))
						}
					}
				}
			}
		}
		if mask&0x423 != 0 {
			result = result&0xffffff00 | uint32(byte(netReportStatusNative417630(player)))
		}
	}
	runtime.KeepAlive(player)
	return byte(result) // public C char only
}
func sendAllStatusNative4175C0(recipient *server.Player) unsafe.Pointer {
	r := worldPlayerRuntimeCurrent40A830()
	defer runtime.KeepAlive(recipient)
	for p := r.PlayerFirst(); p != nil; p = r.PlayerNext(p) {
		var packet [7]byte
		packet[0] = 106
		binary.LittleEndian.PutUint16(packet[1:], uint16(p.NetCodeVal))
		index := recipient.PlayerInd // live recipient read between NetCode and flags
		binary.LittleEndian.PutUint32(packet[3:], p.StatusFlags&0x423)
		r.Send(int32(index), packet[:])
	}
	return nil
}
func netReportStatusNative417630(player *server.Player) int32 {
	r := worldPlayerRuntimeCurrent40A830()
	defer runtime.KeepAlive(player)
	code := uint16(player.NetCodeVal)
	flags := player.StatusFlags & 0x423
	var packet [7]byte
	packet[0] = 106
	binary.LittleEndian.PutUint16(packet[1:], code)
	binary.LittleEndian.PutUint32(packet[3:], flags)
	return r.Send(255, packet[:])
}

// Native row geometry comes from the actual C owners, never a packed PE
// pointer field or a Go shadow of the production row table.
type worldTileCell411160 struct {
	LayerFlags, Reserved byte                      // PE32 offsets 0x00 and 0x01. Low flag bits mark the upper and lower layers.
	ReservedWord         uint16                    // PE32 offset 0x02.
	UpperTileIndex       int32                     // PE32 +0x04.
	UpperVariantIndex    int32                     // PE32 +0x08.
	UpperEdgeIndex       int32                     // PE32 +0x0C. Third field transferred by 00422A92.
	UpperEdgeVariant     int32                     // PE32 +0x10. Fourth field transferred by 00422AB2.
	UpperEdges           *tileListNativeNode411350 // PE32 offset 0x14.
	LowerTileIndex       int32                     // PE32 +0x18.
	LowerVariantIndex    int32                     // PE32 +0x1C.
	LowerEdgeIndex       int32                     // PE32 +0x20. Lower layer uses the same wire fields.
	LowerEdgeVariant     int32                     // PE32 +0x24.
	LowerEdges           *tileListNativeNode411350 // PE32 offset 0x28.
}

func tileAllocNative410F60() int32 {
	floorCache.valid = false
	cap := worldTileCapacity411160()
	head := worldTileCalloc411160(uintptr(cap), unsafe.Sizeof(unsafe.Pointer(nil)))
	*(*unsafe.Pointer)(worldTileHeadCell411160()) = head
	if head == nil {
		return 0
	}
	for i := int32(0); i < cap; i++ {
		row := worldTileCalloc411160(uintptr(cap), unsafe.Sizeof(worldTileCell411160{}))
		*(*unsafe.Pointer)(unsafe.Add(head, uintptr(i)*unsafe.Sizeof(unsafe.Pointer(nil)))) = row
		if row == nil {
			return 0
		} // preserve partial allocation and no rollback
	}
	return 1
}
func tileFreeNative410FC0() {
	floorCache.valid = false
	for i := int32(0); i < worldTileCapacity411160(); i++ {
		head := *(*unsafe.Pointer)(worldTileHeadCell411160())
		row := *(*unsafe.Pointer)(unsafe.Add(head, uintptr(i)*unsafe.Sizeof(unsafe.Pointer(nil))))
		if row != nil {
			worldTileFree411160(row)
		}
	}
	// Current C frees rows only; it neither frees nor clears the head/slots.
}
func worldTileRow411160(head unsafe.Pointer, index int32) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Add(head, uintptr(index)*unsafe.Sizeof(unsafe.Pointer(nil))))
}

// worldTileAxis411160 reproduces the two stores for each coordinate in
// GAME.EXE 0041116A–004111C3. Only the grid index uses the binary32 reciprocal
// at 00582C58. Both results are stored toward zero before integer conversion.
func worldTileAxis411160(value float32) (index, offset int32) {
	const inverseTileWidth_582C58 = float64(float32(1.0 / 46.0))
	shifted := legacycrt.Add53TowardZero(float64(value), 11.5)
	scaled := legacycrt.Mul53TowardZero(shifted, inverseTileWidth_582C58)
	index = server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(scaled))
	offset = server.X87TruncateSignedDWORD419A70(legacycrt.Float32TowardZero(shifted)) % 46
	return index, offset
}

func tileFromPointNative411160(point *types.Pointf) int32 {
	defer runtime.KeepAlive(point)
	i, dx := worldTileAxis411160(point.X)
	j, dy := worldTileAxis411160(point.Y)
	if int32(uint32(i)-1) <= 0 || i >= 127 || int32(uint32(j)-1) <= 0 || j >= 127 {
		return -1
	}
	head := *(*unsafe.Pointer)(worldTileHeadCell411160())
	if head == nil {
		return -1
	}
	row, previous := worldTileRow411160(head, i), worldTileRow411160(head, i-1)
	if row == nil || previous == nil {
		return -1
	} // current transition policy
	var cell *worldTileCell411160
	var initial int32
	var list *tileListNativeNode411350
	var xy [2]int32
	if dx <= dy {
		if 46-dx <= dy {
			cell = (*worldTileCell411160)(unsafe.Add(row, uintptr(j)*unsafe.Sizeof(worldTileCell411160{})))
			initial, list = cell.LowerTileIndex, cell.LowerEdges
			xy = [2]int32{dx, dy - 23}
		} else {
			cell = (*worldTileCell411160)(unsafe.Add(previous, uintptr(j)*unsafe.Sizeof(worldTileCell411160{})))
			initial, list = cell.UpperTileIndex, cell.UpperEdges
			xy = [2]int32{dx + 23, dy}
		}
	} else if 46-dx <= dy {
		cell = (*worldTileCell411160)(unsafe.Add(row, uintptr(j)*unsafe.Sizeof(worldTileCell411160{})))
		initial, list = cell.UpperTileIndex, cell.UpperEdges
		xy = [2]int32{dx - 23, dy}
	} else {
		cell = (*worldTileCell411160)(unsafe.Add(row, uintptr(j-1)*unsafe.Sizeof(worldTileCell411160{})))
		initial, list = cell.LowerTileIndex, cell.LowerEdges
		xy = [2]int32{dx, dy + 23}
	}
	if list != nil {
		return resolveFloorTileAtPoint_411350(unsafe.Pointer(list), unsafe.Pointer(&xy[0]), initial)
	}
	return initial
}
func tileAllowsTeleportNative411A90(point *types.Pointf) int32 {
	cache := unsafe.Slice((*int32)(memmap.PtrOff(0x587000, 26516)), 5)
	if cache[1] == -1 {
		names := [...]string{"WaterNoTeleport", "WaterDeepNoTeleport", "WaterShallowNoTeleport", "WaterSwampDeepNoTeleport", "WaterSwampShallowNoTeleport"}
		for i, def := range worldTileDefinitions411160() {
			name := def.Name()
			for k, expected := range names {
				if name == expected {
					cache[k] = int32(i)
					break
				}
			}
		}
	}
	value := tileFromPointNative411160(point)
	for _, cached := range cache {
		if value == cached {
			return 1
		}
	}
	return 0
}
