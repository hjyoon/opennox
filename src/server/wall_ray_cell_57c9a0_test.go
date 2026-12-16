package server

import (
	"image"
	"math"
	"testing"

	"github.com/opennox/libs/types"
)

func TestWallRayCell57C9A0OriginalContacts(t *testing.T) {
	pointBits := func(x, y uint32) types.Pointf {
		return types.Ptf(math.Float32frombits(x), math.Float32frombits(y))
	}
	northWest := pointBits(0xbf350481, 0xbf350481)
	southWest := pointBits(0xbf350481, 0x3f350481)
	southEast := pointBits(0x3f350481, 0x3f350481)

	// Contacts and projectile normals captured from GAME.EXE 0057C9A0,
	// 00535250 and 00537850 under the original startup control word.
	for _, tc := range []struct {
		name       string
		cell       image.Point
		direction  byte
		start, end types.Pointf
		contacts   []types.Pointf
		normal     types.Pointf
	}{
		{
			name: "negative diagonal at the ray endpoint",
			end:  types.Ptf(23, 0), start: pointBits(0x40a58937, 0x414bdb23),
			contacts: []types.Pointf{types.Ptf(23, 0)}, normal: northWest,
		},
		{
			name:  "two binary32 coordinate stores",
			start: pointBits(0x40a58937, 0x415c9551), end: pointBits(0x41380000, 0x41380001),
			contacts: []types.Pointf{pointBits(0x4137fffe, 0x41380001)}, normal: northWest,
		},
		{
			name:      "wall tip selects the diagonal normal",
			direction: 2, start: pointBits(0x40a58937, 0x416d4f80), end: types.Ptf(0, 23),
			contacts: []types.Pointf{types.Ptf(0, 23)}, normal: southWest,
		},
		{
			name: "two contacts from the left",
			cell: image.Pt(10, 12), direction: 2, start: types.Ptf(224, 284), end: types.Ptf(259, 284),
			contacts: []types.Pointf{types.Ptf(238, 284), types.Ptf(245, 284)}, normal: southWest,
		},
		{
			name: "two contacts from the right",
			cell: image.Pt(10, 12), direction: 2, start: types.Ptf(259, 284), end: types.Ptf(224, 284),
			contacts: []types.Pointf{types.Ptf(245, 284), types.Ptf(238, 284)}, normal: southEast,
		},
		{
			name: "coincident with a wall diagonal",
			cell: image.Pt(10, 12), direction: 1, start: types.Ptf(230, 276), end: types.Ptf(253, 299),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newDirectedVisionMap(t)
			s.Walls.definitionCount_611C28 = 1
			s.Walls.definitions_865C20[0].Flags = WallDefBlocksSight
			bucket, _ := wallArrayInd(tc.cell)
			s.Walls.byPos[bucket] = &Wall{Direction: tc.direction, GridX: byte(tc.cell.X), GridY: byte(tc.cell.Y)}

			const flags = projectileTraceMapFlags537850
			sentinelPoints := [2]types.Pointf{types.Ptf(80.5, -73.5), types.Ptf(127.5, -111)}
			out := sentinelPoints
			count := s.traceWallCell_57C9A0(tc.cell, tc.start, tc.end, &out, flags)
			wantPoints := sentinelPoints
			copy(wantPoints[:], tc.contacts)
			if count != len(tc.contacts) || out != wantPoints {
				t.Fatalf("wall cell returned %d, %v; want %d, %v", count, out, len(tc.contacts), wantPoints)
			}

			sentinelGrid := image.Pt(0x1234, 0x5678)
			pos, grid := sentinelPoints[0], sentinelGrid
			wantContact, wantGrid, wantNext := pos, grid, tc.end
			var wantReady uint32
			wantHit := len(tc.contacts) != 0
			if wantHit {
				wantContact, wantGrid, wantNext = tc.contacts[0], tc.cell, tc.start
				wantReady = 1
			}
			clear := s.MapTraceRayAt(tc.start, tc.end, &pos, &grid, flags)
			if clear == wantHit || pos != wantContact || grid != wantGrid {
				t.Fatalf("map trace returned clear=%t, %v, %v; want clear=%t, %v, %v", clear, pos, grid, !wantHit, wantContact, wantGrid)
			}

			source := Object{WorldPosition: tc.start, NextPosition: tc.end}
			grid = sentinelGrid
			var ready uint32
			object, normal, hit := s.projectileTraceHitNative537850(&source, ProjectileCollisionRuntime537770{
				SetTraceReady:  func(value uint32) { ready = value },
				StoreTraceGrid: func(value image.Point) { grid = value },
				WallNormal:     s.ProjectileWallNormal,
			})
			if object != nil || hit != wantHit || normal != tc.normal || ready != wantReady || grid != wantGrid || source.NextPosition != wantNext {
				t.Fatalf("projectile trace returned %p, hit=%t, normal=%v, ready=%d, grid=%v, next=%v; want nil, %t, %v, %d, %v, %v",
					object, hit, normal, ready, grid, source.NextPosition, wantHit, tc.normal, wantReady, wantGrid, wantNext)
			}
		})
	}
}
