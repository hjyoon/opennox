package netlist

import (
	"slices"

	"github.com/opennox/libs/common"

	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/inputtrace"
)

const (
	bufSize    = 2048
	maxPackets = 512
	hostIndex  = common.MaxPlayers - 1

	// GAME.EXE 0040EAF8, 0040EB95 and 0040EF0B check queued bytes before allocating storage.
	packetQueueByteLimit = 0x7f0
)

type Kind byte

const (
	Kind0 = Kind(iota)
	Kind1
	Kind2
)

// ServerMessageQueue carries ordinary host-to-client messages. GAME.EXE
// 004D183B passes its value to the first-map queue reset.
const ServerMessageQueue = Kind1

func New() *List {
	return &List{
		buffersList: [3][]buffer{
			make([]buffer, common.MaxPlayers),
			make([]buffer, common.MaxPlayers),
			make([]buffer, common.MaxPlayers),
		},
	}
}

type List struct {
	buffersList [3][]buffer
	messageList [3][common.MaxPlayers]*MsgList

	packedServerUpdateBytes_752044 int // GAME.EXE 0040EB88 reads the size before the important messages.
}

// PacketBuffer holds one packed batch of queued packets.
type PacketBuffer [bufSize]byte

type buffer struct {
	buf [bufSize]byte
	cur int
}

func (s *List) Init() {
	for i := 0; i < common.MaxPlayers; i++ {
		s.messageList[0][i] = nil
		s.messageList[1][i] = allocatePendingPacketQueue_420890()
		s.messageList[2][i] = allocatePendingPacketQueue_420890()
	}
	s.messageList[0][hostIndex] = allocatePendingPacketQueue_420890()
}

func (s *List) Free() {
	for i := 0; i < common.MaxPlayers; i++ {
		for j := 0; j < 3; j++ {
			if l := s.messageList[j][i]; l != nil {
				l.Free()
				s.messageList[j][i] = nil
			}
		}
	}
}

func (s *List) fitsClientSendQueue_40EAC0(ind ntype.PlayerInd, kind Kind, size int) bool {
	queue := s.ByInd(ind, kind)
	queuedBytes := queue.Size()
	if kind == Kind1 {
		queuedBytes += s.ByInd(ind, Kind2).Size()
	}
	return queuedBytes+size <= packetQueueByteLimit && queue.Count() < maxPackets
}

func (s *List) fitsAfterServerUpdate_40EB60(ind ntype.PlayerInd, kind Kind, size int) bool {
	queue := s.ByInd(ind, kind)
	return queue.Size()+size+s.packedServerUpdateBytes_752044 <= packetQueueByteLimit && queue.Count() < maxPackets
}

func (s *List) ResetByInd(ind ntype.PlayerInd, kind Kind) {
	l := s.ByInd(ind, kind)
	if l == nil {
		return
	}
	l.Reset()
	s.buffersList[kind+1][ind].cur = 0
}

// ResetServerUpdateQueue_40F020 clears the queued records and the backing-store
// cursor. GAME.EXE PE32 file offset 0xF020.
func (s *List) ResetServerUpdateQueue_40F020(recipient ntype.PlayerInd) {
	s.ByInd(recipient, Kind2).Reset()
	s.buffersList[0][recipient].cur = 0
}

// Deprecated: Use ResetServerUpdateQueue_40F020.
func (s *List) InitByInd(ind ntype.PlayerInd) {
	s.ResetServerUpdateQueue_40F020(ind)
}

// ClearPacketQueueForAll_40EE90 empties one queue for every player slot in
// order. GAME.EXE PE32 file offset 0xEE90.
func (s *List) ClearPacketQueueForAll_40EE90(queue Kind) {
	for playerIndex := ntype.PlayerInd(0); playerIndex < common.MaxPlayers; playerIndex++ {
		s.ResetByInd(playerIndex, queue)
	}
}

func (s *List) ResetAllInd(kind Kind) { s.ClearPacketQueueForAll_40EE90(kind) }

func (s *List) ResetAll() {
	for i := ntype.PlayerInd(0); i < common.MaxPlayers; i++ {
		s.ResetByInd(i, Kind1)
		s.ResetByInd(i, Kind0)
		s.ResetServerUpdateQueue_40F020(i)
	}
}

func (s *List) appendPacketToFixedQueueBuffer_40EC30(ind ntype.PlayerInd, kind Kind, buf []byte) []byte {
	if len(buf) == 0 {
		return nil
	}
	p := &s.buffersList[kind][ind]
	i := p.cur
	if i+len(buf) > bufSize {
		return nil
	}
	copy(p.buf[i:], buf)
	p.cur += len(buf)
	return p.buf[i : i+len(buf)]
}

func (s *List) allocBuffer(ind ntype.PlayerInd, kind Kind, buf []byte) []byte {
	return s.appendPacketToFixedQueueBuffer_40EC30(ind, kind+1, buf)
}

func (s *List) allocBuffer0(ind ntype.PlayerInd, buf []byte) []byte {
	return s.appendPacketToFixedQueueBuffer_40EC30(ind, Kind0, buf)
}

func (s *List) AddToMsgListCli(ind ntype.PlayerInd, kind Kind, buf []byte) bool {
	l := s.ByInd(ind, kind)
	if len(buf) == 0 {
		return true
	}
	if !s.fitsClientSendQueue_40EAC0(ind, kind, len(buf)) {
		return false
	}
	out := s.allocBuffer(ind, kind, buf)
	if out == nil {
		return false
	}
	l.add(out[:len(buf)], true)
	return true
}

// AddTracedPlayerInput queues the same wire bytes as AddToMsgListCli.
// Only the local Go message list owns the trace marks.
func (s *List) AddTracedPlayerInput(ind ntype.PlayerInd, buf []byte, marks []inputtrace.ControlMark) bool {
	if !s.AddToMsgListCli(ind, Kind0, buf) {
		return false
	}
	if len(buf) != 0 && len(marks) != 0 {
		list := s.ByInd(ind, Kind0)
		if list.inputMarks == nil {
			list.inputMarks = make(map[*netListItem][]inputtrace.ControlMark)
		}
		list.inputMarks[list.last] = slices.Clone(marks)
	}
	return true
}

func (s *List) CopyPacketsA(ind ntype.PlayerInd, kind Kind) []byte {
	return s.CopyPacketsAInto(ind, kind, new(PacketBuffer))
}

// CopyPacketsAInto copies and clears the packet list using the caller's buffer.
// The result is valid until that buffer is reused.
func (s *List) CopyPacketsAInto(ind ntype.PlayerInd, kind Kind, dst *PacketBuffer) []byte {
	data, _ := s.CopyPacketsAIntoWithTrace(ind, kind, dst)
	return data
}

func (s *List) CopyPacketsAIntoWithTrace(ind ntype.PlayerInd, kind Kind, dst *PacketBuffer) ([]byte, []inputtrace.ControlMark) {
	defer s.ResetByInd(ind, kind)
	return s.ByInd(ind, kind).drain(dst[:0])
}

// DrainServerMessagesInto_40ED60 packs ordinary server messages into dst.
// The caller's next queue reset rewinds the storage cursor.
func (s *List) DrainServerMessagesInto_40ED60(ind ntype.PlayerInd, dst *PacketBuffer) []byte {
	data, _ := s.ByInd(ind, ServerMessageQueue).drain(dst[:0])
	return data
}

func (s *List) HandlePacketsA(ind ntype.PlayerInd, kind Kind, fnc func(data []byte)) {
	s.HandlePacketsAWithTrace(ind, kind, func(data []byte, _ []inputtrace.ControlMark) {
		fnc(data)
	})
}

func (s *List) HandlePacketsAWithTrace(ind ntype.PlayerInd, kind Kind, fnc func([]byte, []inputtrace.ControlMark)) {
	s.HandlePacketsAIntoWithTrace(ind, kind, new(PacketBuffer), fnc)
}

// HandlePacketsAIntoWithTrace lends the packed bytes to fnc until it returns.
// GAME.EXE 004DEBAC resets the queue only after the handler returns.
func (s *List) HandlePacketsAIntoWithTrace(ind ntype.PlayerInd, kind Kind, dst *PacketBuffer, fnc func([]byte, []inputtrace.ControlMark)) {
	out, marks := s.ByInd(ind, kind).drain(dst[:0])
	fnc(out, marks)
	s.ResetByInd(ind, kind)
}

func (l *MsgList) drain(out []byte) ([]byte, []inputtrace.ControlMark) {
	var marks []inputtrace.ControlMark
	for {
		var inputMarks []inputtrace.ControlMark
		if l != nil && l.inputMarks != nil {
			inputMarks = l.inputMarks[l.first]
		}
		buf := l.Get()
		if len(buf) == 0 {
			break
		} else if len(out)+len(buf) > cap(out) {
			// TODO: is it okay that it discards data?
			break
		}
		for _, mark := range inputMarks {
			mark.Offset += len(out)
			marks = append(marks, mark)
		}
		out = append(out, buf...)
	}
	return out, marks
}

func (s *List) CopyPacketsB(ind ntype.PlayerInd) []byte {
	return s.CopyWorldUpdatesInto_40F120(ind, new(PacketBuffer))
}

// CopyWorldUpdatesInto_40F120 packs world updates into the caller's buffer.
// GAME.EXE 0040F195 restores the first record that does not fit to the front.
func (s *List) CopyWorldUpdatesInto_40F120(ind ntype.PlayerInd, dst *PacketBuffer) []byte {
	queue := s.ByInd(ind, Kind2)
	out := dst[:0]
	for {
		packet := queue.Get()
		if len(packet) == 0 {
			return out
		}
		if len(out)+len(packet) > len(dst) {
			queue.add(packet, false)
			return out
		}
		out = append(out, packet...)
	}
}

// SetPackedServerUpdateBytes records the output size before important packets
// are appended. GAME.EXE 004DF65D clears it and 004DF760 publishes it.
func (s *List) SetPackedServerUpdateBytes(size int) {
	s.packedServerUpdateBytes_752044 = size
}

// QueueAfterServerUpdate_40ECA0 admits a message using the bytes already packed
// into the outgoing server update, plus the bytes still in this queue.
func (s *List) QueueAfterServerUpdate_40ECA0(ind ntype.PlayerInd, kind Kind, buf []byte) bool {
	l := s.ByInd(ind, kind)
	if len(buf) == 0 {
		return true
	}
	if !s.fitsAfterServerUpdate_40EB60(ind, kind, len(buf)) {
		return false
	}
	out := s.allocBuffer(ind, kind, buf)
	if out == nil {
		return false
	}
	l.add(out[:len(buf)], true)
	return true
}

// AddToMsgListSrv queues a world update and flushes when its budget is full.
// GAME.EXE PE32 file offset 0xEF40.
func (s *List) AddToMsgListSrv(ind ntype.PlayerInd, buf []byte, flush func(ind ntype.PlayerInd)) bool {
	if len(buf) == 0 {
		return true
	}
	if len(buf) > bufSize {
		return false
	}
	updates := s.ByInd(ind, Kind2)
	if updates.Size()+len(buf) <= packetQueueByteLimit && updates.Count() < maxPackets {
		if stored := s.allocBuffer0(ind, buf); stored != nil {
			return updates.add(stored, true)
		}
	}

	timestamp := updates.first
	if flush == nil || timestamp == nil || timestamp.next == nil {
		return false
	}
	playerAnchor := timestamp.next
	timestampSize, anchorSize := len(timestamp.buf), len(playerAnchor.buf)
	headerSize := timestampSize + anchorSize
	flush(ind)
	if updates.first == timestamp {
		return false
	}
	if updates.first == playerAnchor {
		updates.Get()
	}

	// GAME.EXE 00980E9C and 00980EB2 (PE32 0x1D6E9C and 0x1D6EB2)
	// replay the complete timestamp and camera anchor for the next datagram.
	buffer := &s.buffersList[0][ind]
	buffer.cur = headerSize
	for pending := updates.first; pending != nil; pending = pending.next {
		compacted := buffer.buf[buffer.cur : buffer.cur+len(pending.buf)]
		copy(compacted, pending.buf)
		pending.buf = compacted
		buffer.cur += len(compacted)
	}
	updates.add(buffer.buf[timestampSize:headerSize], false)
	updates.add(buffer.buf[:timestampSize], false)
	// The retry at 00980EC8 uses the remaining backing-store capacity.
	if updates.Count() >= maxPackets {
		return false
	}
	stored := s.allocBuffer0(ind, buf)
	if stored == nil {
		return false
	}
	return updates.add(stored, true)
}

func (s *List) ByInd(ind ntype.PlayerInd, kind Kind) *MsgList {
	return s.messageList[kind][ind]
}

func allocatePendingPacketQueue_420890() *MsgList {
	return &MsgList{}
}

type netListItem struct {
	buf  []byte
	prev *netListItem
	next *netListItem
}

type MsgList struct {
	first      *netListItem
	last       *netListItem
	count      int
	size       int
	inputMarks map[*netListItem][]inputtrace.ControlMark
}

func (l *MsgList) Free() {
	*l = MsgList{}
}

func (l *MsgList) Reset() {
	*l = MsgList{}
}

func (l *MsgList) freeItem(item *netListItem) {
	*item = netListItem{}
}

func (l *MsgList) Count() int {
	if l == nil {
		return 0
	}
	return l.count
}

func (l *MsgList) Size() int {
	if l == nil {
		return 0
	}
	return l.size
}

func (l *MsgList) Get() []byte {
	if l == nil || l.first == nil {
		return nil
	}
	item := l.first

	l.count--
	l.size -= len(item.buf)

	if next := item.next; next != nil {
		next.prev = item.prev
	} else {
		l.last = item.prev
	}
	if prev := item.prev; prev != nil {
		prev.next = item.next
	} else {
		l.first = item.next
	}

	buf := item.buf
	if l.inputMarks != nil {
		delete(l.inputMarks, item)
	}
	l.freeItem(item)
	return buf
}

func (l *MsgList) add(buf []byte, appnd bool) bool {
	it := &netListItem{buf: buf}
	if appnd {
		it.prev = l.last
		it.next = nil
		if l.last != nil {
			l.last.next = it
		} else {
			l.first = it
		}
		l.last = it
	} else {
		it.prev = nil
		it.next = l.first
		if l.first != nil {
			l.first.prev = it
		} else {
			l.last = it
		}
		l.first = it
	}
	l.count++
	l.size += len(buf)
	return true
}

func (l *MsgList) FindAndFreeBuf(buf []byte) {
	if l.first == nil {
		return
	}
	buf = buf[:1]
	var item *netListItem
	for p := l.first; p != nil; p = p.next {
		if &p.buf[0] == &buf[0] {
			item = p
			break
		}
	}
	if item == nil {
		return
	}
	l.count--
	l.size -= len(item.buf)

	if next := item.next; next != nil {
		next.prev = item.prev
	} else {
		l.last = item.prev
	}

	if prev := item.prev; prev != nil {
		prev.next = item.next
	} else {
		l.first = item.next
	}
	*item = netListItem{}
}

func (l *MsgList) Each(fnc func(b []byte) bool) {
	if fnc == nil {
		return
	}
	for p := l.first; p != nil; p = p.next {
		if fnc(p.buf) {
			break
		}
	}
}
