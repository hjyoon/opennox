package ail

// LoadOneShot fills an initialized sample's two input slots with data and
// the Miles end marker. An encoder can use LoadBuffer to refill a stream.
func (h Sample) LoadOneShot(data []byte) bool {
	slot := h.BufferReady()
	if slot < 0 {
		return false
	}
	end := h.BufferReady()
	if end < 0 {
		return false
	}
	// Publish the marker before the data can start the mixer.
	h.LoadBuffer(uint32(end), nil)
	h.LoadBuffer(uint32(slot), data)
	return true
}
