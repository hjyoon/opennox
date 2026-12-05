package legacy

import (
	"unsafe"

	"github.com/opennox/libs/noxnet/netmsg"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func importantRateTable_752758() *importantRateControls {
	return memmap.PtrT[importantRateControls](0x5D4594, 0x752758-0x5D4594)
}

func importantSendCounters_7528E8() *importantCounters {
	return memmap.PtrT[importantCounters](0x5D4594, 0x7528E8-0x5D4594)
}

func resetImportantPacketQueue_4E4DE0() int32 {
	if pool := importantQueue.pool; pool != nil {
		alloc.AsClass(pool).Free()
	}
	setImportantAllocClassC(nil)
	resetImportantSendCounters_4E4ED0()
	rates := importantRateTable_752758()
	clear(rates[:])
	setImportantFirst(nil)
	setImportantLast(nil)
	return initializeImportantRates4E4EF0(rates)
}

func updateImportantRateControl_4E4E50(index int32) int32 {
	divisor := uint32(1)
	if internetGameFlag_85B7B0 == 1 {
		divisor = uint32(serverUpdateRate_40A6C0())
	}

	rate := &importantRateTable_752758()[index]
	interval := uint32(rate.resendInterval)
	if interval > 2 {
		frames := gameFPS() / divisor
		rate.lowerThreshold = uint32(frames * (interval - 1) * uint32(rate.resendsPerUpdate))
	} else {
		rate.lowerThreshold = 0
	}
	frames := gameFPS() / divisor
	rate.threshold = uint32(frames * interval * uint32(rate.resendsPerUpdate))
	return int32(rate.threshold)
}

func resetImportantSendCounters_4E4ED0() int32 {
	clear(importantSendCounters_7528E8()[:])
	return 0
}

func resetImportantRateControls_4E4EF0() int32 {
	rates := importantRateTable_752758()
	clear(rates[:])
	return initializeImportantRates4E4EF0(rates)
}

func initializeImportantRates4E4EF0(rates *importantRateControls) int32 {
	var result int32
	for index := range rates {
		result = resetImportantPlayerRate_4E4F40(int32(index))
	}
	return result
}

func resetImportantPlayerCounter_4E4F30(index int32) int32 {
	importantSendCounters_7528E8()[index] = 0
	return index
}

func resetImportantPlayerRate_4E4F40(index int32) int32 {
	rate := &importantRateTable_752758()[index]
	rate.resendInterval = 2
	rate.resendsPerUpdate = 1
	rate.updateRate = uint8(serverUpdateRate_40A6C0())
	return updateImportantRateControl_4E4E50(index)
}

func purgeImportantObjectPackets_4E4F80() int32 {
	for packet := importantQueue.first; packet != nil; {
		opcode := netmsg.Op(packet.payload[0])
		next := packet.next
		if opcode >= netmsg.MSG_DESTROY_OBJECT && opcode <= netmsg.MSG_OBJECT_IN_SHADOWS {
			removeImportantPacket(packet)
		}
		packet = next
	}
	return 0
}

func removeImportantPacket(packet *importantPacket) {
	prev := packet.prev
	next := packet.next
	if prev != nil {
		setImportantNext(prev, next)
	} else {
		setImportantFirst(next)
	}
	if next != nil {
		setImportantPrev(next, prev)
	} else {
		setImportantLast(prev)
	}
	alloc.AsClass(importantQueue.pool).FreeObjectFirst(unsafe.Pointer(packet))
}
