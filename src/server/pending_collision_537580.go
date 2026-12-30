package server

import "unsafe"

// PendingCollisionQueue537580 owns the original collision links at native
// width. CollisionNextPE32 retains the legacy zero/removed marker; links never store
// truncated object addresses in that DWORD.
type PendingCollisionQueue537580 struct {
	head, tail *Object
	links      map[*Object]*Object
}

type PendingCollisionRuntime537610 struct {
	TypeByName         func(string) uint32
	Fist, UndeadKiller unsafe.Pointer
	PreparePath        func()
}

func (q *PendingCollisionQueue537580) Head() *Object { return q.FirstPendingCollision_537740() }
func (q *PendingCollisionQueue537580) Tail() *Object { return q.tail }
func (q *PendingCollisionQueue537580) Empty() bool   { return q.IsPendingCollisionQueueEmpty_537590() }

func (q *PendingCollisionQueue537580) FirstPendingCollision_537740() *Object { return q.head }

func (q *PendingCollisionQueue537580) IsPendingCollisionQueueEmpty_537590() bool {
	return q.head == nil
}

func (q *PendingCollisionQueue537580) Contains(obj *Object) uint32 {
	return obj.CollisionQueueFlags & 1
}

func (q *PendingCollisionQueue537580) Next(obj *Object) (*Object, bool) {
	return q.NextPendingCollision_537750(obj)
}

// NextPendingCollision_537750 reports a known nil tail as a native link.
// The C adapter retains raw DWORD results for objects outside this owner.
func (q *PendingCollisionQueue537580) NextPendingCollision_537750(obj *Object) (*Object, bool) {
	if obj == nil {
		return nil, true
	}
	next, ok := q.links[obj]
	return next, ok
}

func (q *PendingCollisionQueue537580) Remove(obj *Object) {
	if q.Contains(obj) == 0 {
		return
	}
	var previous *Object
	current := q.head
	for current != nil && current != obj {
		previous, current = current, q.links[current]
	}
	if current == nil {
		return
	}
	next := q.links[obj]
	if previous != nil {
		q.links[previous] = next
		previous.CollisionNextPE32 = 0
	} else {
		q.head = next
	}
	if q.tail == obj {
		q.tail = previous
	}
	delete(q.links, obj)
	obj.CollisionNextPE32 = 0xffffffff
	obj.CollisionQueueFlags &^= 1
}

// Pop requires a nonempty queue, as does original 00537700. Callers test the
// head before draining; an empty call retains the original fault boundary.
func (q *PendingCollisionQueue537580) Pop() *Object {
	obj := q.head
	next := q.links[obj]
	q.head = next
	if next == nil {
		q.tail = nil
	}
	delete(q.links, obj)
	obj.CollisionNextPE32 = 0xffffffff
	obj.CollisionQueueFlags &^= 1
	return obj
}

func (q *PendingCollisionQueue537580) append(obj *Object) {
	if q.links == nil {
		q.links = make(map[*Object]*Object)
	}
	if q.tail != nil {
		q.links[q.tail] = obj
		q.tail.CollisionNextPE32 = 0
	} else {
		q.head = obj
	}
	q.tail = obj
	q.links[obj] = nil
	obj.CollisionNextPE32 = 0
	obj.CollisionQueueFlags |= 1
}

// Enqueue preserves the original gates, live reads after both type lookups,
// full lookup result words, low-byte return and path reset ordering.
func (q *PendingCollisionQueue537580) Enqueue(obj *Object, runtime PendingCollisionRuntime537610) byte {
	result := byte(uintptr(obj.Update))
	if obj.Update == nil {
		result = byte(uintptr(obj.Collide))
		if obj.Collide == nil || uint32(obj.ObjFlags)&0x40 != 0 {
			return result
		}
	}
	class := uint32(obj.ObjClass)
	if class&0x400000 != 0 || uint32(obj.ObjFlags)&8 != 0 {
		spikeType := runtime.TypeByName("Spike")
		periodicSpikeType := runtime.TypeByName("PeriodicSpike")
		result = byte(periodicSpikeType)
		class = uint32(obj.ObjClass)
		specialCollide := obj.Collide != nil && (obj.Collide == runtime.Fist || obj.Collide == runtime.UndeadKiller)
		if class&0xe080 == 0 && !specialCollide && uint32(obj.TypeInd) != spikeType && uint32(obj.TypeInd) != periodicSpikeType {
			return result
		}
	}
	if uint32(obj.ObjFlags)&4 == 0 {
		return result
	}
	if class&0x2008 != 0 {
		runtime.PreparePath()
	}
	// Original 005485F0 is RET; it has no state or return-value effect here.
	result = byte(obj.CollisionQueueFlags)
	if result&1 == 0 {
		q.append(obj)
		result = byte(obj.CollisionQueueFlags)
	}
	return result
}
