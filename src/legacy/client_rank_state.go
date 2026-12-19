package legacy

import (
	"image"
	"math"

	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func drawLocalPlayerRankMarker_46FAE0() {
	if rankHighlightLine_5AA908 == math.MaxUint32 {
		return
	}
	page := memmap.Int32(rankStateBase, rankHighlightPageOffset_6DE378)
	window := clientRankWindow(rankColumnWindowOffset(int(page), 0))
	if window == nil {
		return
	}
	pos := window.GlobalPos()
	page = memmap.Int32(rankStateBase, rankHighlightPageOffset_6DE378)
	data := clientRankList(rankColumnWindowOffset(int(page), 0))
	if data == nil {
		return
	}
	h := int32(int16(data.LineHeight)) // GAME.EXE 0046FB10 uses MOVSX.
	markerY := int32(pos.Y) + int32(rankHighlightLine_5AA908)*h + h/2
	r := GetClient().R2()
	ink := clientRenderColors.yellow
	r.Data().SetColor2Packed(ink)
	r.DrawPointPacked(image.Pt(int(int32(pos.X)+1), int(markerY)), 3, ink)
}

func rankTeamRowIndex_46FE60(id int32) byte {
	for i := range memmap.Uint8(rankStateBase, rankTeamCountOffset_6DE7D8) {
		if clientRankTeamAt(i).ID == uint32(id) {
			return byte(i)
		}
	}
	return 0
}

func rankTeamRowColor_46FEB0(index byte) byte {
	color := clientRankTeamAt(index).MaterialColor % 10
	return byte(memmap.Uint8(0x587000, 145584+8*uintptr(color)))
}

func localPlayerRankPlace_46FEE0() byte {
	count := memmap.Uint8(rankStateBase, rankPlayerCountOffset_6DE7D9)
	localCode := uint32(ClientPlayerNetCode())
	for i := range count {
		if row := clientRankPlayerAt(i); row.NetCode == localCode {
			place := byte(1)
			ascending := noxflags.HasGame(noxflags.GameModeElimination)
			for index := range count {
				if clientRankAhead(int32(clientRankPlayerAt(index).Score), int32(row.Score), ascending) {
					place++
				}
			}
			return place
		}
	}
	return 0
}

func teamRankPlaceForScore_46FF70(score int32) byte {
	place := byte(1)
	ascending := noxflags.HasGame(noxflags.GameModeElimination)
	for i := range memmap.Uint8(rankStateBase, rankTeamCountOffset_6DE7D8) {
		if clientRankAhead(clientRankTeamAt(i).Score, score, ascending) {
			place++
		}
	}
	return place
}

func clientRankAhead(a, b int32, ascending bool) bool {
	if ascending {
		return a < b
	}
	return a > b
}

func rankViewVisible_470580() int32 {
	return int32(bool2int(activeRankView_6DE7DC != RankViewClosed &&
		rankRootWindow_6DE794 != nil && !rankRootWindow_6DE794.GetFlags().IsHidden()))
}

func openRankViewFromFirstPage_4705B0() {
	win := rankRootWindow_6DE794
	if win == nil {
		return
	}
	if win.GetFlags().IsHidden() {
		win.Show()
	}
	activeRankView_6DE7DC = RankViewClosed
	CycleRankView_4703F0()
}

// GAME.EXE 004705F0 (PE32 file offset 0x705F0) tracks the red and blue flag carriers.
func updateRankFlagCarrier_4705F0(flagState, flagMaterialIndex byte, carrierNetCode int16) byte {
	if flagMaterialIndex != byte(server.TeamRed) && flagMaterialIndex != byte(server.TeamBlue) {
		return flagMaterialIndex
	}
	carrier := memmap.PtrUint16(rankStateBase, rankFlagCarriersOffset_6DE7E4+2*uintptr(flagMaterialIndex-byte(server.TeamRed)))
	switch flagState {
	case server.TeamFlagAtHome, server.TeamFlagDropped:
		*carrier = 0
	case server.TeamFlagCarried:
		*carrier = uint16(carrierNetCode)
		if flagMaterialIndex == byte(server.TeamRed) {
			return byte(carrierNetCode)
		}
	}
	return flagState
}

// GAME.EXE 00470650 (PE32 file offset 0x70650) tracks the FlagBall carrier.
func updateRankBallCarrier_470650(ballState byte, carrierNetCode int16) byte {
	carrier := memmap.PtrUint16(rankStateBase, rankBallCarrierOffset_6DE7E8)
	switch ballState {
	case server.GameBallAtHome, server.GameBallAway:
		*carrier = 0
	case server.GameBallCarriedByRed, server.GameBallCarriedByBlue:
		*carrier = uint16(carrierNetCode)
		return byte(carrierNetCode)
	}
	return ballState
}

const (
	rankFlagCarriersOffset_6DE7E4 = 0x6DE7E4 - 0x5D4594 // Two PE32 uint16 flag carrier net codes.
	rankBallCarrierOffset_6DE7E8  = 0x6DE7E8 - 0x5D4594 // The Flagball carrier net code.
)

func ClearRankObjectiveCarriers_470680() {
	carriers := memmap.PtrT[[3]uint16](rankStateBase, rankFlagCarriersOffset_6DE7E4)
	clear(carriers[:])
}

func rankViewActive_4706A0() int32 {
	return int32(bool2int(rankRootWindow_6DE794 != nil && activeRankView_6DE7DC != RankViewClosed))
}
