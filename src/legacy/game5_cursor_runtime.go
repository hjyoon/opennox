package legacy

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

const (
	serverCursorBestHeightOffset_834A64 = 0x834A64 - 0x5D4594 // GAME.EXE 0054B2A6 stores the winning elevation.
	serverCursorPolypTypeOffset_834A68  = 0x834A68 - 0x5D4594 // 0054AFC9 caches the server Polyp type index.
	serverCursorSearchRadius_54AF7B     = 100
	serverCursorClasses_54B016          = object.MaskUnits | object.ClassTrigger | object.ClassPickup
)

var serverCursorScan struct {
	owner  *server.Object // GAME.EXE 0054AF67 stores the pointer at 00834A5C.
	target *server.Object // 0054B2AC stores the pointer at 00834A60.
}

// FindServerObjectAtCursor_54AF40 picks the server-side object under the player's cursor.
// GAME.EXE 0054AF40 (PE32 file offset 0x14AF40).
func FindServerObjectAtCursor_54AF40(cursorOwner *server.Object) *server.Object {
	cursorWorld := serverCursorWorldPosition_54AF57(cursorOwner.UpdateDataPlayer().Player)
	serverCursorScan.owner, serverCursorScan.target = cursorOwner, nil
	*memmap.PtrUint32(0x5D4594, serverCursorBestHeightOffset_834A64) = 0
	GetServer().S().Map.EachObjInCirclePtr517F90(&cursorWorld, serverCursorSearchRadius_54AF7B, func(candidate *server.Object) bool {
		considerServerCursorObject_54AFB0(candidate, &cursorWorld)
		return true
	})
	return serverCursorScan.target
}

func serverCursorWorldPosition_54AF57(player *server.Player) types.Pointf {
	if player == nil {
		return types.Pointf{}
	}
	// FILD/FSTP spill the signed cursor coordinates toward zero before the query.
	return types.Ptf(
		storeFloat32TowardZero(float64(int32(player.CursorVec.X))),
		storeFloat32TowardZero(float64(int32(player.CursorVec.Y))),
	)
}

// Deprecated: use FindServerObjectAtCursor_54AF40.
func Nox_xxx_findObjectAtCursor_54AF40(cursorOwner *server.Object) *server.Object {
	return FindServerObjectAtCursor_54AF40(cursorOwner)
}

// GAME.EXE 0054AFB0 (PE32 file offset 0x14AFB0) considers each server-side candidate.
func considerServerCursorObject_54AFB0(candidate *server.Object, cursorWorld *types.Pointf) {
	polypTypeIndex := memmap.PtrUint32(0x5D4594, serverCursorPolypTypeOffset_834A68)
	if *polypTypeIndex == 0 {
		*polypTypeIndex = uint32(GetServer().S().Types.IndByID("Polyp"))
	}
	cursorOwner := serverCursorScan.owner
	if candidate == cursorOwner || candidate.Flags().HasAny(object.FlagDead|object.FlagDestroyed) ||
		candidate.HasEnchant(server.ENCHANT_INVISIBLE) && !cursorOwner.HasEnchant(server.ENCHANT_INFRAVISION) ||
		!candidate.Class().HasAny(serverCursorClasses_54B016) && uint32(candidate.TypeInd) != *polypTypeIndex {
		return
	}
	if !GetServer().S().MapTraceVision(candidate, cursorOwner) {
		return
	}
	if candidate.Class().Has(object.ClassPlayer) {
		if candidate.NetCode == uint32(ClientPlayerNetCode()) && noxflags.HasEngine(noxflags.EngineNoRendering) {
			return
		}
		targetPlayer := GetServer().S().Players.ByID(int(candidate.NetCode))
		if targetPlayer == nil || targetPlayer.StatusFlags&server.PlayerStatusObserver != 0 {
			return
		}
	}
	if candidate.Class().Has(object.ClassTrigger) && !candidate.Flags().Has(object.FlagAirborne) {
		return
	}
	if !cursorHitsServerObjectProjection_54B0A6(candidate, cursorWorld) {
		return
	}
	recordServerCursorCandidate_54B293(candidate)
}

func recordServerCursorCandidate_54B293(candidate *server.Object) {
	candidateHeight := server.PlayerCursorHeight54AFB0(candidate)
	bestHeight := memmap.PtrFloat32(0x5D4594, serverCursorBestHeightOffset_834A64)
	if candidateHeight > float64(*bestHeight) {
		// The comparison uses the wider sum; FSTP stores only the truncated float32.
		*bestHeight = storeFloat32TowardZero(candidateHeight)
		serverCursorScan.target = candidate
	}
}

// GAME.EXE 0054B0A6 (PE32 file offset 0x14B0A6) begins the server's projected shape test.
func cursorHitsServerObjectProjection_54B0A6(candidate *server.Object, cursorWorld *types.Pointf) bool {
	return server.PlayerCursorGeometry54AFB0(candidate, cursorWorld, server.X87TruncateSignedDWORD419A70)
}
