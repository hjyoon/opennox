package cfixture

/*
#include <stdlib.h>
#include <string.h>
#include "stats_end_native.h"

static uint32_t stats_packet_fields(uint8_t* out, size_t capacity, uint32_t* sequence) {
	uint8_t blob[] = {0x12, 0x34, 0x56};
	uint16_t number = 0x89ab;
	void* fields = nox_stats_field_native_prepend(NULL, "BLOB", 20, sizeof(blob), blob);
	fields = nox_stats_field_native_prepend(fields, "NUM", 3, sizeof(number), &number);
	fields = nox_stats_field_native_prepend(fields, "ZERO", 20, 0, NULL);
	memset(blob, 0, sizeof(blob));
	number = 0;
	uint32_t length;
	uint16_t* packet = nox_stats_packet_native_finish(fields, &length, sequence);
	if (packet && length <= capacity) {
		memcpy(out, packet, length);
	}
	free(packet);
	return length;
}
*/
import "C"

func StatsPacketForeignFields() (packet [36]byte, length, sequence uint32) {
	next := C.uint32_t(^uint32(0))
	n := C.stats_packet_fields((*C.uint8_t)(&packet[0]), C.size_t(len(packet)), &next)
	return packet, uint32(n), uint32(next)
}
