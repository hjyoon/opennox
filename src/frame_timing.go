package opennox

import (
	"context"
	"log/slog"
	"slices"
	"time"

	noxlog "github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client/render"
	noxflags "github.com/opennox/opennox/v1/common/flags"
)

const frameTimingWindow = 150

type frameTimingStages struct {
	started                    time.Time
	serverUpdate, clientUpdate time.Duration
	draw, audio, work          time.Duration
	presentWait, requestedWait time.Duration
	presentation               render.PresentationTiming
}

type frameTimingReport struct {
	message string
	attrs   []slog.Attr
}

type frameTiming struct {
	slowInterval time.Duration
	current      frameTimingStages
	lastPresent  time.Time
	localHost    bool
	gaps         [frameTimingWindow]time.Duration
	count        int
	total        time.Duration
	slowCount    int
	dropped      int
	log          *slog.Logger
	reports      chan frameTimingReport
	done         chan struct{}
}

func newFrameTiming(logger *slog.Logger, slowInterval time.Duration) *frameTiming {
	t := &frameTiming{
		slowInterval: slowInterval,
		log:          noxlog.WithSystem(logger, "frame-timing"),
		reports:      make(chan frameTimingReport, 32),
		done:         make(chan struct{}),
	}
	go func() {
		defer close(t.done)
		for r := range t.reports {
			t.log.LogAttrs(context.Background(), slog.LevelInfo, r.message, r.attrs...)
		}
	}()
	return t
}

func (c *Client) frameTimingActive() bool {
	const playing = noxflags.GameClient | noxflags.GameSessionLoopActive
	return c.Win != nil && noxflags.GetGame().HasAll(playing) &&
		nox_client_isConnected() && gameGetPlayState() == 3 && menuShellActive_69B5B0 == 0 &&
		!noxflags.HasGame(noxflags.GamePause) && !noxflags.HasEngine(noxflags.EngineNoRendering) && !c.mapsend.Downloading()
}

func (c *Client) currentFrameTiming() *frameTimingStages {
	if t := c.frameTiming; t != nil && !t.current.started.IsZero() {
		return &t.current
	}
	return nil
}

func (t *frameTiming) record(frame uint32, localHost bool) {
	p := t.current.presentation
	if p.Finished.IsZero() {
		return
	}
	previous := t.lastPresent
	t.lastPresent = p.Finished
	if previous.IsZero() || t.localHost != localHost {
		t.summary()
		t.localHost = localHost
		return
	}
	gap := p.Finished.Sub(previous)
	t.gaps[t.count] = gap
	t.count++
	t.total += gap
	if gap > t.slowInterval {
		t.slowCount++
		s := &t.current
		t.enqueue("slow frame", slog.Uint64("frame", uint64(frame)), slog.Bool("local_host", localHost),
			slog.Duration("interval", gap), slog.Duration("between_loops", s.started.Sub(previous)),
			slog.Duration("work", s.work), slog.Duration("server_update", s.serverUpdate),
			slog.Duration("client_update", s.clientUpdate), slog.Duration("draw", s.draw),
			slog.Duration("audio", s.audio), slog.Duration("present_wait", s.presentWait),
			slog.Duration("requested_wait", s.requestedWait), slog.Duration("upload", p.Upload),
			slog.Duration("draw_commands", p.Draw), slog.Duration("swap", p.Swap))
	}
	if t.count == len(t.gaps) {
		t.summary()
	}
}

func (t *frameTiming) summary() {
	if t.count == 0 {
		return
	}
	gaps := t.gaps[:t.count]
	slices.Sort(gaps)
	p99 := gaps[(99*t.count+99)/100-1]
	if t.enqueue("frame timing summary", slog.Int("samples", t.count), slog.Bool("local_host", t.localHost),
		slog.Float64("avg_fps", float64(t.count)/t.total.Seconds()), slog.Duration("avg_interval", t.total/time.Duration(t.count)),
		slog.Duration("p99", p99), slog.Duration("max", gaps[len(gaps)-1]),
		slog.Duration("slow_threshold", t.slowInterval), slog.Int("slow_frames", t.slowCount),
		slog.Int("dropped_reports", t.dropped)) {
		t.dropped = 0
	}
	t.count, t.total, t.slowCount = 0, 0, 0
}

func (t *frameTiming) enqueue(message string, attrs ...slog.Attr) bool {
	// A slow log sink must not hold up the game loop being measured.
	select {
	case t.reports <- frameTimingReport{message: message, attrs: attrs}:
		return true
	default:
		t.dropped++
		return false
	}
}

func (t *frameTiming) reset() {
	t.summary()
	t.lastPresent = time.Time{}
	t.current = frameTimingStages{}
}

func (t *frameTiming) close() {
	t.reset()
	close(t.reports)
	<-t.done
	if t.dropped > 0 {
		t.log.Warn("frame timing reports dropped", "count", t.dropped)
	}
}
