package legacy

import (
	"image"
	"math"

	noxcolor "github.com/opennox/libs/color"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/server"
)

func clientRankDrawHighlight() {
	page := memmap.Int32(0x5D4594, 1088996)
	offset := int(1090060 + 4*page)
	data := clientRankList(offset)
	if data == nil || clientRankHighlightRow == math.MaxUint32 {
		return
	}
	pos := clientRankWindow(offset).GlobalPos()
	h := int32(data.LineHeight)
	markerY := int32(pos.Y) + int32(clientRankHighlightRow)*h + h/2
	r := GetClient().R2()
	r.Data().SetColor2(noxcolor.RGBA5551(int32(clientRenderColors.yellow)))
	r.DrawPoint(image.Pt(int(int32(pos.X)+1), int(markerY)), 3, r.Data().Color2())
}

func clientRankTeamIndex(id int32) byte {
	for i := range memmap.Uint8(0x5D4594, 1090116) {
		if clientRankTeamAt(i).ID == uint32(id) {
			return byte(i)
		}
	}
	return 0
}

func clientRankTeamColor(index byte) byte {
	color := clientRankTeamAt(byte(index)).Color % 10
	return byte(memmap.Uint8(0x587000, 145584+8*uintptr(color)))
}

func clientRankLocalPosition() byte {
	count := memmap.Uint8(0x5D4594, 1090117)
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

func clientRankTeamPosition(score int32) byte {
	place := byte(1)
	ascending := noxflags.HasGame(noxflags.GameModeElimination)
	for i := range memmap.Uint8(0x5D4594, 1090116) {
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

func clientRankIsVisible() int32 {
	return int32(bool2int(clientRankViewMode != 0 &&
		clientRankRoot != nil && !clientRankRoot.GetFlags().IsHidden()))
}

func clientRankSetModeClosed() {
	win := clientRankRoot
	if win == nil {
		return
	}
	if win.GetFlags().IsHidden() {
		win.Show()
	}
	clientRankViewMode = 0
	CycleRankView_4703F0()
}

// GAME.EXE 004705F0 (PE32 file offset 0x705F0) tracks the red and blue flag carriers.
func updateRankFlagCarrier_4705F0(flagState, flagMaterialIndex byte, carrierNetCode int16) byte {
	if flagMaterialIndex != byte(server.TeamRed) && flagMaterialIndex != byte(server.TeamBlue) {
		return flagMaterialIndex
	}
	carrier := memmap.PtrUint16(0x5D4594, rankFlagCarriersOffset_6DE7E4+2*uintptr(flagMaterialIndex-byte(server.TeamRed)))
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
	carrier := memmap.PtrUint16(0x5D4594, rankBallCarrierOffset_6DE7E8)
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
	carriers := memmap.PtrT[[3]uint16](0x5D4594, rankFlagCarriersOffset_6DE7E4)
	clear(carriers[:])
}

func clientRankHasMode() int32 {
	return int32(bool2int(clientRankRoot != nil && clientRankViewMode != 0))
}
