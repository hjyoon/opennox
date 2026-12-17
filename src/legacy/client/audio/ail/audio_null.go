//go:build server

package ail

import (
	"github.com/opennox/opennox/v1/legacy/common/alloc/handles"
)

func (dig Driver) AllocateSample() Sample {
	h := Sample(handles.New())
	return h
}

func (dig Driver) AllocateMixedSample() Sample { return dig.AllocateSample() }

func (dig Driver) FlushMixedOutput() {}

func (s Sample) Release() {
	handles.AssertValid(uintptr(s))
}

func (dig Driver) OpenStream(name string) Stream {
	h := handles.New()
	return Stream(h)
}

func (dig Driver) OpenMusicStream(name string) Stream {
	return dig.OpenStream(name)
}

func (dig Driver) OpenDialogStream(name string) Stream {
	return dig.OpenStream(name)
}

func (h Stream) Close() error {
	handles.AssertValid(uintptr(h))
	return nil
}

func RegisterTimer(f func(u uint32)) Timer {
	h := handles.NewPtr()
	return Timer(h)
}

func (h Timer) Release() {
	handles.AssertValid(uintptr(h))
}

func (h Sample) GetSource() *uint32 {
	return nil
}

func (h Sample) End() {}

func (h Sample) Init() {}

func LastError() string { return "" }

func (h Sample) LoadBuffer(num uint32, buf []byte) {}

func (h Stream) Pause(pause bool) {}

func (h Sample) RegisterEOBCallback(f func()) {}

func (h Sample) RegisterEOSCallback(f func()) {}

func (h Sample) BufferReady() int { return -1 }

func (h Sample) UserData() any { return nil }

func (h Sample) UserDataWord(index uint32) (uint32, bool) { return 0, false }

func Serve() {}

func ServiceTimers() {}

func (dig Driver) SetBlockingWorkMixLead(intervalMillis int) {}

func (h Sample) SetADPCMBlockSize(block uint32) {}

func (h Sample) SetPan(pan int) {}

func (h Sample) SetPlaybackRate(rate int) {}

func (h Sample) SetType(format int32, flags uint32) {}

func (h Sample) SetUserData(value any) {}

func (h Sample) SetUserDataWord(index, value uint32) {}

func (h Sample) SetVolume(volume int) {}

func (h Sample) OutputGains() (left, right float32) { return 0, 0 }

func (h Stream) SetPosition(offset int) {}

func (h Stream) SetVolume(volume int) {}

func (h Timer) SetFrequency(hertz uint) {}

func (h Timer) SetUserData(value uint32) uint32 { return 0 }

func Shutdown() {}

func (h Stream) Start() {}

func (h Timer) Start() {}

func Startup() int32 { return -1 }

func (h Sample) Stop() {}

func (h Sample) Resume() {}

func (h Sample) Status() int { return SampleStatusDone }

func (h Timer) Stop() {}

func (h Stream) Position() int { return -1 }

func (h Stream) Status() int { return 2 }

func (dig Driver) Close() error { return nil }

func (dig Driver) SetPlaybackPaused(paused bool) bool { return false }

func WaveOutOpen() Driver {
	return 0
}
