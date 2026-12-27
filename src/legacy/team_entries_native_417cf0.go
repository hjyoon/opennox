package legacy

import (
	"math"
	"runtime"
	"unsafe"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/server"
)

// All links refer to actual native Object/Player/Team owners. DWORD fields and
// the 18-byte wire prefix retain their original widths.
type teamEntriesRuntime417CF0 struct {
	RemoveActiveTeams  func() int32
	MapFlagCount       func() int32
	ActiveTeamCount    func() byte
	SetGameplayFlags   func(uint32)
	AutoAssignPlayers  func(int32)
	FirstTeam          func() *server.Team
	NextTeam           func(*server.Team) *server.Team
	FirstPlayerUnit    func() *server.Object
	NextPlayerUnit     func(*server.Object) *server.Object
	TeamByID           func(server.TeamID) *server.Team
	LocalPlayerNetCode func() uint32
	NoRendering        func() bool
	ChangeMembership   func(*server.ObjectTeam, *server.Team, int32)
	AttachMember       func(server.TeamID, *server.ObjectTeam, int32)
	AddRosterTeam      func(*server.Team)
	CoopTeams          func() bool
	Alloc              func(uintptr) unsafe.Pointer
	Free               func(unsafe.Pointer)
	Send               func(unsafe.Pointer, int)
}

type teamEntriesFrame417CF0 struct {
	Runtime  *teamEntriesRuntime417CF0
	Previous *teamEntriesFrame417CF0
}

var teamEntriesHead417CF0 *teamEntriesFrame417CF0

func pushTeamEntriesRuntime417CF0(value *teamEntriesRuntime417CF0) func() {
	f := &teamEntriesFrame417CF0{value, teamEntriesHead417CF0}
	teamEntriesHead417CF0 = f
	return func() {
		if teamEntriesHead417CF0 != f {
			panic("team entry runtime pop order")
		}
		teamEntriesHead417CF0 = f.Previous
	}
}

func teamEntriesCurrent417CF0() *teamEntriesRuntime417CF0 {
	if teamEntriesHead417CF0 != nil {
		return teamEntriesHead417CF0.Runtime
	}
	return &teamEntriesDefaults417CF0
}

// GAME.EXE 00417CF2 calls the active team removal at 00419030 with notification disabled.
func removeActiveTeams_417CF0() int32 { return teamEntriesCurrent417CF0().RemoveActiveTeams() }

func mapFlagObjectCount_417DC0() int32 { return teamEntriesCurrent417CF0().MapFlagCount() }

func registeredTeamCount_417DE0() byte {
	rt := teamEntriesCurrent417CF0()
	return countRegisteredTeams_417DE0(rt.FirstTeam, rt.NextTeam)
}

func mapFlagObjectCountInWorld_417DC0(world *server.Server) int32 {
	if usesSharedMapState(world) {
		return mapFlagObjectCount_417DC0()
	}
	return int32(*flagObjectCountInWorld_654D58(world))
}

func registeredTeamCountInWorld_417DE0(world *server.Server) byte {
	if usesSharedMapState(world) {
		return registeredTeamCount_417DE0()
	}
	return countRegisteredTeams_417DE0(world.Teams.First, world.Teams.Next)
}

func countRegisteredTeams_417DE0(first func() *server.Team, next func(*server.Team) *server.Team) byte {
	var count byte
	for team := first(); team != nil; team = next(team) {
		// GAME.EXE 00417DEC reads the private team ID at PE32 Team +0x3C.
		if team.PrivateTeamID() != 0 {
			count++ // original char result wraps at eight bits.
		}
	}
	return count
}

func enableTeamAutoAssign_418390() int32 {
	rt := teamEntriesCurrent417CF0()
	if rt.ActiveTeamCount() == 0 {
		return 0
	}
	rt.SetGameplayFlags(uint32(noxflags.GameplayAutoAssignTeams))
	rt.AutoAssignPlayers(0)
	return 1
}

//go:noinline
func teamEntriesSquareChop53_4183C0(value float64) float64 {
	square := float64(value * value)
	if math.FMA(value, value, -square) < 0 {
		return math.Nextafter(square, 0)
	}
	return square
}

func assignPlayersToNearestChatTeam_4183C0() int32 {
	return assignPlayersToNearestChatTeam4183C0(teamEntriesCurrent417CF0())
}

func assignPlayersToNearestChatTeam4183C0(rt *teamEntriesRuntime417CF0) int32 {
	for unit := rt.FirstPlayerUnit(); unit != nil; unit = rt.NextPlayerUnit(unit) {
		ud := (*server.PlayerUpdateData)(unit.UpdateData)
		if ud != nil {
			player := ud.Player
			if !((player.NetCodeVal != rt.LocalPlayerNetCode() || !rt.NoRendering()) &&
				(player.StatusFlags&1 == 0 || player.StatusFlags&0x20 != 0)) {
				continue
			}
		}
		previous := rt.TeamByID(unit.TeamVal.ID)
		var nearest *server.Team
		nearestDistance := float32(1000000000)
		for team := rt.FirstTeam(); team != nil; team = rt.NextTeam(team) {
			flag := team.ChatSpawnFlag
			if flag == nil {
				continue
			}
			dy := addFloat64TowardZero(float64(flag.WorldPosition.Y), -float64(unit.WorldPosition.Y))
			dx := addFloat64TowardZero(float64(flag.WorldPosition.X), -float64(unit.WorldPosition.X))
			distance := addFloat64TowardZero(teamEntriesSquareChop53_4183C0(dy), teamEntriesSquareChop53_4183C0(dx))
			// Original FCOM C0 admits less OR unordered, not just ordered less.
			if !(distance >= float64(nearestDistance)) {
				nearestDistance = storeFloat32TowardZero(distance)
				nearest = team
			}
		}
		if nearest != nil {
			if previous == nil {
				rt.AttachMember(nearest.ID(), &unit.TeamVal, int32(unit.NetCode))
			} else if nearest != previous {
				rt.ChangeMembership(&unit.TeamVal, nearest, int32(unit.NetCode))
			}
		}
	}
	return 0
}

func sendTeamDescriptor_4184D0(team *server.Team) {
	if team == nil {
		return
	}
	rt := teamEntriesCurrent417CF0()
	rt.AddRosterTeam(team)
	header, size := teamDescriptorHeader(team, rt.CoopTeams)
	allocation := rt.Alloc(uintptr(size))
	defer func() { rt.Free(allocation); runtime.KeepAlive(team) }()
	packet := unsafe.Slice((*byte)(allocation), size)
	writeTeamDescriptor(packet, header, team)
	rt.Send(allocation, size)
}

func sendTeamDescriptorInWorld_4184D0(world *server.Server, team *server.Team) {
	if usesSharedMapState(world) {
		sendTeamDescriptor_4184D0(team)
		return
	}
	header, size := teamDescriptorHeader(team, func() bool {
		return GameFlagsInWorld_40A5B0(world).Has(noxflags.GameModeCoopTeam)
	})
	var storage [teamDescriptorHeaderSize + 2*255]byte
	packet := storage[:size]
	writeTeamDescriptor(packet, header, team)
	world.QueueSequencedImportantPacket_4E5390(server.ImportantExcludeRecipient|server.HostPlayerIndex, packet, nil, 1)
}
