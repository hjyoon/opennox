package opennox

import (
	"math"

	"github.com/opennox/libs/object"

	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/server"
)

func updateSprings_5113A0() {
	noxServer.springs.Update()
}

// GAME.EXE 0051141E checks this bit before applying compression. The original
// bit skips compression when set. The Go solver applies it when set.
const springCompressionModeFlag = 0x1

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
	modeFlags         uint32         // PE32 +0x28. 00511624 sets the compression selector on creation.
	next              *Spring        // PE32 +0x2C.
	prev              *Spring        // PE32 +0x30.
}

func (s *serverSprings) Reset() {
	s.head = nil
}

// listRemove unlinks the record at GAME.EXE 00511360.
func (s *serverSprings) listRemove(spring *Spring) {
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

// listAdd inserts the record at the head as in GAME.EXE 00511560.
func (s *serverSprings) listAdd(spring *Spring) {
	spring.next = s.head
	spring.prev = nil
	if s.head != nil {
		s.head.prev = spring
	}
	s.head = spring
}

// Add initializes a spring between two map objects at GAME.EXE 00511590.
func (s *serverSprings) Add(firstEndpoint, secondEndpoint *server.Object) {
	if firstEndpoint == nil || secondEndpoint == nil {
		return
	}
	if firstEndpoint.Flags().Has(object.FlagDestroyed) || secondEndpoint.Flags().Has(object.FlagDestroyed) {
		return
	}
	firstPosition, secondPosition := firstEndpoint.Pos(), secondEndpoint.Pos()
	displacement := secondPosition.Sub(firstPosition)
	dx := float64(displacement.X)
	dy := float64(displacement.Y)
	initialLength := float32(math.Sqrt(dx*dx + dy*dy))
	s.listAdd(&Spring{
		firstEndpoint:     firstEndpoint,
		secondEndpoint:    secondEndpoint,
		stiffness:         60,
		breakDistance:     256,
		modeFlags:         springCompressionModeFlag,
		restLength:        initialLength,
		currentLength:     initialLength,
		lastAppliedLength: initialLength,
	})
}

func (s *serverSprings) Update() {
	var next *Spring
	for spring := s.head; spring != nil; spring = next {
		next = spring.next

		firstEndpoint, secondEndpoint := spring.firstEndpoint, spring.secondEndpoint
		if firstEndpoint == nil || secondEndpoint == nil {
			s.listRemove(spring)
			continue
		}
		if firstEndpoint.Flags().Has(object.FlagDestroyed) || secondEndpoint.Flags().Has(object.FlagDestroyed) {
			s.listRemove(spring)
			continue
		}
		firstPosition, secondPosition := firstEndpoint.Pos(), secondEndpoint.Pos()
		displacement := secondPosition.Sub(firstPosition)
		dx := float64(displacement.X)
		dy := float64(displacement.Y)
		length := float32(math.Sqrt(dy*dy + dx*dx))
		spring.currentLength = length
		if length > spring.breakDistance {
			s.listRemove(spring)
			continue
		}
		extension := length - spring.restLength
		if spring.modeFlags&springCompressionModeFlag != 0 || extension >= 0.0 {
			if extension > spring.restLength {
				extension = spring.restLength
			}
			force := displacement.Div(length).Mul(extension * spring.stiffness)
			firstEndpoint.ApplyExternalForce_548600(force.Mul(+1))
			legacy.QueueObjectCollision_537610(firstEndpoint)
			secondEndpoint.ApplyExternalForce_548600(force.Mul(-1))
			legacy.QueueObjectCollision_537610(secondEndpoint)
			spring.lastAppliedLength = length
		}
	}
}
