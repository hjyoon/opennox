package server

import "github.com/opennox/libs/types"

// ReplicationViewBounds_519050 reproduces the object and wall view bounds.
// The x87 extent and margin operations precede each binary32 store at
// GAME.EXE 0051907A–00519187, starting at PE32 offset 0x119050.
func (p *Player) ReplicationViewBounds_519050(margin float64) types.Rectf {
	center := p.ViewCenter()
	minX, maxX := replicationAxisBounds(center.X, p.ViewportHalfWidth, margin)
	minY, maxY := replicationAxisBounds(center.Y, p.ViewportHalfHeight, margin)
	return types.Rectf{Min: types.Ptf(minX, minY), Max: types.Ptf(maxX, maxY)}
}

func replicationAxisBounds(center float32, halfExtent uint16, margin float64) (float32, float32) {
	nearEdge := experienceAdd53TowardZero(float64(center), -float64(halfExtent))
	farEdge := experienceAdd53TowardZero(float64(center), float64(halfExtent))
	lower := experienceAdd53TowardZero(nearEdge, -margin)
	upper := experienceAdd53TowardZero(farEdge, margin)
	return experienceSpill32TowardZero(lower), experienceSpill32TowardZero(upper)
}
