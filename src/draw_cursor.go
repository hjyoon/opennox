package opennox

import "github.com/opennox/opennox/v1/legacy"

var noxCursors struct {
	Select     *legacy.ImageRef
	Grab       *legacy.ImageRef
	Pickup     *legacy.ImageRef
	Trade      *legacy.ImageRef
	Talk       *legacy.ImageRef
	Target     *legacy.ImageRef
	Identify   *legacy.ImageRef
	IdentifyNo *legacy.ImageRef
	Repair     *legacy.ImageRef
	CreateGame *legacy.ImageRef
	Busy       *legacy.ImageRef
	Buy        *legacy.ImageRef
	Sell       *legacy.ImageRef
	Use        *legacy.ImageRef
	Move       *legacy.ImageRef
	PickupFar  *legacy.ImageRef
	Caution    *legacy.ImageRef
}

// GAME.EXE VA 0x477710, PE32 file offset 0x077710.
func loadCursorImages_477710() {
	p := &noxCursors
	if p.Select != nil {
		return
	}
	p.Select = findImageResource_42FA20("CursorSelect")
	p.Grab = findImageResource_42FA20("CursorGrab")
	p.Pickup = findImageResource_42FA20("CursorPickup")
	p.Trade = findImageResource_42FA20("CursorTrade")
	p.Target = findImageResource_42FA20("CursorTarget")
	p.Talk = findImageResource_42FA20("CursorTalk")
	p.Identify = findImageResource_42FA20("CursorIdentify")
	p.IdentifyNo = findImageResource_42FA20("CursorIdentifyNo")
	p.Repair = findImageResource_42FA20("CursorRepair")
	p.CreateGame = findImageResource_42FA20("CursorCreateGame")
	p.Busy = findImageResource_42FA20("CursorBusy")
	p.Buy = findImageResource_42FA20("CursorBuy")
	p.Sell = findImageResource_42FA20("CursorSell")
	p.Use = findImageResource_42FA20("CursorUse")
	p.Move = findImageResource_42FA20("CursorMove")
	p.PickupFar = findImageResource_42FA20("CursorPickupFar")
	p.Caution = findImageResource_42FA20("CursorCaution")
}
