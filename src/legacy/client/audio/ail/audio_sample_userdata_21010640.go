//go:build !server

package ail

// liveDriverSlot checks ownership while holding the driver's lock. A handle
// looked up before release can outlive the driver's use of this sample.
func (s *audioSample) liveDriverSlot() *audioSampleSlot {
	slot := &s.d.sampleSlots[s.driverSlot]
	if slot.sample != s {
		return nil
	}
	return slot
}

func (h Sample) UserData() any {
	if audioDebug {
		audioLog.Println("AIL_sample_user_data")
	}
	if useE2EMockAudio() {
		return nil
	}
	s := h.get()
	if s == nil {
		return nil
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	slot := s.liveDriverSlot()
	if slot == nil {
		return nil
	}
	if slot.writtenWords&1 != 0 {
		return slot.userWords[0]
	}
	return s.callbackOwner
}

func (h Sample) SetUserData(value any) {
	if word, ok := value.(uint32); ok {
		h.SetUserDataWord(0, word)
		return
	}
	if audioDebug {
		audioLog.Println("AIL_set_sample_user_data")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	if slot := s.liveDriverSlot(); slot != nil {
		slot.userWords[0] = 0
		slot.writtenWords &^= 1
		s.callbackOwner = value
	}
}

// UserDataWord reads a Miles 32-bit user word and reports whether it was set.
func (h Sample) UserDataWord(index uint32) (uint32, bool) {
	if audioDebug {
		audioLog.Println("AIL_sample_user_data")
	}
	if useE2EMockAudio() {
		return 0, false
	}
	s := h.get()
	if s == nil {
		return 0, false
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	slot := s.liveDriverSlot()
	if slot == nil || index >= uint32(len(slot.userWords)) {
		return 0, false
	}
	return slot.userWords[index], slot.writtenWords&(1<<index) != 0
}

// SetUserDataWord writes a word that survives initialization and slot reuse.
func (h Sample) SetUserDataWord(index, value uint32) {
	if audioDebug {
		audioLog.Println("AIL_set_sample_user_data")
	}
	if useE2EMockAudio() {
		return
	}
	s := h.get()
	if s == nil {
		return
	}
	s.d.mu.Lock()
	defer s.d.mu.Unlock()
	slot := s.liveDriverSlot()
	if slot == nil || index >= uint32(len(slot.userWords)) {
		return
	}
	if index == 0 {
		s.callbackOwner = nil
	}
	slot.userWords[index] = value
	slot.writtenWords |= 1 << index
}
