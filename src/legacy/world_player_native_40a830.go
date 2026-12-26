package legacy

import (
	"encoding/binary"
	"runtime"
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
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
	return countNonEliminated40A830(worldPlayerRuntimeCurrent40A830(), team)
}

// CountNonEliminatedPlayersInTeamInWorld_40A830 counts the match's linked
// players and applies the original observer and dedicated host exclusions.
func CountNonEliminatedPlayersInTeamInWorld_40A830(world *server.Server, team *server.Team) int {
	return int(countNonEliminated40A830(matchRosterRuntime40A830(world), team))
}

func countNonEliminated40A830(r *worldPlayerRuntime40A830, team *server.Team) int32 {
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

func hasMatchOpponentsNative40A8A0() int32 {
	return hasMatchOpponents40A8A0(worldPlayerRuntimeCurrent40A830())
}

// HasMatchOpponentsInWorld_40A8A0 tests whether at least two players or teams qualify.
func HasMatchOpponentsInWorld_40A8A0(world *server.Server) int {
	return int(hasMatchOpponents40A8A0(matchRosterRuntime40A830(world)))
}

func matchRosterRuntime40A830(world *server.Server) *worldPlayerRuntime40A830 {
	if world == nil || world == activeGameSettingsWorld() {
		return worldPlayerRuntimeCurrent40A830()
	}
	return &worldPlayerRuntime40A830{
		PlayerFirst:       world.Players.First,
		PlayerNext:        world.Players.Next,
		UnitFirst:         world.Players.FirstUnit,
		UnitNext:          world.Players.NextUnit,
		TeamFirst:         world.Teams.First,
		TeamNext:          world.Teams.Next,
		TeamContains:      world.Teams.ContainsLinkedObject_419180,
		EngineNoRendering: func() bool { return noxflags.HasEngine(noxflags.EngineNoRendering) },
		GameplayTeams: func() bool {
			return GameplayFlagsInWorld_417D90(world).Has(noxflags.GameplayUseTeams)
		},
		ReportPlayerScore: world.ReportPlayerScore_4D8EF0,
	}
}

func hasMatchOpponents40A8A0(r *worldPlayerRuntime40A830) int32 {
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
	return itemArmorValue415C00(item, true)
}

func itemArmorValue415C00(item *server.Object, allowForeign bool) float64 {
	if item == nil || !item.ObjClass.Has(object.ClassArmor) {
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
		worldPlayerCallDefend415C00(effect.Defend.Callback, effect, item, &value, allowForeign)
	}
	runtime.KeepAlive(definition)
	runtime.KeepAlive(item)
	runtime.KeepAlive(effect)
	return float64(value)
}

// GAME.EXE 00416E50 (PE32 file offset 0x16E50) clears each player's score and deaths.
func resetPlayerScores_416E50(reportScores int32) unsafe.Pointer {
	resetPlayerScoresWithRoster_416E50(worldPlayerRuntimeCurrent40A830(), reportScores)
	return nil
}

func resetPlayerScoresWithRoster_416E50(roster *worldPlayerRuntime40A830, reportScores int32) {
	for player := roster.PlayerFirst(); player != nil; player = roster.PlayerNext(player) {
		player.Score, player.DeathCount = 0, 0
		if reportScores != 0 && player.PlayerUnit != nil {
			roster.ReportPlayerScore(player.PlayerUnit)
		}
	}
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
	return sendAllStatus4175C0(recipient, worldPlayerRuntimeCurrent40A830())
}

func (q *ImportantPacketQueue) sendJoinPlayerStatuses_4175C0(world *server.Server, recipient *server.Player) {
	if q.world == nil {
		sendAllStatusNative4175C0(recipient)
		return
	}
	sendAllStatus4175C0(recipient, &worldPlayerRuntime40A830{
		PlayerFirst: world.Players.First,
		PlayerNext:  world.Players.Next,
		Send: func(index int32, packet []byte) int32 {
			return q.enqueueImportantPacket_4E5030(index, packet, nil, 0, server.ImportantPacketSequenced)
		},
	})
}

func sendAllStatus4175C0(recipient *server.Player, r *worldPlayerRuntime40A830) unsafe.Pointer {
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

type worldTileCell411160 = server.FloorCell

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

func worldTileCellInRow(row unsafe.Pointer, index int32) *worldTileCell411160 {
	return (*worldTileCell411160)(unsafe.Add(row, uintptr(index)*unsafe.Sizeof(worldTileCell411160{})))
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
	return tileFromPointInWorld411160(point, nil)
}

func tileFromPointInWorld411160(point *types.Pointf, world *server.Server) int32 {
	defer runtime.KeepAlive(point)
	i, dx := worldTileAxis411160(point.X)
	j, dy := worldTileAxis411160(point.Y)
	if int32(uint32(i)-1) <= 0 || i >= 127 || int32(uint32(j)-1) <= 0 || j >= 127 {
		return -1
	}
	var row, previous unsafe.Pointer
	var grid [][]worldTileCell411160
	if world == nil {
		head := *(*unsafe.Pointer)(worldTileHeadCell411160())
		if head == nil {
			return -1
		}
		row, previous = worldTileRow411160(head, i), worldTileRow411160(head, i-1)
		if row == nil || previous == nil {
			return -1
		}
	} else {
		grid = world.Floor.Columns()
		if len(grid) == 0 {
			return -1
		}
	}
	column, layerRow := i, j
	upper := false
	var xy [2]int32
	if dx <= dy {
		if 46-dx <= dy {
			xy = [2]int32{dx, dy - 23}
		} else {
			column, upper = i-1, true
			xy = [2]int32{dx + 23, dy}
		}
	} else if 46-dx <= dy {
		upper = true
		xy = [2]int32{dx - 23, dy}
	} else {
		layerRow = j - 1
		xy = [2]int32{dx, dy + 23}
	}
	var cell *worldTileCell411160
	if world != nil {
		cell = &grid[column][layerRow]
	} else {
		if column == i-1 {
			row = previous
		}
		cell = worldTileCellInRow(row, layerRow)
	}
	var initial int32
	var list *tileListNativeNode411350
	if upper {
		initial, list = cell.Upper.TileIndex, cell.UpperEdges
	} else {
		initial, list = cell.Lower.TileIndex, cell.LowerEdges
	}
	if list != nil {
		return resolveFloorTileAtPointInWorld_411350(world, unsafe.Pointer(list), unsafe.Pointer(&xy[0]), initial)
	}
	return initial
}
func tileAllowsTeleportNative411A90(point *types.Pointf) int32 {
	return tileAllowsTeleportInWorld411A90(point, nil)
}

func tileAllowsTeleportInWorld411A90(point *types.Pointf, world *server.Server) int32 {
	var cache *[5]int32
	if world == nil {
		cache = memmap.PtrT[[5]int32](0x587000, 26516)
	} else {
		cache = world.FloorTiles.TeleportBlockedIndices()
	}
	if cache[1] == -1 {
		names := [...]string{"WaterNoTeleport", "WaterDeepNoTeleport", "WaterShallowNoTeleport", "WaterSwampDeepNoTeleport", "WaterSwampShallowNoTeleport"}
		definitions := &floorTileDefinitionsInWorld(world).Definitions
		for i := range definitions {
			name := definitions[i].Name()
			for k, expected := range names {
				if name == expected {
					cache[k] = int32(i)
					break
				}
			}
		}
	}
	value := tileFromPointInWorld411160(point, world)
	for _, cached := range cache {
		if value == cached {
			return 1
		}
	}
	return 0
}
