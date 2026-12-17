//go:build !server

package ail

import "github.com/timshannon/go-openal/openal"

// PlaybackStats reports sample voices, streams and hardware buffers. A
// shared fragment with sample data counts as one buffer, regardless of voices.
// Idle periods submitted to keep the device running do not count as playback.
// Mock E2E handles never have a native driver and therefore return zero stats.
type PlaybackStats struct {
	Native                 bool
	SampleSources          int
	StreamSources          int
	PlayingSources         int
	StreamsOpened          uint64
	MusicStreamsOpened     uint64
	DialogStreamsOpened    uint64
	SampleBuffersQueued    uint64
	StreamBuffersQueued    uint64
	DialogBuffersQueued    uint64
	SampleBuffersProcessed uint64
	StreamBuffersProcessed uint64
	DialogBuffersProcessed uint64
}

func (h Driver) PlaybackStats() PlaybackStats {
	d := h.get()
	if d == nil {
		return PlaybackStats{}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	stats := d.stats
	stats.Native = true
	if m := d.mixer; m != nil {
		processed := min(int(m.output.source.BuffersProcessed()), m.used)
		for i := range processed {
			streams := &m.streams[(m.head+i)%len(m.output.hwbuf)]
			if streams.used {
				stats.StreamBuffersProcessed++
			}
			if streams.dialog {
				stats.DialogBuffersProcessed++
			}
		}
	}
	for i := range d.sampleSlots {
		s := d.sampleSlots[i].sample
		if s == nil {
			continue
		}
		stats.SampleSources++
		if playback := s.mixedPlayback; playback != nil {
			if s.IsPlaying() || playback.queued > playback.played+playback.discarded {
				stats.PlayingSources++
			}
			continue
		}
		stats.SampleBuffersProcessed += uint64(s.processedBuffers())
		if s.outputPlaying() {
			stats.PlayingSources++
		}
	}
	for i := range d.sampleSlots {
		s := d.sampleSlots[i].stream
		if s == nil {
			continue
		}
		stats.StreamSources++
		if s.mixed != nil {
			if s.status == SampleStatusPlaying && !d.outputPaused {
				stats.PlayingSources++
			}
			continue
		}
		processed := uint64(s.source.BuffersProcessed())
		stats.StreamBuffersProcessed += processed
		if s.dialog {
			stats.DialogBuffersProcessed += processed
		}
		if s.source.State() == openal.Playing {
			stats.PlayingSources++
		}
	}
	return stats
}
