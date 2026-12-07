package server

import (
	"unsafe"

	"github.com/opennox/libs/object"
	"github.com/opennox/libs/types"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/sound"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

type audioEventObj struct {
	ID   sound.ID
	Obj  *Object
	Kind int
	Code uint32
}

type audioEventPos struct {
	ID   sound.ID
	Pos  types.Pointf
	Kind int
	Code uint32
}

type OnSoundFunc func(id sound.ID, kind int, obj *Object, pos types.Pointf)

type serverAudio struct {
	s          *Server
	alloc      alloc.ClassT[AudioEvent]
	inited     bool
	head       *AudioEvent
	bySound    [1024]serverSoundDescriptor
	bitmap     soundBitmap501E80
	onSound    []OnSoundFunc
	delayedObj []audioEventObj
	delayedPos []audioEventPos
	// inAudio indicates that the server is currently accepting audio events.
	//
	// If this flag is set, all audio events will be added directly to the list.
	// And if not, we will queue them for the next frame.
	inAudio bool
}

type AudioEvent struct {
	nextQueuedEvent   *AudioEvent  // PE32 +0x00, next event in the server queue.
	Sound             sound.ID     // PE32 +0x04.
	Pos               types.Pointf // PE32 +0x08.
	Obj               *Object      // PE32 +0x10, source object if present.
	Kind              int          // PE32 +0x14, team scope 1 and player scope 2.
	Code              uint32       // PE32 +0x18, team ID or target player net code for a scoped event.
	nextForSound      *AudioEvent  // PE32 +0x1C, next event of this sound in the listener's ranked list.
	AudibilityPercent int          // PE32 +0x20, distance-adjusted volume sent to the listener.
}

// The GAME.EXE table at 00753B80 uses 0x1C-byte PE32 entries.
type serverSoundDescriptor struct {
	MaxDist              int         // PE32 +0x00.
	HearingFlags         uint32      // PE32 +0x04. GAME.EXE 0050190D reads the flags used by monster hearing.
	BaseVolumePercent    uint32      // PE32 +0x08, the AUD volume byte or AVNT opcode 3.
	SampleReferenceCount uint32      // PE32 +0x0C, incremented for each nonempty sample name.
	SelectionFlags       uint32      // PE32 +0x10. Bit 0x10 prefers the new event at similar audibility in 00501F30.
	PerListenerLimit     int         // PE32 +0x14. Zero selects direct delivery at 00501E56.
	ListenerListHead     *AudioEvent // PE32 +0x18, initialized for each listener pass.
}

func (s *serverAudio) Init(srv *Server) {
	if s.inited {
		return
	}
	s.s = srv
	s.alloc = alloc.NewClassT("AudEvent", AudioEvent{}, 128)
	for i := range s.bySound[:len(s.bySound)-1] {
		p := &s.bySound[i]
		p.MaxDist = 600
		p.BaseVolumePercent = 0
		p.SampleReferenceCount = 0
		p.SelectionFlags = 0
		p.PerListenerLimit = 0
		p.ListenerListHead = nil
	}
	s.inited = true
}

func (s *serverAudio) Free() {
	if s.inited {
		s.alloc.Free()
		s.head = nil
		s.onSound = nil
		s.inAudio = false
		s.delayedObj = nil
		s.delayedPos = nil
		s.inited = false
	}
}

func (s *serverAudio) Reset() {
	s.resetAudioEvents502100()
	s.inAudio = true
	// Replay events queued outside the audio loop.
	for _, a := range s.delayedObj {
		s.EventObj(a.ID, a.Obj, a.Kind, a.Code)
	}
	s.delayedObj = s.delayedObj[:0]
	for _, a := range s.delayedPos {
		s.EventPos(a.ID, a.Pos, a.Kind, a.Code)
	}
	s.delayedPos = s.delayedPos[:0]
}

func (s *serverAudio) OnSound(fnc OnSoundFunc) {
	s.onSound = append(s.onSound, fnc)
}

func (s *serverAudio) HearingFlags_501900(id sound.ID) int {
	return int(s.bySound[id].HearingFlags)
}

// Deprecated: Use HearingFlags_501900.
func (s *serverAudio) Flags(id sound.ID) int {
	return s.HearingFlags_501900(id)
}

func (s *serverAudio) MaxDist(id sound.ID) int {
	return s.bySound[id].MaxDist
}

// SampleReferenceCount_501940 supplies the original gate for queuing this sound.
func (s *serverAudio) SampleReferenceCount_501940(id sound.ID) int32 {
	if id < 0 || id >= sound.ID(len(s.bySound)) {
		return 0
	}
	return int32(s.bySound[id].SampleReferenceCount)
}

func (s *serverAudio) PerListenerLimit(id sound.ID) int {
	return s.bySound[id].PerListenerLimit
}

func (s *serverAudio) enqueueObjectAudio_501960(id sound.ID, obj *Object, kind int, code uint32, native bool) uintptr {
	if noxflags.HasGame(noxflags.GameMapCleanup) {
		return 1
	}
	if id == 0 || obj == nil {
		return 0
	}
	if sampleCount := s.SampleReferenceCount_501940(id); sampleCount <= 0 {
		return uintptr(sampleCount)
	}
	if noxflags.HasGame(noxflags.GameModeQuest) && obj.Class().Has(object.ClassPlayer) && s.s.Players.IsPlayerSaveLoading_419E60(obj) {
		return 1
	}

	var previous *AudioEvent
	if p := s.alloc.NewObject(); p != nil {
		p.Sound = id
		if obj.Flags().Has(object.FlagDestroyed) {
			p.Obj = nil
		} else {
			p.Obj = obj
		}
		p.Pos = obj.Pos()
		p.Kind = kind
		p.Code = code
		if native && kind != 2 {
			s.notifyObjectSound(id, obj, kind)
		}
		previous = s.head
		p.nextQueuedEvent = previous
		s.head = p
	}
	if !native {
		s.notifyObjectSound(id, obj, kind)
	}
	return uintptr(unsafe.Pointer(previous))
}

func (s *serverAudio) notifyObjectSound(id sound.ID, obj *Object, kind int) {
	for _, fnc := range s.onSound {
		fnc(id, kind, obj, obj.Pos())
	}
}

func (s *serverAudio) enqueuePositionAudio_501A30(id sound.ID, pos types.Pointf, kind int, code uint32, native bool) {
	if noxflags.HasGame(noxflags.GameMapCleanup) {
		return
	}
	if id == 0 || s.SampleReferenceCount_501940(id) <= 0 {
		return
	}
	if event := s.alloc.NewObject(); event != nil {
		event.Sound = id
		event.Pos = pos
		event.Obj = nil
		event.Kind = kind
		event.Code = code
		if native && kind != 2 {
			s.notifyPositionSound(id, pos, kind)
		}
		event.nextQueuedEvent = s.head
		s.head = event
	}
	if !native {
		s.notifyPositionSound(id, pos, kind)
	}
}

func (s *serverAudio) notifyPositionSound(id sound.ID, pos types.Pointf, kind int) {
	for _, fnc := range s.onSound {
		fnc(id, kind, nil, pos)
	}
}

func (s *serverAudio) EachEvent(fnc func(ev *AudioEvent)) {
	for it := s.head; it != nil; it = it.nextQueuedEvent {
		fnc(it)
	}
}

func (s *serverAudio) EventObj(id sound.ID, iobj Obj, kind int, code uint32) {
	obj := ToObject(iobj)
	if !s.inAudio {
		s.delayedObj = append(s.delayedObj, audioEventObj{
			ID: id, Obj: obj, Kind: kind, Code: code,
		})
		return
	}
	s.enqueueObjectAudio_501960(id, obj, kind, code, false)
}

// EventObjNative501960 inserts immediately and returns the previous event
// from the server's audio pool, or the original scalar on an early exit.
// The pool owns that address until the next audio reset.
func (s *serverAudio) EventObjNative501960(id sound.ID, obj *Object, kind int, code uint32) uintptr {
	return s.enqueueObjectAudio_501960(id, obj, kind, code, true)
}

// EventPosNative501A30 allocates immediately and invokes hearing before
// linking the new event. GAME.EXE PE32 file offset 0x101A30.
func (s *serverAudio) EventPosNative501A30(id sound.ID, pos types.Pointf, kind int, code uint32) {
	s.enqueuePositionAudio_501A30(id, pos, kind, code, true)
}

func (s *serverAudio) EventPos(id sound.ID, pos types.Pointf, kind int, code uint32) {
	if !s.inAudio {
		s.delayedPos = append(s.delayedPos, audioEventPos{
			ID: id, Pos: pos, Kind: kind, Code: code,
		})
		return
	}
	s.enqueuePositionAudio_501A30(id, pos, kind, code, false)
}
