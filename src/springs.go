package opennox

import (
	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	"github.com/opennox/opennox/v1/internal/legacycrt"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func updateSprings_5113A0() {
	noxServer.springs.updateMapSprings_5113A0()
}

// GAME.EXE 0051141E checks this bit before applying compression.
const springTensionOnlyFlag = 0x1

type serverSprings struct {
	head *Spring // GAME.EXE 0081B020. Most recently linked spring.
}

type Spring struct {
	firstEndpoint     *server.Object // PE32 +0x08. 00511481 applies the first force.
	secondEndpoint    *server.Object // PE32 +0x0C. 0051149D applies the opposite force.
	stiffness         float32        // PE32 +0x10. 00511442 scales the extension.
	restLength        float32        // PE32 +0x18. 00511648 stores the initial separation.
	breakDistance     float32        // PE32 +0x1C. 005113FD tests it before applying force.
	currentLength     float32        // PE32 +0x20. 005113FA stores the measured separation.
	lastAppliedLength float32        // PE32 +0x24. 005114B1 stores the length after applying force.
	modeFlags         uint32         // PE32 +0x28. 00511624 sets the tension-only mode on creation.
	next              *Spring        // PE32 +0x2C.
	prev              *Spring        // PE32 +0x30.
}

func (s *serverSprings) Reset() {
	s.head = nil
}

// unlinkMapSpring_511360 detaches the spring from the map's list.
func (s *serverSprings) unlinkMapSpring_511360(spring *Spring) {
	if prev := spring.prev; prev != nil {
		prev.next = spring.next
	} else {
		s.head = spring.next
	}
	if next := spring.next; next != nil {
		next.prev = spring.prev
	}
	*spring = Spring{}
}

// linkMapSpring_511560 inserts the record at the head of the map's list.
func (s *serverSprings) linkMapSpring_511560(spring *Spring) {
	spring.next = s.head
	spring.prev = nil
	if s.head != nil {
		s.head.prev = spring
	}
	s.head = spring
}

// createMapSpring_511590 joins two map objects with the stock spring settings.
func (s *serverSprings) createMapSpring_511590(firstEndpoint, secondEndpoint *server.Object) {
	if firstEndpoint == nil || secondEndpoint == nil {
		return
	}
	if firstEndpoint.Flags().Has(object.FlagDestroyed) || secondEndpoint.Flags().Has(object.FlagDestroyed) {
		return
	}
	firstPosition, secondPosition := firstEndpoint.Pos(), secondEndpoint.Pos()
	dx := legacycrt.Add53TowardZero(float64(secondPosition.X), -float64(firstPosition.X))
	dy := legacycrt.Add53TowardZero(float64(secondPosition.Y), -float64(firstPosition.Y))
	initialLength := legacycrt.Float32TowardZero(springLength_5113F6(dx, dy, dy))
	s.linkMapSpring_511560(&Spring{
		firstEndpoint:     firstEndpoint,
		secondEndpoint:    secondEndpoint,
		stiffness:         60,
		breakDistance:     256,
		modeFlags:         springTensionOnlyFlag,
		restLength:        initialLength,
		currentLength:     initialLength,
		lastAppliedLength: initialLength,
	})
}

func springLength_5113F6(dx, dy, storedY float64) float64 {
	xSquare := legacycrt.Mul53TowardZero(dx, dx)
	yProduct := legacycrt.Mul53TowardZero(dy, storedY)
	return legacycrt.Sqrt53TowardZero(legacycrt.Add53TowardZero(yProduct, xSquare))
}

func (s *serverSprings) updateMapSprings_5113A0() {
	var next *Spring
	for spring := s.head; spring != nil; spring = next {
		next = spring.next

		firstEndpoint, secondEndpoint := spring.firstEndpoint, spring.secondEndpoint
		if firstEndpoint == nil || secondEndpoint == nil {
			s.unlinkMapSpring_511360(spring)
			continue
		}
		if firstEndpoint.Flags().Has(object.FlagDestroyed) || secondEndpoint.Flags().Has(object.FlagDestroyed) {
			s.unlinkMapSpring_511360(spring)
			continue
		}
		firstPosition, secondPosition := firstEndpoint.NextPosition, secondEndpoint.NextPosition
		dx := legacycrt.Add53TowardZero(float64(secondPosition.X), -float64(firstPosition.X))
		dy := legacycrt.Add53TowardZero(float64(secondPosition.Y), -float64(firstPosition.Y))
		storedX := float64(legacycrt.Float32TowardZero(dx))
		storedY := float64(legacycrt.Float32TowardZero(dy))
		// 005113E6 stores Y and retains its original value for the length calculation.
		length := springLength_5113F6(storedX, dy, storedY)
		spring.currentLength = legacycrt.Float32TowardZero(length)
		if length > float64(spring.breakDistance) {
			s.unlinkMapSpring_511360(spring)
			continue
		}
		storedLength, rest := float64(spring.currentLength), float64(spring.restLength)
		extension := legacycrt.Add53TowardZero(storedLength, -rest)
		if spring.modeFlags&springTensionOnlyFlag != 0 && !(extension >= 0) {
			continue
		}
		if extension > rest {
			extension = rest
		}
		scale := -legacycrt.Mul53TowardZero(extension, float64(spring.stiffness))
		x := legacycrt.Div53TowardZero(storedX, storedLength)
		y := legacycrt.Div53TowardZero(storedY, storedLength)
		forceX := legacycrt.Float32TowardZero(legacycrt.Mul53TowardZero(x, scale))
		forceY := legacycrt.Float32TowardZero(legacycrt.Mul53TowardZero(y, scale))
		firstEndpoint.ApplyExternalForce_548600(types.Ptf(-forceX, -forceY))
		legacy.QueueObjectCollision_537610(firstEndpoint)
		secondEndpoint.ApplyExternalForce_548600(types.Ptf(forceX, forceY))
		legacy.QueueObjectCollision_537610(secondEndpoint)
		spring.lastAppliedLength = spring.currentLength
	}
}
