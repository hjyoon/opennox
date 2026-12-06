package legacy

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/internal/cryptfile"
	"github.com/opennox/opennox/v1/server"
)

type mapWaypointReadHooks506260 struct {
	adjust      func(types.Pointf) types.Pointf
	newWaypoint func(int, types.Pointf) *server.Waypoint
}

func Nox_server_mapRWWaypoints_506260(cf *cryptfile.CryptFile, region unsafe.Pointer) error {
	if cf == nil {
		return fmt.Errorf("%s: nil crypt file", caller(0))
	}
	if !cf.ReadOnly() {
		return mapWriteWaypoints506260(cf, GetServer().S().WPs.First(), func(wp *server.Waypoint) bool {
			if region == nil {
				return true
			}
			return mapWallRegionContains_427F30(int32(wp.WorldPosition.X), int32(wp.WorldPosition.Y), (*[8]int32)(region))
		})
	}
	hooks := mapWaypointReadHooks506260{
		newWaypoint: func(ind int, pos types.Pointf) *server.Waypoint {
			if noxflags.HasGame(noxflags.GameMapGeneration) {
				if node := mapStageWaypoint(int32(ind), pos); node != nil {
					return node.waypoint
				}
				return nil
			}
			return GetServer().S().WPs.AllocatePendingWaypoint_579970(ind, pos)
		},
	}
	if region != nil {
		hooks.adjust = func(pos types.Pointf) types.Pointf {
			return mapAdjustStagedWaypoint((*[8]int32)(region), pos)
		}
	}
	return mapReadWaypoints506260(cf, hooks)
}

func mapReadWaypoints506260(cf *cryptfile.CryptFile, hooks mapWaypointReadHooks506260) error {
	version, err := cf.ReadU16()
	if err != nil {
		return err
	}
	if int16(version) > 4 {
		return fmt.Errorf("unsupported waypoint section version: %d", version)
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
	for i := uint32(0); i < count; i++ {
		index, err := cf.ReadU32()
		if err != nil {
			return err
		}
		xbits, err := cf.ReadU32()
		if err != nil {
			return err
		}
		ybits, err := cf.ReadU32()
		if err != nil {
			return err
		}
		var pos types.Pointf
		if int16(version) < 4 {
			pos = types.Ptf(float32(xbits), float32(ybits))
		} else {
			pos = types.Ptf(math.Float32frombits(xbits), math.Float32frombits(ybits))
		}
		name := ""
		if int16(version) >= 3 {
			name, err = cf.ReadString8()
			if err != nil {
				return err
			}
		}
		if hooks.adjust != nil {
			pos = hooks.adjust(pos)
		}
		wp := hooks.newWaypoint(int(index), pos)
		if wp == nil {
			return fmt.Errorf("cannot allocate waypoint %d", index)
		}
		wp.SetName(name)
		wp.Flags, err = cf.ReadU32()
		if err != nil {
			return err
		}
		if int16(version) < 4 {
			value, err := cf.ReadU32()
			if err != nil {
				return err
			}
			wp.LinkCount = byte(value)
		} else {
			wp.LinkCount, err = cf.ReadU8()
			if err != nil {
				return err
			}
		}
		if int(wp.LinkCount) > len(wp.Links) {
			return fmt.Errorf("waypoint %d has too many connections: %d", index, wp.LinkCount)
		}
		for j := 0; j < int(wp.LinkCount); j++ {
			wp.PendingLinkIndices[j], err = cf.ReadU32()
			if err != nil {
				return err
			}
			if int16(version) >= 2 {
				wp.Links[j].LinkFlags, err = cf.ReadU8()
				if err != nil {
					return err
				}
			} else {
				wp.Links[j].LinkFlags = 2
			}
		}
	}
	return nil
}

func mapWriteWaypoints506260(cf *cryptfile.CryptFile, first *server.Waypoint, accept func(*server.Waypoint) bool) error {
	if err := cf.WriteU16(4); err != nil {
		return err
	}
	var count uint32
	for wp := first; wp != nil; wp = wp.WpNext {
		if accept(wp) {
			count++
		}
	}
	if err := cf.WriteU32(count); err != nil {
		return err
	}
	for wp := first; wp != nil; wp = wp.WpNext {
		if !accept(wp) {
			continue
		}
		if err := cf.WriteU32(wp.Index); err != nil {
			return err
		}
		if err := cf.WriteU32(math.Float32bits(wp.WorldPosition.X)); err != nil {
			return err
		}
		if err := cf.WriteU32(math.Float32bits(wp.WorldPosition.Y)); err != nil {
			return err
		}
		if err := cf.WriteString8(wp.Name()); err != nil {
			return err
		}
		if err := cf.WriteU32(wp.Flags & 1); err != nil {
			return err
		}
		if err := cf.WriteU8(wp.LinkCount); err != nil {
			return err
		}
		for i := 0; i < int(wp.LinkCount); i++ {
			point := &wp.Links[i]
			if err := cf.WriteU32(point.Waypoint.Index); err != nil {
				return err
			}
			if err := cf.WriteU8(point.LinkFlags); err != nil {
				return err
			}
		}
	}
	return nil
}
