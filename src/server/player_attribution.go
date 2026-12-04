package server

// The original Player fields at 3600..3608 retain the most recent opposing
// player responsible for an offensive action. Player death handling accepts
// this attribution for ten seconds, then clears the pending flag.
func (p *Player) SetLastAggressorPending(pending uint32) {
	p.LastAggressorPending = pending
}

func (p *Player) SetLastAggressorPlayerIndex(playerIndex uint32) {
	p.LastAggressorPlayerIndex = playerIndex
}

func (p *Player) SetLastAggressorFrame(frame uint32) {
	p.lastAggressorFrame = frame
}

func (p *Player) LastAggressorState() (pending, playerIndex, frame uint32) {
	return p.LastAggressorPending, p.LastAggressorPlayerIndex, p.lastAggressorFrame
}
