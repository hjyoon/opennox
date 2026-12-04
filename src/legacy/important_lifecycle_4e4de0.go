package legacy

import (
	"unsafe"

	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func importantRates4E4E50() *importantRateControls {
	return memmap.PtrT[importantRateControls](0x5D4594, 1565124)
}

func importantCounters4E4ED0() *importantCounters {
	return memmap.PtrT[importantCounters](0x5D4594, 1565524)
}

func resetImportantQueue() int32 {
	if pool := importantQueue.pool; pool != nil {
		alloc.AsClass(pool).Free()
	}
	setImportantAllocClassC(nil)
	resetImportantCounters()
	rates := importantRates4E4E50()
	clear(rates[:])
	setImportantFirst(nil)
	setImportantLast(nil)
	return initializeImportantRates4E4EF0(rates)
}

func updateImportantRateControl(index int32) int32 {
	divisor := uint32(1)
	if internetGameFlag_85B7B0 == 1 {
		divisor = uint32(serverUpdateRate_40A6C0())
	}

	rate := &importantRates4E4E50()[index]
	interval := uint32(rate.resend_interval)
	if interval > 2 {
		frames := gameFPS() / divisor
		rate.lower_threshold = uint32(frames * (interval - 1) * uint32(rate.resends_per_update))
	} else {
		rate.lower_threshold = 0
	}
	frames := gameFPS() / divisor
	rate.threshold = uint32(frames * interval * uint32(rate.resends_per_update))
	return int32(rate.threshold)
}

func resetImportantCounters() int32 {
	clear(importantCounters4E4ED0()[:])
	return 0
}

func resetImportantRates() int32 {
	rates := importantRates4E4E50()
	clear(rates[:])
	return initializeImportantRates4E4EF0(rates)
}

func initializeImportantRates4E4EF0(rates *importantRateControls) int32 {
	var result int32
	for index := range rates {
		result = resetImportantPlayerRate(int32(index))
	}
	return result
}

func resetImportantPlayerCounter(index int32) int32 {
	importantCounters4E4ED0()[index] = 0
	return index
}

func resetImportantPlayerRate(index int32) int32 {
	rate := &importantRates4E4E50()[index]
	rate.resend_interval = 2
	rate.resends_per_update = 1
	rate.update_rate = uint8(serverUpdateRate_40A6C0())
	return updateImportantRateControl(index)
}

func cleanupImportantPackets() int32 {
	for packet := importantQueue.first; packet != nil; {
		kind := packet.payload[0]
		next := packet.next
		if kind >= 0x31 && kind <= 0x33 {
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
