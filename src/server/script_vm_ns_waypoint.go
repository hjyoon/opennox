package server

import (
	"github.com/opennox/libs/types"
	"github.com/opennox/noxscript/ns/v4"
)

func (s NoxScriptNS) Waypoints() []ns.WaypointObj {
	list := s.s.WPs.All()
	out := make([]ns.WaypointObj, 0, len(list))
	for _, wp := range list {
		out = append(out, wp)
	}
	return out
}

func (s NoxScriptNS) WaypointByHandle(handle ns.WaypointHandle) ns.WaypointObj {
	if handle == nil {
		return nil
	}
	waypoint := s.s.WPs.ByInd(handle.WaypointScriptID())
	if waypoint == nil {
		return nil
	}
	return waypoint
}

func (s NoxScriptNS) Waypoint(name string) ns.WaypointObj {
	waypoint := s.s.WPs.ByID(name)
	if waypoint == nil {
		ScriptLog.Printf("noxscript: cannot find waypoint: %q", name)
		return nil
	}
	return waypoint
}

func (s NoxScriptNS) NewWaypoint(name string, pos types.Pointf) ns.WaypointObj {
	wp := s.s.NewWaypoint(pos)
	wp.SetName(name)
	return wp
}

func (s NoxScriptNS) WaypointGroupByHandle(handle ns.WaypointGroupHandle) ns.WaypointGroupObj {
	if handle == nil {
		return nil
	}
	group := s.s.MapGroups.GroupByIndex_57C0A0(handle.WaypointGroupScriptID())
	if group == nil || s.s.MapGroups.MapGroupType(group) != MapGroupWaypoints {
		return nil
	}
	return nsWpGroup{server: s.s, group: group}
}

func (s NoxScriptNS) WaypointGroup(name string) ns.WaypointGroupObj {
	group := s.s.MapGroups.GroupByID(name, MapGroupWaypoints)
	if group == nil {
		ScriptLog.Printf("noxscript: cannot find waypoint group: %q", name)
		return nil
	}
	return nsWpGroup{server: s.s, group: group}
}

type nsWpGroup struct {
	server *Server
	group  *MapGroup
}

func (g nsWpGroup) ScriptID() int {
	return int(g.group.Index())
}

func (g nsWpGroup) WaypointGroupScriptID() int {
	return int(g.group.Index())
}

func (g nsWpGroup) Name() string {
	return g.group.ID()
}

func (g nsWpGroup) Enable(enable bool) {
	g.EachWaypoint(true, func(wp ns.WaypointObj) bool {
		wp.Enable(enable)
		return true
	})
}

func (g nsWpGroup) Toggle() bool {
	one := false
	g.EachWaypoint(true, func(wp ns.WaypointObj) bool {
		if wp.Toggle() {
			one = true
		}
		return true
	})
	return one
}

func (g nsWpGroup) EachWaypoint(recursive bool, fnc func(obj ns.WaypointObj) bool) {
	// TODO: recursive parameter is unused; remove from interface?
	EachWaypointRecursive(g.server, g.group, func(waypoint *Waypoint) bool {
		return fnc(waypoint)
	})
}
