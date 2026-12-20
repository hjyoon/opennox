package legacy

import (
	"fmt"
	"math"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/server"
)

const (
	mapWaypointCurrentVersion_506260  = 4
	mapWaypointDefaultLinkMask_50665C = 2
)

type mapWaypointReadHooks_506427 struct {
	adjust      func(types.Pointf) types.Pointf
	newWaypoint func(int, types.Pointf) *server.Waypoint
}

func Nox_server_mapRWWaypoints_506260(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	if cf == nil {
		return fmt.Errorf("%s: nil crypt file", caller(0))
	}
	if !cf.ReadOnly() {
		return writeMapWaypoints_5062A5(cf, GetServer().S().WPs.First(), func(waypoint *server.Waypoint) bool {
			if region == nil {
				return true
			}
			worldX := server.X87TruncateSignedQwordLow_566DCC(float64(waypoint.WorldPosition.X))
			worldY := server.X87TruncateSignedQwordLow_566DCC(float64(waypoint.WorldPosition.Y))
			return mapWallRegionContains_427F30(worldX, worldY, region)
		})
	}
	hooks := mapWaypointReadHooks_506427{
		newWaypoint: func(waypointIndex int, pos types.Pointf) *server.Waypoint {
			if noxflags.HasGame(noxflags.GameMapGeneration) {
				if node := mapStageWaypoint5044B0(int32(waypointIndex), pos, allocateMapgenWaypoint); node != nil {
					return node.waypoint
				}
				return nil
			}
			return GetServer().S().WPs.AllocatePendingWaypoint_579970(waypointIndex, pos)
		},
	}
	if region != nil {
		hooks.adjust = func(pos types.Pointf) types.Pointf {
			adjustMapWaypointPosition_50651D(region, &pos)
			return pos
		}
	}
	return readMapWaypoints_506427(cf, hooks)
}

// readMapWaypoints_506427 decodes the versioned waypoint section. GAME.EXE uses
// PE32 file offset 0x106260 for the header and 0x106427 for the read branch.
func readMapWaypoints_506427(cf *cryptfile.CryptFile, hooks mapWaypointReadHooks_506427) error {
	wireVersion, err := cf.ReadU16()
	if err != nil {
		return err
	}
	version := int16(wireVersion)
	if version > mapWaypointCurrentVersion_506260 {
		return fmt.Errorf("unsupported waypoint section version: %d", wireVersion)
	}
	count, err := cf.ReadU32()
	if err != nil {
		return err
	}
	if int32(count) <= 0 {
		return nil
	}
	if hooks.newWaypoint == nil {
		return fmt.Errorf("waypoint allocator is not configured")
	}
	for record := uint32(0); record < count; record++ {
		waypointIndex, err := cf.ReadU32()
		if err != nil {
			return err
		}
		wireX, err := cf.ReadU32()
		if err != nil {
			return err
		}
		wireY, err := cf.ReadU32()
		if err != nil {
			return err
		}
		var pos types.Pointf
		if version < mapWaypointCurrentVersion_506260 {
			// 00506497 and 005064B6 load unsigned DWORDs as qwords before
			// storing binary32 toward zero.
			pos = types.Ptf(legacycrt.Float32TowardZero(float64(wireX)), legacycrt.Float32TowardZero(float64(wireY)))
		} else {
			pos = types.Ptf(math.Float32frombits(wireX), math.Float32frombits(wireY))
		}
		name := ""
		if version >= 3 {
			name, err = cf.ReadString8()
			if err != nil {
				return err
			}
		}
		if hooks.adjust != nil {
			pos = hooks.adjust(pos)
		}
		waypoint := hooks.newWaypoint(int(waypointIndex), pos)
		if waypoint == nil {
			return fmt.Errorf("cannot allocate waypoint %d", waypointIndex)
		}
		if version >= 3 {
			waypoint.SetName(name)
		}
		waypoint.Flags, err = cf.ReadU32()
		if err != nil {
			return err
		}
		if version < mapWaypointCurrentVersion_506260 {
			value, err := cf.ReadU32()
			if err != nil {
				return err
			}
			waypoint.LinkCount = byte(value)
		} else {
			waypoint.LinkCount, err = cf.ReadU8()
			if err != nil {
				return err
			}
		}
		if int(waypoint.LinkCount) > len(waypoint.Links) {
			return fmt.Errorf("waypoint %d has too many connections: %d", waypointIndex, waypoint.LinkCount)
		}
		for slot := range waypoint.Links[:waypoint.LinkCount] {
			waypoint.PendingLinkIndices[slot], err = cf.ReadU32()
			if err != nil {
				return err
			}
			if version >= 2 {
				waypoint.Links[slot].LinkFlags, err = cf.ReadU8()
				if err != nil {
					return err
				}
			} else {
				waypoint.Links[slot].LinkFlags = mapWaypointDefaultLinkMask_50665C
			}
		}
	}
	return nil
}

// writeMapWaypoints_5062A5 saves version-four records in published list order.
// GAME.EXE PE32 file offset 0x1062A5.
func writeMapWaypoints_5062A5(cf *cryptfile.CryptFile, first *server.Waypoint, accept func(*server.Waypoint) bool) error {
	if err := cf.WriteU16(mapWaypointCurrentVersion_506260); err != nil {
		return err
	}
	var count uint32
	for waypoint := first; waypoint != nil; waypoint = waypoint.Next() {
		if accept(waypoint) {
			count++
		}
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for waypoint := first; waypoint != nil; waypoint = waypoint.Next() {
		if !accept(waypoint) {
			continue
		}
		if err := cf.WriteU32(waypoint.Index); err != nil {
			return err
		}
		if err := cf.WriteU32(math.Float32bits(waypoint.WorldPosition.X)); err != nil {
			return err
		}
		if err := cf.WriteU32(math.Float32bits(waypoint.WorldPosition.Y)); err != nil {
			return err
		}
		if err := cf.WriteString8(waypoint.Name()); err != nil {
			return err
		}
		if err := cf.WriteU32(waypoint.Flags & server.WaypointFlagEnabled); err != nil {
			return err
		}
		if err := cf.WriteU8(waypoint.LinkCount); err != nil {
			return err
		}
		for _, link := range waypoint.Links[:waypoint.LinkCount] {
			if err := cf.WriteU32(link.Waypoint.Index); err != nil {
				return err
			}
			if err := cf.WriteU8(link.LinkFlags); err != nil {
				return err
			}
		}
	}
	return nil
}
