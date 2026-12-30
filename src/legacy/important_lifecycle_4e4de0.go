package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func (q *ImportantPacketQueue) Reset_4E4DE0() int32 {
	q.freePool()
	q.ResetSendCounters_4E4ED0()
	clear(q.rateControls[:])
	q.setFirst(nil)
	q.setLast(nil)
	return q.initializeImportantRates4E4EF0()
}

func (q *ImportantPacketQueue) updateImportantRateControl_4E4E50(index int32) int32 {
	divisor := uint32(1)
	if InternetGameFlagInWorld_85B7B0(q.world) == 1 {
		divisor = ServerUpdateRateInWorld_40A6C0(q.world)
	}

	rate := &q.rateControls[index]
	interval := uint32(rate.resendInterval)
	if interval > 2 {
		frames := q.tickRate() / divisor
		rate.lowerThreshold = uint32(frames * (interval - 1) * uint32(rate.resendsPerUpdate))
	} else {
		rate.lowerThreshold = 0
	}
	frames := q.tickRate() / divisor
	rate.threshold = uint32(frames * interval * uint32(rate.resendsPerUpdate))
	return int32(rate.threshold)
}

func (q *ImportantPacketQueue) ResetSendCounters_4E4ED0() int32 {
	clear(q.sendCounters[:])
	return 0
}

func (q *ImportantPacketQueue) ResetRates_4E4EF0() int32 {
	clear(q.rateControls[:])
	return q.initializeImportantRates4E4EF0()
}

func (q *ImportantPacketQueue) initializeImportantRates4E4EF0() int32 {
	var result int32
	for index := range q.rateControls {
		result = q.resetImportantPlayerRate_4E4F40(int32(index))
	}
	return result
}

func (q *ImportantPacketQueue) resetImportantPlayerCounter_4E4F30(index int32) int32 {
	q.sendCounters[index] = 0
	return index
}

func (q *ImportantPacketQueue) resetImportantPlayerRate_4E4F40(index int32) int32 {
	rate := &q.rateControls[index]
	rate.resendInterval = 2
	rate.resendsPerUpdate = 1
	rate.updateRate = uint8(ServerUpdateRateInWorld_40A6C0(q.world))
	return q.updateImportantRateControl_4E4E50(index)
}

func (q *ImportantPacketQueue) PurgeObjectPackets_4E4F80() int32 {
	for packet := q.first; packet != nil; {
		opcode := netmsg.Op(packet.payload[0])
		next := packet.next
		if opcode >= netmsg.MSG_DESTROY_OBJECT && opcode <= netmsg.MSG_OBJECT_IN_SHADOWS {
			q.removeImportantPacket_4E4FC0(packet)
		}
		packet = next
	}
	return 0
}

func (q *ImportantPacketQueue) removeImportantPacket_4E4FC0(packet *importantPacket) {
	prev := packet.prev
	next := packet.next
	if prev != nil {
		setImportantNext(prev, next)
	} else {
		q.setFirst(next)
	}
	if next != nil {
		setImportantPrev(next, prev)
	} else {
		q.setLast(prev)
	}
	alloc.AsClass(q.pool).FreeObjectFirst(unsafe.Pointer(packet))
}

func (q *ImportantPacketQueue) freePool() {
	if pool := q.pool; pool != nil {
		alloc.AsClass(pool).Free()
	}
	q.setPool(nil)
}

func (q *ImportantPacketQueue) ReleaseOwned() {
	if q.world == nil {
		return
	}
	q.freePool()
	*q = ImportantPacketQueue{}
}

func (q *ImportantPacketQueue) ResetPlayerRate_4E4F40(index ntype.PlayerInd) {
	q.resetImportantPlayerRate_4E4F40(int32(index))
}

func (q *ImportantPacketQueue) ResetPlayerCounter_4E4F30(index ntype.PlayerInd) {
	q.resetImportantPlayerCounter_4E4F30(int32(index))
}

func resetImportantPacketQueue_4E4DE0() int32 {
	return importantQueue.Reset_4E4DE0()
}

func updateImportantRateControl_4E4E50(index int32) int32 {
	return importantQueue.updateImportantRateControl_4E4E50(index)
}

func resetImportantSendCounters_4E4ED0() int32 {
	return importantQueue.ResetSendCounters_4E4ED0()
}

func resetImportantRateControls_4E4EF0() int32 {
	return importantQueue.ResetRates_4E4EF0()
}

func resetImportantPlayerCounter_4E4F30(index int32) int32 {
	return importantQueue.resetImportantPlayerCounter_4E4F30(index)
}

func resetImportantPlayerRate_4E4F40(index int32) int32 {
	return importantQueue.resetImportantPlayerRate_4E4F40(index)
}

func purgeImportantObjectPackets_4E4F80() int32 {
	return importantQueue.PurgeObjectPackets_4E4F80()
}

func removeImportantPacket_4E4FC0(packet *importantPacket) {
	importantQueue.removeImportantPacket_4E4FC0(packet)
}
