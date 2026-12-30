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
	mapWaypointCurrentVersion_506260       = 4
	mapWaypointBinary32Version_506458      = 4
	mapWaypointNamesVersion_5064C3         = 3
	mapWaypointByteLinkCountVersion_5065FC = 4
	mapWaypointLinkFlagsVersion_506632     = 2
	mapWaypointDefaultLinkMask_50665C      = 2
)

func Nox_server_mapRWWaypoints_506260(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners) error {
	return ReadWriteMapWaypointsInWorld_506260(cf, region, nil)
}

func ReadWriteMapWaypointsInWorld_506260(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, world *server.Server) error {
	if cf == nil {
		return fmt.Errorf("%s: nil crypt file", caller(0))
	}
	if !cf.ReadOnly() {
		return writeMapWaypoints_5062A5(cf, mapgenServerInWorld(world).WPs.First, region)
	}
	return readMapWaypointsInWorld_506427(cf, region, func(index uint32, pos types.Pointf) *server.Waypoint {
		return allocateMapSectionWaypoint_50657B(index, pos, world)
	}, world)
}

// 0050657B checks map generation after reading and positioning each record.
func allocateMapSectionWaypoint_50657B(index uint32, pos types.Pointf, world *server.Server) *server.Waypoint {
	if noxflags.HasGame(noxflags.GameMapGeneration) {
		node := mapStageWaypointInWorld_5044B0(int32(index), pos, allocateMapgenWaypoint_579E70, world)
		if node == nil {
			return nil
		}
		return node.Waypoint
	}
	return mapgenServerInWorld(world).WPs.AllocatePendingWaypoint_579970(int(index), pos)
}

// readMapWaypoints_506427 decodes the versioned waypoint section. GAME.EXE uses
// PE32 file offset 0x106260 for the header and 0x106427 for the read branch.
func readMapWaypoints_506427(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, allocate func(uint32, types.Pointf) *server.Waypoint) error {
	return readMapWaypointsInWorld_506427(cf, region, allocate, nil)
}

func readMapWaypointsInWorld_506427(cf *cryptfile.CryptFile, region *ntype.MapRegionCorners, allocate func(uint32, types.Pointf) *server.Waypoint, world *server.Server) error {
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
	if allocate == nil {
		return fmt.Errorf("waypoint allocator is not configured")
	}
	hasNames := version >= mapWaypointNamesVersion_5064C3
	for recordIndex := uint32(0); recordIndex < count; recordIndex++ {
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
		if version < mapWaypointBinary32Version_506458 {
			// 00506497 and 005064B6 load unsigned DWORDs as qwords before
			// storing binary32 toward zero.
			pos = types.Ptf(legacycrt.Float32TowardZero(float64(wireX)), legacycrt.Float32TowardZero(float64(wireY)))
		} else {
			pos = types.Ptf(math.Float32frombits(wireX), math.Float32frombits(wireY))
		}
		name := ""
		if hasNames {
			name, err = cf.ReadString8()
			if err != nil {
				return err
			}
		}
		if region != nil {
			adjustMapWaypointPositionInWorld_50651D(region, &pos, world)
		}
		waypoint := allocate(waypointIndex, pos)
		if waypoint == nil {
			return fmt.Errorf("cannot allocate waypoint %d", waypointIndex)
		}
		if hasNames {
			waypoint.SetName(name)
		}
		waypoint.Flags, err = cf.ReadU32()
		if err != nil {
			return err
		}
		if version < mapWaypointByteLinkCountVersion_5065FC {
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
			if version >= mapWaypointLinkFlagsVersion_506632 {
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

func waypointInSaveRegion_5062BF(waypoint *server.Waypoint, region *ntype.MapRegionCorners) bool {
	if region == nil {
		return true
	}
	worldX := server.X87TruncateSignedQwordLow_566DCC(float64(waypoint.WorldPosition.X))
	worldY := server.X87TruncateSignedQwordLow_566DCC(float64(waypoint.WorldPosition.Y))
	return mapWallRegionContains_427F30(worldX, worldY, region)
}

// writeMapWaypoints_5062A5 saves version-four records in published list order.
// GAME.EXE reads the head at 005062A9 after the version and at 00506313 after
// the count. Each pass applies the region predicate to the live positions.
func writeMapWaypoints_5062A5(cf *cryptfile.CryptFile, first func() *server.Waypoint, region *ntype.MapRegionCorners) error {
	if err := cf.WriteU16(mapWaypointCurrentVersion_506260); err != nil {
		return err
	}
	var count uint32
	for waypoint := first(); waypoint != nil; waypoint = waypoint.Next() {
		if waypointInSaveRegion_5062BF(waypoint, region) {
			count++
		}
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for waypoint := first(); waypoint != nil; waypoint = waypoint.Next() {
		if !waypointInSaveRegion_5062BF(waypoint, region) {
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
