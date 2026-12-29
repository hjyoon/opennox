package client

import (
	"image"
	"log/slog"
	"sync/atomic"
	"unsafe"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/console"
	noxlog "github.com/opennox/libs/log"
	"github.com/opennox/libs/strman"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/client/input"
	"github.com/opennox/opennox/v1/client/noxrender"
	"github.com/opennox/opennox/v1/client/render"
	"github.com/opennox/opennox/v1/common/gsync"
	"github.com/opennox/opennox/v1/internal/netstr"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
	"github.com/opennox/opennox/v1/server"
)

var (
	clientLast uintptr // atomic
	clients    gsync.Map[uintptr, *Client]
)

func getClient(h uintptr) *Client {
	s, _ := clients.Load(h)
	return s
}

func NewClient(log *slog.Logger, pr console.Printer, s *server.Server) *Client {
	return newClient(log, pr, s, false)
}

// NewClientHigh selects high foreign viewport and GUI storage for native
// pointer fixtures. Ordinary NewClient and other clients retain their policy.
func NewClientHigh(log *slog.Logger, pr console.Printer, s *server.Server) *Client {
	return newClient(log, pr, s, true)
}

func newClient(log *slog.Logger, pr console.Printer, s *server.Server, highAddresses bool) *Client {
	if log == nil {
		log = noxlog.New("client").Logger
	} else {
		log = noxlog.WithSystem(log, "client")
	}
	c := &Client{
		Log:     log,
		Printer: pr, Server: s,
		r:          noxrender.NewRender(log, s),
		Cursor:     gui.CursorSelect,
		CursorPrev: gui.Cursor17,
	}
	c.handle = atomic.AddUintptr(&clientLast, 1)
	clients.Store(c.handle, c)

	s.Types.ClientTypeByID = c.Things.IndByID
	s.ClientConn = func() *netstr.Client {
		return c.Conn
	}
	s.OnXferExt(c.handleCBORXfer)
	c.Things.highAddresses = highAddresses
	c.Things.init(s.Strings())
	c.Objs.init(c)
	if highAddresses {
		c.GUI = gui.NewHigh(c.r)
		c.vp, _ = alloc.NewHigh(noxrender.Viewport{})
	} else {
		c.GUI = gui.New(c.r)
		c.vp, _ = alloc.New(noxrender.Viewport{})
	}
	return c
}

type Client struct {
	Log *slog.Logger
	console.Printer
	handle     uintptr
	ExtClient  unsafe.Pointer // populated by the caller of New
	Server     *server.Server
	Things     clientObjTypes
	Objs       clientDrawables
	Sight      clientSight
	r          *noxrender.NoxRender
	Seat       seat.Seat
	Inp        *input.Handler
	Win        *render.Renderer
	GUI        *gui.GUI
	vp         *noxrender.Viewport
	DrawFunc   func() bool // GAME.EXE client idle draw callback at 0069BAA0.
	Cursor     gui.Cursor
	CursorPrev gui.Cursor
	state      gui.State

	previousCameraCenter_69A6F8 [2]int32 // GAME.EXE 00435632 and 00435640 store the previous center.

	draggedItem_6E0378        *Drawable // GAME.EXE stores the drawable pointer at 00477694.
	draggedSpellID_6E037C     uint32    // GAME.EXE stores the spell or ability ID at 00477648.
	draggedSpellSource_6E0380 int32     // GAME.EXE stores the drag source DWORD at 0047764D.

	Conn *netstr.Client

	MinimapPolygonIndex_6E000C int32

	DrawableQueue     []*Drawable // GAME.EXE world queue pointer 006E00A4 and count 006E00A8.
	PreWallDrawables  []*Drawable // GAME.EXE pointer 006E00AC and count 006E00B0.
	PreFloorDrawables []*Drawable // GAME.EXE pointer 006E00B4 and count 006E00B8.
	OverlayDrawables  []*Drawable // GAME.EXE pointer 006E00BC and count 006E00C0.

	BackWalls        []*server.Wall
	FrontWalls       []*server.Wall
	DepthSortedWalls []*server.Wall

	Debug struct {
		DrawCnt       int
		ShowSight     bool
		showSightData [][]image.Point
	}
}

func (c *Client) Close() {
	clients.Delete(c.handle)
}

func (c *Client) Render() *noxrender.NoxRender {
	return c.r
}

func (c *Client) GameAddStateCode(code gui.StateID) {
	if !c.state.Push(code) {
		return
	}
	c.Log.Info("new state", "cur", code)
}

func (c *Client) GameGetStateCode() gui.StateID {
	return c.state.Current()
}

func (c *Client) GamePopState() {
	c.state.Pop()
	c.Log.Info("pop state", "cur", c.state.Current())
}

func (c *Client) GamePopStateUntil(code gui.StateID) bool {
	return c.state.PopUntil(code)
}

func (c *Client) GameStateSwitch() bool {
	return c.state.Switch()
}

func (c *Client) SetScreenSize(sz image.Point) {
	if c == nil || c.Seat == nil {
		return
	}
	c.Seat.ResizeScreen(sz)
}

func (c *Client) SetScreenGamma(v float32) {
	if c == nil || c.Seat == nil {
		return
	}
	c.Seat.SetGamma(v)
}

func (c *Client) UpdateFullScreen(mode int) {
	if c == nil || c.Win == nil {
		return
	}
	c.Win.SetWindowMode(mode)
}

func (c *Client) SetStretch(v bool) {
	if c == nil || c.Win == nil {
		return
	}
	c.Win.SetStretched(v)
}

func (c *Client) GetStretch() bool {
	if c == nil || c.Win == nil {
		return false
	}
	return c.Win.GetStretched()
}

func (c *Client) ToggleStretch() {
	c.SetStretch(!c.GetStretch())
}

func (c *Client) GetFiltering() bool {
	if c == nil || c.Win == nil {
		return false
	}
	return c.Win.GetFiltering()
}

func (c *Client) ToggleFiltering() bool {
	if c == nil || c.Win == nil {
		return false
	}
	val := !c.Win.GetFiltering()
	c.Win.SetFiltering(val)
	return val
}

func (c *Client) GetWindowMode() int {
	if c == nil || c.Win == nil {
		return 0
	}
	return c.Win.WindowMode()
}

func (c *Client) ResetInput() {
	if c == nil || c.Inp == nil {
		return
	}
	c.Inp.Reset()
}

func (c *Client) GetInputSeq() uint {
	if c == nil || c.Inp == nil {
		return 1
	}
	return c.Inp.CurrentSeq()
}

func (c *Client) GetTextEditBuf() string {
	if c == nil || c.Inp == nil {
		return ""
	}
	return c.Inp.GetTextEditBuf()
}

func (c *Client) SetTextInput(enable bool) {
	if c == nil || c.Inp == nil {
		return
	}
	c.Inp.SetTextInput(enable)
}

func (c *Client) GetSensitivity() float32 {
	if c == nil || c.Inp == nil {
		return 1
	}
	return c.Inp.GetSensitivity()
}

func (c *Client) SetSensitivity(v float32) {
	if c == nil || c.Inp == nil {
		return
	}
	c.Inp.SetSensitivity(v)
}

func (c *Client) GetMousePos() image.Point {
	if c == nil || c.Inp == nil {
		return image.Point{}
	}
	return c.Inp.GetMousePos()
}

func (c *Client) ChangeMousePos(pos image.Point, abs bool) {
	if c == nil || c.Inp == nil {
		return
	}
	c.Inp.ChangeMousePos(pos, abs)
}

func (c *Client) SetMouseBounds(rect image.Rectangle) {
	if c == nil || c.Inp == nil {
		return
	}
	c.Inp.SetMouseBounds(rect)
}

func (c *Client) SetClientIdleDrawCallback_43DE20(callback func() bool) {
	c.DrawFunc = callback
}

func (c *Client) SetDrawFunc(callback func() bool) {
	c.SetClientIdleDrawCallback_43DE20(callback)
}

// RunClientIdleDrawCallback_43E363 uses the successful idle result when the
// callback is unset, matching the original no-op at 0043DE10.
func (c *Client) RunClientIdleDrawCallback_43E363() bool {
	return c.DrawFunc == nil || c.DrawFunc()
}

func (c *Client) Strings() *strman.StringManager {
	return c.Server.Strings()
}

func (c *Client) Viewport() *noxrender.Viewport {
	return c.vp
}

func (c *Client) PreviousCameraCenter_69A6F8() [2]int32 {
	return c.previousCameraCenter_69A6F8
}

func (c *Client) UpdateCameraCenter_435600(centerX, centerY int) {
	vp := c.vp
	c.previousCameraCenter_69A6F8 = [2]int32{int32(vp.World.Max.X), int32(vp.World.Max.Y)}
	// GAME.EXE 00435624–0043565A uses signed DWORDs for the center and origin.
	worldCenterX := int32(centerX)
	worldCenterY := int32(centerY) + int32(vp.CameraShakeY)
	halfWidth := int32(vp.Size.X) / 2
	halfHeight := int32(vp.Size.Y) / 2
	vp.World.Min = image.Pt(int(worldCenterX-halfWidth), int(worldCenterY-halfHeight))
	vp.World.Max = image.Pt(int(worldCenterX), int(worldCenterY))
}

func (c *Client) Nox_client_setCursorType(v gui.Cursor) {
	c.Cursor = v
}

func (c *Client) Nox_client_getCursorType() gui.Cursor {
	return c.Cursor
}
