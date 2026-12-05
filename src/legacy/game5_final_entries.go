package legacy

/*
#include "GAME5_2.h"
#include "client__gui__guiinv.h"
*/
import "C"

//export nox_xxx_j_inventoryNameSignInit_467460
func nox_xxx_j_inventoryNameSignInit_467460() C.int {
	return nox_xxx_inventoryNameSignInit_4671E0()
}

//export nox_xxx_j_allocHitArray_511840
func nox_xxx_j_allocHitArray_511840() {
	nox_xxx_allocHitArray_5486D0()
}

//export nullsub_8
func nullsub_8(unusedFirst, unusedSecond C.int) C.int { return 0 }

// GAME.EXE 00487CA0 returns immediately.
//
//export nullsub_9
func nullsub_9(unusedWord C.uint32_t) {}

// GAME.EXE 00487CF0 returns immediately.
//
//export nullsub_10
func nullsub_10(unusedWord C.uint32_t) {}

// The map decoration caller passes its room to the no-op at GAME.EXE 00524300.
//
//export nullsub_28
func nullsub_28(unusedRoomWord C.uint32_t) {}

//export nullsub_29
func nullsub_29() {}

// GAME.EXE 005485F0 returns immediately.
//
//export nullsub_30
func nullsub_30(unusedWord C.uint32_t) {}

// GAME.EXE 00560840 returns immediately.
//
//export nullsub_31
func nullsub_31(unusedWord C.uint32_t) {}

// The obelisk transfer calls the no-op at GAME.EXE 004E4770.
//
//export nullsub_35
func nullsub_35(unusedObjectWord, unusedValue C.uint32_t) {}
