package opennox

import (
	"fmt"
	"image"
	"math"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/common/unit/ai"
	"github.com/opennox/opennox/v1/server"
)

// Plan only the test player's mouse waypoints, independently of monster
// retreat pathfinding. The live NPC path/action/position is never supplied.
// A bounded 23-unit grid explores actual clear wall/prop lanes.
func e2eAIFearRoute(from, to types.Pointf, clear, visible func(types.Pointf, types.Pointf) bool) ([]types.Pointf, bool) {
	if clear == nil || visible == nil {
		return nil, false
	}
	for _, value := range []float32{from.X, from.Y, to.X, to.Y} {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return nil, false
		}
	}
	if _, walk := e2eAIFearApproach(from, to); !walk && visible(from, to) {
		return nil, true
	}
	origin := image.Point{}
	queue := []image.Point{origin}
	parents := map[image.Point]image.Point{origin: origin}
	point := func(p image.Point) types.Pointf { return from.Add(types.Ptf(float32(p.X)*23, float32(p.Y)*23)) }
	for head := 0; head < len(queue) && head < 4096; head++ {
		current := queue[head]
		pos := point(current)
		delta := to.Sub(pos)
		if delta.X*delta.X+delta.Y*delta.Y <= 48*48 && visible(pos, to) {
			var path []types.Pointf
			for current != origin {
				path = append(path, point(current))
				current = parents[current]
			}
			for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
				path[i], path[j] = path[j], path[i]
			}
			return path, true
		}
		for _, step := range []image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}, {X: 1, Y: 1}, {X: 1, Y: -1}, {X: -1, Y: 1}, {X: -1, Y: -1}} {
			next := current.Add(step)
			if next.X < -48 || next.X > 48 || next.Y < -48 || next.Y > 48 {
				continue
			}
			if _, seen := parents[next]; seen || !clear(pos, point(next)) {
				continue
			}
			parents[next] = current
			queue = append(queue, next)
		}
	}
	return nil, false
}

func e2eAIFearInFront(player, monster types.Pointf, facing server.Dir16) bool {
	delta := player.Sub(monster)
	direction := facing.Vec()
	dot := float64(delta.X)*float64(direction.X) + float64(delta.Y)*float64(direction.Y)
	// Allow for the walker's stopping distance at the edge of the cone.
	return dot > 0.65*delta.Len()
}

func e2eAIFearCanPushDoor(door *server.Object) bool {
	if door == nil || !door.Class().Has(object.ClassDoor) {
		return false
	}
	update := door.UpdateDataDoor()
	return update != nil && update.LockCode == 0
}

func e2eAIFearDoorLaneClear(host *server.Object, from, to types.Pointf) bool {
	// Keep checking the segment after each unlocked door so the route still
	// respects any wall or locked door beyond it.
	for start := from; ; {
		cell := image.Pt(-1, -1)
		var contact types.Pointf
		if noxServer.MapTraceRayAt(start, to, &contact, &cell, server.MapTraceIncludeDoors) {
			return e2eLanePropsClear(host, from, to, e2eAIFearCanPushDoor)
		}
		wall := noxServer.Walls.GetWallAtGridIncludingDoors_4105E0(cell)
		if wall == nil || !e2eAIFearCanPushDoor(wall.Door()) {
			return false
		}
		remaining := to.Sub(contact)
		const stepPastContact = 0.01
		if remaining.Len() <= stepPastContact {
			return e2eLanePropsClear(host, from, to, e2eAIFearCanPushDoor)
		}
		next := contact.Add(remaining.Normalize().Mul(stepPastContact))
		if next == start {
			return false
		}
		start = next
	}
}

func (f *e2eAIFearFixture) approach() (types.Pointf, bool) {
	if !f.expired || f.hit {
		return types.Pointf{}, false
	}
	host, target := f.combat.host, f.combat.enemy
	for f.playerRouteIndex < len(f.playerRoute) && host.WorldPosition.Sub(f.playerRoute[f.playerRouteIndex]).Len() <= 6 {
		f.playerRouteIndex++
	}
	if f.playerRouteIndex >= len(f.playerRoute) {
		update := target.UpdateDataMonster()
		tracking := update.CurrentEnemy == host && update.StatusFlags.Has(object.MonStatusAlert)
		if host.WorldPosition.Sub(target.WorldPosition).Len() <= 48 && noxServer.S().CanInteract(target, host, 0) {
			// A monster that fled into a wall can face into the wall when
			// FIGHT ends. Give it a nearby audible footstep from the player.
			if !tracking && !e2eAIFearInFront(host.WorldPosition, target.WorldPosition, target.FacingDirection) &&
				!f.playedReturnFootstep && update.AIStackHead().Type() == ai.ACTION_IDLE {
				f.playedReturnFootstep = true
				noxServer.Audio.EventObj(sound.SoundRunOnDirt, host, 0, 0)
				e2eLog.Printf("AI FEAR PLAYER FOOTSTEP: mode=%s frame=%d position=%v", f.mode, noxServer.Frame(), host.WorldPosition)
			}
			return types.Pointf{}, false
		}

		lineOfSight := func(from, to types.Pointf) bool {
			return noxServer.MapTraceRayThroughNearbyWindows_5374B0(to, from)
		}
		inSight := func(from, to types.Pointf) bool {
			return (tracking || e2eAIFearInFront(from, to, target.FacingDirection)) && lineOfSight(from, to)
		}
		var ok bool
		for attempt, laneClear := range []func(*server.Object, types.Pointf, types.Pointf) bool{e2eWarriorLaneClear, e2eAIFearDoorLaneClear} {
			clear := func(from, to types.Pointf) bool {
				side := types.Ptf(-(to.Y - from.Y), to.X-from.X).Normalize().Mul(host.Shape.Circle.Radius + 4)
				return laneClear(host, from, to) && laneClear(host, from.Add(side), to.Add(side)) &&
					laneClear(host, from.Sub(side), to.Sub(side))
			}
			f.playerRoute, ok = e2eAIFearRoute(host.WorldPosition, target.WorldPosition, clear, inSight)
			if !ok {
				f.playerRoute, ok = e2eAIFearRoute(host.WorldPosition, target.WorldPosition, clear, lineOfSight)
			}
			if ok {
				if attempt != 0 {
					e2eLog.Printf("AI FEAR PLAYER ROUTE THROUGH UNLOCKED DOOR: mode=%s waypoints=%d", f.mode, len(f.playerRoute))
				}
				break
			}
		}
		f.playerRouteIndex = 0
		if !ok {
			e2eError(fmt.Errorf("no visible player walking route after stock fear: %s %v->%v angle=%d", f.mode, host.WorldPosition, target.WorldPosition, target.FacingDirection))
			return types.Pointf{}, false
		}
		if len(f.playerRoute) == 0 {
			return types.Pointf{}, false
		}
		e2eLog.Printf("AI FEAR PLAYER WALK: mode=%s after-expiry=true waypoints=%d wall/prop-clear=true attack-input=none", f.mode, len(f.playerRoute))
	}
	return f.playerRoute[f.playerRouteIndex], true
}
