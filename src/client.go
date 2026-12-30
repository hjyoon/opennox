package opennox

import (
	"image"
	"log/slog"
	"time"
	"unsafe"

	"github.com/opennox/libs/console"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/client"
	noxflags "github.com/opennox/opennox/v1/common/flags"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/common/ntype"
	"github.com/opennox/opennox/v1/internal/netalias"
	"github.com/opennox/opennox/v1/internal/netlist"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/client/audio/ail"
	"github.com/opennox/opennox/v1/server"
)

var (
	noxClient *Client
)

func init() {
	legacy.GetClient = func() legacy.Client {
		if noxClient == nil {
			return nil
		}
		return noxClient
	}
}

const (
	configVideoFiltering = "video.filtering"
	configVideoStretch   = "video.stretch"
)

func NewClient(log *slog.Logger, pr console.Printer, srv *Server) (*Client, error) {
	cl := client.NewClient(log, pr, srv.Server)
	c := &Client{
		Client:                      cl,
		srv:                         srv,
		r:                           NewNoxRender(cl.Render()),
		perfmon:                     *newPerfmon(),
		serverUpdateInterval_59D6E4: defaultReceivedServerFrameInterval_59D6E4,
		serverTimestamps:            legacy.NewServerTimestampHistory(),
	}
	cl.GUI.SetSpriteDrawer(c.r.DrawImageAt)
	cl.GUI.SetRenderClipSnapshot(legacy.SaveRenderClip_49F7F0, legacy.RestoreRenderClip_49F860)
	c.r.BindBackBufferCopyCounter(memmap.PtrUint32(0x973A20, backBufferCopyCounterOffset_973C10))
	c.Client.ExtClient = unsafe.Pointer(c)
	c.guiAdv.Init(c)
	c.screenshots.Init(c)
	c.mapsend.Init(c)
	c.srv.Teams.OnCreateOrRemove(legacy.RefreshServerTeamCountLabel_459CD0)
	c.ctrl = new(CtrlEventHandler)
	return c, nil
}

type worldDrawDepth[T any] struct {
	item  T
	depth int32
}

type Client struct {
	*client.Client
	srv                           *Server
	r                             *NoxRender
	ctrl                          *CtrlEventHandler
	mapsend                       clientMapDownload
	guiAdv                        guiAdvOptions
	guiFPS                        guiFPS
	screenshots                   screenshots
	mapObjectTypeCodes            ntype.MapObjectTypeCodes
	tiles                         clientTileData
	drawableDepths                []worldDrawDepth[*client.Drawable]
	wallDepths                    []worldDrawDepth[*server.Wall]
	info                          clientDrawInfo
	mouseReportPosition_69B82C    image.Point
	localHostPacketBuffer         netlist.PacketBuffer
	receivedSequences             legacy.ClientSequenceQueue
	lastMapChangeFrame_6F9838     uint32
	joinedPlayerNetCode_85319C    uint32
	joinedPlayer_853BB0           *server.Player
	connectionWord_69B828         uint32
	serverUpdateInterval_59D6E4   uint32
	serverTimestamps              legacy.ServerTimestampHistory
	networkDiagnostics            clientNetworkDiagnostics
	networkGraphs                 clientNetworkGraphs
	perfmon                       Perfmon
	connectionLiveness            clientConnectionLiveness
	objectAliases_6F8D58          [netalias.Count]netalias.Entry // GAME.EXE 00494B16 and 00494D28 resolve received aliases here.
	receivingLocalHostPackets     bool
	audioUpdateInProgress_6991F8  bool
	lastAudioUpdateTicks_699200   uint64
	lastSceneDrawTicks_69B358     uint64
	lastSceneDrawFrame_69A920     uint32
	frameTiming                   *frameTiming
	mouseInputTrace               *mouseInputTrace
	hostFramePacing               localHostFramePacing
	joinedFrameDeadline           time.Duration
	joinedDrawStarted             time.Duration
	joinedDrawDeadline            time.Time
	joinedPresentation            joinedPresentationPacing
	westwoodJoin                  westwoodClientJoin
	creditsPresentDeadline        time.Time
	pendingGameResolution         image.Point
	language                      gameLanguage
	frameCallbackActive_699144    bool // Global cleared by GAME.EXE 00430215 and 00435FE7.
	cursorTooltipOffset_6E0388    image.Point
	cursorDrawOrigin_6E0390       image.Point
	drawingCursor_973C5C          bool
	previousQualityViewX_6E0100   int32 // GAME.EXE 0047666B saves the viewport X as a DWORD.
	previousQualityViewY_6E0104   int32 // GAME.EXE 00476673 saves the viewport Y as a DWORD.
	savedHighResFloors_6E008C     int
	savedHighResFrontWalls_6E0090 int
	smokeBlastTypes               smokeBlastFXTypes
	pointSpriteTypes_6F987C       [pointSpriteFXTypeCount48EA70]int
	sphericalShieldTypes          sphericalShieldFXTypes
	sparkExplosionTypes           sparkExplosionFXTypes
	greenBoltType_6F9860          int
	ricochetSparkType_6F9870      int
	questGreenZapType_6F989C      int
	arrowTrapSmokeTypes_6F9874    [2]int32
	projectileTrailTypes          projectileTrailTypeCache
	cloudParticleTypes            cloudParticleTypes
	vortexSourceCache             vortexSourceCache
	vampirismOrbType_6F9864       int32
	durationRayTypes_712CB4       [12]int                     // GAME.EXE 0049C172 guards initialization of the constructor cache.
	durationRays_712B08           [96]clientDurationRay48EA70 // GAME.EXE 0049C389 publishes the ray in the first free slot.
	summonEffectType_6D3DE0       int

	lastAppliedServerTimestamp_6F9834 uint32 // GAME.EXE 0048EAE7 and 0048EB9E save the applied frame.
	serverTimestampQuarter_6F983C     uint32 // GAME.EXE 0048EAF8 and 0048EB6E save the upper two bits of the short timestamp.
}

func (c *Client) Cli() *client.Client {
	return c.Client
}

func (c *Client) R2() legacy.Render2 {
	return c.r
}

func (c *Client) ImportantSequenceQueue_6F8AB0() *legacy.ClientSequenceQueue {
	return &c.receivedSequences
}

func (c *Client) ServerTimestampHistory_69B608() *legacy.ServerTimestampHistory {
	return &c.serverTimestamps
}

func (c *Client) GetCtrlEvent() legacy.CtrlEventHandler {
	return c.ctrl
}

func (c *Client) Close() error {
	if c == nil || c.Client == nil {
		return nil
	}
	c.westwoodJoin.leave()
	// Surfaces must release their GL resources while the seat's context is alive.
	if c.Win != nil {
		c.Win.Close()
		c.Win = nil
	}
	return c.freeSeat()
}

func (c *Client) SetStretch(v bool) {
	if c == nil {
		return
	}
	c.Client.SetStretch(v)
	viper.Set(configVideoStretch, v)
	writeConfigLater()
}

func (c *Client) setStretchIfNotSet(v bool) {
	if !viper.IsSet(configVideoStretch) {
		c.SetStretch(v)
	}
}

func (c *Client) ToggleStretch() {
	c.SetStretch(!c.GetStretch())
}

func (c *Client) ToggleFiltering() {
	if c == nil {
		return
	}
	val := c.Client.ToggleFiltering()
	viper.Set(configVideoFiltering, val)
	writeConfigLater()
}

// pollFramePlatformInput_43E2FD collects platform events before the game tick.
// GAME.EXE PE32 file offset 0x03E2FD.
func (c *Client) pollFramePlatformInput_43E2FD() {
	if c != nil && c.Inp != nil {
		c.Inp.PollPlatformInputEvents_4453A0()
	}
}

// dispatchFrameInput_43E32A handles buffered input after a successful tick.
// The map transfer loop uses the same input steps at 004AB615.
func (c *Client) dispatchFrameInput_43E32A() {
	if c == nil || c.Inp == nil {
		return
	}
	c.Inp.ReadMouseAndKeyboardEvents_4308A5()
	c.checkClientInactivityTimeout_4308C1()
	c.updateCursor_46B740()
	c.GUI.ProcessKeys(c.Inp)
	legacy.UpdateInventoryAlternateHands()
}

// processMapDownloadInput_4AB610 drives input while map transfer owns the loop.
// GAME.EXE PE32 file offset 0x0AB610.
func (c *Client) processMapDownloadInput_4AB610() {
	c.pollFramePlatformInput_43E2FD()
	c.dispatchFrameInput_43E32A()
}

func (c *Client) setClientPlayerUnit(dr *client.Drawable) {
	*memmap.PtrPtr(0x852978, 8) = dr.C()
}

func (c *Client) ClientPlayerUnit() *client.Drawable {
	return legacy.AsDrawableP(*memmap.PtrPtr(0x852978, 8))
}

// Update dispatches client input and draws after the server accepts the frame.
func (c *Client) Update() bool {
	defer c.perfmon.startProfileClient()()
	timing := c.currentFrameTiming()
	var mark time.Time
	if !isDedicatedServer {
		c.frameCallbackActive_699144 = true
		c.dispatchFrameInput_43E32A()
		if err := c.applyPendingGameResolution(); err != nil {
			videoLog.Printf("cannot restore game resolution: %v", err)
			mainloopStopError = true
			return false
		}
		if timing != nil {
			mark = time.Now()
		}
		if !c.RunClientIdleDrawCallback_43E363() {
			if debugMainloop {
				gameLog.Println("call_nox_draw_unk1 exit")
			}
			return false
		}
		c.frameCallbackActive_699144 = false
	}
	if timing != nil {
		now := time.Now()
		if !mark.IsZero() {
			timing.draw = now.Sub(mark)
		}
		mark = now
	}
	if !c.srv.RunMainLoopCallback_43E37B() {
		if debugMainloop {
			gameLog.Println("server.Update2 exit")
		}
		return false
	}
	if timing != nil {
		now := time.Now()
		timing.clientUpdate = now.Sub(mark)
		mark = now
	}
	legacy.UpdateAudioEventService_4519C0()
	nativeAudioFX.serviceAudioEvents()
	c.updateClientAudio_4312C0()
	if timing != nil {
		timing.audio = time.Since(mark)
	}
	if !isDedicatedServer {
		legacy.DrawDeathFeed_495430()
	}
	if noxflags.HasGame(noxflags.GameHost) && menuOrHostLoopEnabled_59DC10 && !mainloopStopError {
		legacy.PublishPendingServerSettings_43E3B5(c.srv.Server, menuShellActive_69B5B0 != 0)
	}
	c.drawAndPresent()
	return true
}

// updateClientAudio_4312C0 services dialog and music at the cadence selected by GAME.EXE.
func (c *Client) updateClientAudio_4312C0() {
	ail.ServiceTimers()
	if c.audioUpdateInProgress_6991F8 {
		return
	}
	c.audioUpdateInProgress_6991F8 = true
	defer func() {
		c.audioUpdateInProgress_6991F8 = false
	}()
	ticks := platformTicks()

	if ticks-c.lastAudioUpdateTicks_699200 > 33 {
		legacy.Dialogs.UpdateDialogAudio_44D3A0()
		legacy.MusicModule.UpdatePlayback_43D440()
		c.lastAudioUpdateTicks_699200 = ticks
	}
}
