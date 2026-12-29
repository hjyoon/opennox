//go:build !server

package noxmovie

import (
	"errors"
	"image"
	"image/draw"
	"io"
	"os"
	"sync"
	"time"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/noximage"

	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"

	"github.com/opennox/vqa-decode/movies"
	"github.com/timshannon/go-openal/openal"
	"github.com/youpy/go-wav"
)

type Frame struct {
	Image *noximage.Image16
	Audio [][2]int16
}

// GAME.EXE 0055ABB8 tests the first VQHD flag before opening audio output.
const vqaAudioTrackFlag = 1

type MoviePlayer struct {
	queue        chan *Frame
	movie        *movies.VqaFile
	file         io.Closer
	seat         seat.Seat
	oldInputs    seat.InputConfig
	renderer     *render.Renderer
	audioDrv     ail.Driver
	audioSrc     ail.Sample
	audioBuffers openal.Buffers
	audioGain    float32
	stop         chan struct{}
	stopOnce     sync.Once
	closeOnce    sync.Once
	workersMu    sync.Mutex
	workers      sync.WaitGroup
}

func (player *MoviePlayer) Start() {
	player.startWorker(player.decode)
}

func (player *MoviePlayer) startWorker(f func()) bool {
	player.workersMu.Lock()
	defer player.workersMu.Unlock()
	select {
	case <-player.stop:
		return false
	default:
	}
	player.workers.Add(1)
	go func() {
		defer player.workers.Done()
		f()
	}()
	return true
}

func (player *MoviePlayer) requestStop() {
	player.workersMu.Lock()
	defer player.workersMu.Unlock()
	player.stopOnce.Do(func() { close(player.stop) })
}

func (player *MoviePlayer) decode() {
	for {
		select {
		case <-player.stop:
			return
		default:
		}
		frame, samples, err := player.movie.DecodeNextFrame()
		if err != nil {
			close(player.queue)
			return
		}
		img16 := noximage.NewImage16(frame.Rect)
		draw.Draw(img16, img16.Rect, frame, image.Pt(0, 0), draw.Src)
		select {
		case <-player.stop:
			return
		case player.queue <- &Frame{
			Image: img16,
			Audio: samples,
		}:
		}
	}
}

func NewPlayerWithHandle(file io.ReadSeekCloser, mvSeat seat.Seat, audioDrv ail.Driver) (*MoviePlayer, error) {
	return NewPlayerWithSkipInput(file, mvSeat, audioDrv, func(ev seat.InputEvent) bool {
		switch evt := ev.(type) {
		case *seat.KeyboardEvent:
			return evt.Pressed
		case *seat.MouseButtonEvent:
			return evt.Pressed
		default:
			return false
		}
	})
}

// NewPlayerWithSkipInput lets the caller select which inputs skip the movie.
// Closing the window always stops playback.
func NewPlayerWithSkipInput(file io.ReadSeekCloser, mvSeat seat.Seat, audioDrv ail.Driver, skipInput func(seat.InputEvent) bool) (*MoviePlayer, error) {
	vqa, err := movies.OpenMovieWithHandle(file)
	if err != nil {
		return nil, err
	}
	if vqa.Header.Fps == 0 {
		return nil, errors.New("movie frame rate is zero")
	}

	rend, err := render.New(mvSeat)
	if err != nil {
		return nil, err
	}
	queue := make(chan *Frame, vqa.Header.Fps*2)
	stop := make(chan struct{})

	var audioSrc ail.Sample
	if vqa.Header.VideoFlags&vqaAudioTrackFlag != 0 {
		// Consume any prior audio error before allocating the movie source.
		openal.Err()
		audioSrc = audioDrv.AllocateSample()
		if audioSrc == 0 {
			rend.Close()
			if err := openal.Err(); err != nil {
				return nil, err
			}
			return nil, errors.New("movie audio source is unavailable")
		}
	}

	oldInputs := mvSeat.ReplaceInputs(nil)

	var player = &MoviePlayer{
		queue:     queue,
		movie:     vqa,
		file:      file,
		seat:      mvSeat,
		renderer:  rend,
		audioDrv:  audioDrv,
		audioSrc:  audioSrc,
		stop:      stop,
		oldInputs: oldInputs,
		audioGain: 1,
	}

	mvSeat.OnInput(func(ev seat.InputEvent) {
		if ev == seat.WindowClosed || (skipInput != nil && skipInput(ev)) {
			player.requestStop()
		}
	})

	return player, nil
}

func NewPlayer(fname string, mvSeat seat.Seat, audioDrv ail.Driver) (plr *MoviePlayer, err error) {
	vqaFile, err := os.Open(fname)
	if err != nil {
		return nil, err
	}

	plr, err = NewPlayerWithHandle(vqaFile, mvSeat, audioDrv)
	if err != nil {
		vqaFile.Close()
	}
	return plr, err
}

func (player *MoviePlayer) Close() {
	player.closeOnce.Do(func() {
		player.requestStop()
		player.file.Close()
		// Decode may be blocked on the file; close it before joining. The audio
		// worker must finish before its source and every allocated buffer go away.
		player.workers.Wait()
		if player.audioSrc != 0 {
			player.audioSrc.Stop()
			// Detach the source before deleting its possibly queued buffers.
			player.audioSrc.Release()
			if len(player.audioBuffers) > 0 {
				player.audioBuffers.Delete()
			}
			_ = openal.Err()
		}

		player.renderer.Close()
		player.seat.ReplaceInputs(player.oldInputs)
	})
}

func convertSampleToData(samples []wav.Sample, format openal.Format) []byte {
	var output = make([]byte, len(samples)*2*2)
	for i := 0; i < len(samples); i++ {
		left := samples[i].Values[0]
		right := samples[i].Values[1]
		output[i*4] = byte(left & 0xFF)
		output[i*4+1] = byte((left >> 8) & 0xFF)
		if format == openal.FormatMono16 {
			output[i*4+2] = output[i*2]
			output[i*4+3] = output[i*2+1]
		} else {
			output[i*4+2] = byte(right & 0xFF)
			output[i*4+3] = byte((right >> 8) & 0xFF)
		}
	}
	return output
}

func (player *MoviePlayer) SetAudioGain(v float32) {
	player.audioGain = v
}

func (player *MoviePlayer) Play() {
	// Input only requests cancellation. Cleanup follows worker completion,
	// including early returns before the audio worker has started.
	defer player.Close()
	if player.audioSrc == 0 {
		player.playSilent()
		return
	}
	// Note that the frame delays are all calculated based on sound position
	audioSrc := player.audioSrc.GetSource()
	if audioSrc == nil {
		player.Close()
		return
	}
	alSrc := openal.Source(*audioSrc)
	alSrc.SetPosition(&openal.Vector{0, 0, 0})
	alSrc.SetGain(player.audioGain)

	framesChan := make(chan *Frame, player.movie.Header.Fps)

	var (
		samplesMu       sync.RWMutex
		finishedSamples = 0
		queuedSamples   = 0
	)
	select {
	case <-player.stop:
		return
	case <-time.After(time.Second / time.Duration(player.movie.Header.Fps/5)):
	}
	// This forces to wait for the audio thread to exit.
	// Not closing it properly may lead to crashes later during the game.
	var wg sync.WaitGroup
	wg.Add(1)
	defer wg.Wait()

	// Audio thread
	if !player.startWorker(func() {
		defer wg.Done()
		var freeBuffers openal.Buffers
		for {
			select {
			case <-player.stop:
				close(framesChan)
				return
			case newFrame, ok := <-player.queue:
				if processed := alSrc.BuffersProcessed(); processed > 0 {
					processedBuffers := make(openal.Buffers, processed)
					alSrc.UnqueueBuffers(processedBuffers)
					finished := 0
					for _, b := range processedBuffers {
						bits, chans := b.GetBits(), b.GetChannels()
						if bits == 0 || chans == 0 || bits > 64 {
							continue // this is a workaround for crashes in case we use buffers incorrectly (see #470)
						}
						samples := b.GetSize() / ((bits / 8) * chans)
						finished += int(samples)
					}
					samplesMu.Lock()
					finishedSamples += finished
					samplesMu.Unlock()
					freeBuffers = append(freeBuffers, processedBuffers...)
				}

				if !ok {
					// If we end up here, means the whole file is already decoded
					// we have nothing left in buffers
					// Time to finish the playback

					// Let's notify the main thread that the buffer is "done":
					close(framesChan)
					return
				}

				// Let's buffer all the received audio, and move the frames to the main thread channel
				var buffer openal.Buffer
				if len(freeBuffers) == 0 {
					buffer = openal.NewBuffer()
					player.audioBuffers = append(player.audioBuffers, buffer)
				} else {
					buffer = freeBuffers[0]
					freeBuffers = freeBuffers[1:]
				}
				sampleRate := int32(player.movie.Header.SampleRate)
				buffer.SetDataStereo16(newFrame.Audio, sampleRate)
				samplesMu.Lock()
				queuedSamples += len(newFrame.Audio)
				alSrc.QueueBuffer(buffer)
				samplesMu.Unlock()
				if alSrc.State() != openal.Playing {
					alSrc.Play()
					alSrc.SetLooping(false)
				}
				select {
				case <-player.stop:
					return
				case framesChan <- newFrame:
				}
			}
		}
	}) {
		wg.Done()
		return
	}

	var (
		currentFrame              = 0
		samplesWithCommitedFrames = 0
		sampleDuration            = time.Second / time.Duration(player.movie.Header.SampleRate)
	)

loop:
	for {
		// Process input events.
		player.seat.InputTick()

		var nextFrame *Frame
		// Run until movie player tells us to stop.
		select {
		case <-player.stop:
			break loop
		case newFrame, ok := <-framesChan:
			if !ok {
				// If we end up here, means the whole file is already displayed
				// we have nothing left in buffers
				// Let's calculate how much time left in the audio buffers
				samplesMu.Lock()
				samplesLeft := queuedSamples - finishedSamples - int(alSrc.GetOffsetSamples())
				samplesMu.Unlock()
				timeToSleepBeforeAudioEnd := time.Duration(samplesLeft) * sampleDuration

				// ...And we just sleep before the audio finishes playing
				select {
				case <-player.stop:
				case <-time.After(timeToSleepBeforeAudioEnd):
				}
				break loop
			}
			nextFrame = newFrame
		}

		// Run audio callbacks.
		ail.Serve()

		// Now let's calculate the sleep time
		// First let's get where we are at our playback
		samplesMu.Lock()
		currentPosition := time.Duration(int(alSrc.GetOffsetSamples())+finishedSamples) * sampleDuration
		samplesMu.Unlock()
		// Now let's determine when the next frame should be displayed
		// We assume it should be no later than the next audio queue up
		expectedSamplesCount := samplesWithCommitedFrames
		expectedPosition := time.Duration(expectedSamplesCount) * sampleDuration

		// Now let's determine the next wakeup call time
		if sleep := expectedPosition - currentPosition; sleep > 0 {
			select {
			case <-player.stop:
				break loop
			case <-time.After(sleep):
			}
		}

		player.renderer.CopyBuffer(nextFrame.Image)
		samplesWithCommitedFrames += len(nextFrame.Audio)
		currentFrame++
	}
}

// GAME.EXE switches to the system clock when the movie has no audio track.
func (player *MoviePlayer) playSilent() {
	frameTimer := time.NewTimer(0)
	defer frameTimer.Stop()
	inputTicker := time.NewTicker(time.Second / 60)
	defer inputTicker.Stop()

	var frames <-chan *Frame
	var start time.Time
	presented := 0
	fps := time.Duration(player.movie.Header.Fps)
	player.seat.InputTick()
	for {
		select {
		case <-player.stop:
			return
		case <-inputTicker.C:
			player.seat.InputTick()
		case <-frameTimer.C:
			frames = player.queue
		case frame, ok := <-frames:
			if !ok {
				return
			}
			select {
			case <-player.stop:
				return
			default:
			}
			if start.IsZero() {
				start = time.Now()
			}
			player.renderer.CopyBuffer(frame.Image)
			presented++
			frames = nil
			frameTimer.Reset(time.Until(start.Add(time.Duration(presented) * time.Second / fps)))
		}
	}
}
