package opennox

import (
	"context"
	"image"
	"math"
	"strconv"

	"github.com/opennox/libs/client/seat"
	"github.com/opennox/libs/console"
	"github.com/opennox/libs/log"
	"github.com/spf13/viper"

	"github.com/opennox/opennox/v1/legacy"
)

const (
	noxDefaultWidth  = seat.DefaultWidth
	noxDefaultHeight = seat.DefaultHeight
	noxDefaultDepth  = seat.DefaultDepth
)

const (
	gammaMin = 0.1
	gammaDef = 1.0
	gammaMax = 3.0
	gammaInc = 0.1
)

var (
	videoLog         = log.New("video")
	noxVideoModeMenu = image.Point{
		X: noxDefaultWidth,
		Y: noxDefaultHeight,
	}
	noxVideoMax   = defaultVideoMaxSize()
	noxVideoModes = []image.Point{
		{640, 480},
		{800, 600},
		{1024, 768},
		{1280, 720},
		{1920, 1080},
		{2560, 1440},
		{3840, 2160},
	}
	noxVideoGamma = float32(gammaDef)

	viewportCutPercent_5AB770 int32 = 100
)

func init() {
	noxConsole.Register(&console.Command{
		Token:  "gamma",
		HelpID: "gammahelp",
		Flags:  console.ClientServer,
		Func: func(ctx context.Context, c *console.Console, tokens []string) bool {
			if len(tokens) == 0 {
				c.Printf(console.ColorLightYellow, "gamma = %d", getGammaSlider())
				return true
			} else if len(tokens) > 1 {
				return false
			}
			s := tokens[0]
			if len(s) == 0 {
				return false
			}
			add := 0
			if s[0] == '+' {
				add = +1
				s = s[1:]
			} else if s[0] == '-' {
				add = -1
				s = s[1:]
			}
			v, err := strconv.Atoi(s)
			if err != nil {
				return false
			}
			gamma := v
			if add != 0 {
				gamma = getGammaSlider() + add*gamma
			}
			setGammaSlider(gamma)
			return true
		},
	})
}

func videoModeID() int {
	mode := noxClient.configuredGameResolution()
	for i, res := range noxVideoModes {
		if mode == res {
			return i
		}
	}
	for i, res := range noxVideoModes {
		if mode.X == res.X {
			return i
		}
	}
	for i, res := range noxVideoModes {
		if mode.Y == res.Y {
			return i
		}
	}
	area := mode.X * mode.Y
	min := 0
	ind := -1
	for i, res := range noxVideoModes {
		area2 := res.X * res.Y
		if ind == -1 || abs(area-area2) < min {
			ind = i
			min = abs(area - area2)
		}
	}
	return ind
}

func findDisplayModeByID_43BE80(code byte) (image.Point, bool) {
	if int(code) >= len(noxVideoModes) {
		return image.Point{}, false
	}
	return noxVideoModes[code], true
}

func videoGetMenuMode() image.Point {
	return noxVideoModeMenu
}

func videoSetMenuMode(mode image.Point) {
	noxVideoModeMenu = mode
}

func defaultVideoMaxSize() image.Point {
	return image.Pt(noxMaxWidth, noxMaxHeight)
}

func videoSetMaxSize(sz image.Point) {
	noxVideoMax = sz
}

func videoGetMaxSize() image.Point {
	return noxVideoMax
}

func setClampedVideoCanvasSize(mode image.Point) {
	max := videoGetMaxSize()
	if mode.X > max.X {
		mode.X = max.X
	}
	if mode.Y > max.Y {
		mode.Y = max.Y
	}
	setVideoCanvasSize(mode)
}

// setViewportCutPercent_4766A0 stores the configured cut at PE32 005AB770.
// Direct in-game resizing also accepts 40–64 percent.
func setViewportCutPercent_4766A0(percent int) {
	viewportCutPercent_5AB770 = min(100, max(65, int32(percent)))
}

func viewportCutPercent_4766D0() int {
	return int(viewportCutPercent_5AB770)
}

func resizeGameplayViewport_476700(percent, relativeStep int) {
	noxClient.resizeGameplayViewport_476700(percent, relativeStep)
}

func (c *Client) resizeGameplayViewport_476700(percent, relativeStep int) {
	view := c.Viewport()
	cut, screen := gameplayViewportCutLayout_476700(noxPixBuffer.img.Size(),
		int32(view.Screen.Min.X), int32(view.Size.X), int32(percent), int32(relativeStep))
	viewportCutPercent_5AB770 = cut
	view.Screen = screen
	view.Size = image.Pt(int(int32(screen.Dx())+1), int(int32(screen.Dy())+1))
	legacy.SetFloorBufferDirty_6F7A78(1)
	c.GUI.ViewportMarginsDirty_973F78 = 1
}

// gameplayViewportCutLayout_476700 uses the original signed DWORD math. It
// aligns the horizontal edges before clamping the inclusive right and bottom edges.
func gameplayViewportCutLayout_476700(backbuffer image.Point, currentLeft, currentWidth, percent, relativeStep int32) (int32, image.Rectangle) {
	width, height := int32(backbuffer.X), int32(backbuffer.Y)
	if relativeStep != 0 {
		currentPercent := 100 * (width - 2*currentLeft) / width
		for {
			percent = currentPercent + relativeStep
			widthChange := percent*width/100 - currentWidth
			if widthChange < 0 {
				widthChange = -widthChange
			}
			if widthChange >= 4 {
				break
			}
			if relativeStep < 0 {
				relativeStep--
			} else {
				relativeStep++
			}
		}
	}
	percent = min(100, max(40, percent))
	left := (width - percent*width/100) / 2 &^ 3
	top := (height - percent*height/100) / 2
	right := min((width-left+2)&^3, width-1)
	bottom := min(height-top-1, height-1)
	return percent, image.Rectangle{Min: image.Pt(int(left), int(top)), Max: image.Pt(int(right), int(bottom))}
}

func getGammaSlider() int {
	return int(math.Round(float64(100 * (getGamma() - gammaMin) / (gammaMax - gammaMin))))
}

func setGammaSlider(v int) {
	fv := float32(v) / 100
	setGamma(gammaMin + (gammaMax-gammaMin)*fv)
}

func setGammaSliderOpts(v int) {
	setGammaSlider(v)
	viper.Set(configVideoGamma, getGamma())
	writeConfigLater()
}

func updateGamma(value int) {
	var dv float32
	if value > 0 {
		dv = +gammaInc
	} else if value < 0 {
		dv = -gammaInc
	}
	setGamma(getGamma() + dv)
}

func getGamma() float32 {
	return noxVideoGamma
}

func setGamma(v float32) {
	if v < gammaMin {
		v = gammaMin
	} else if v > gammaMax {
		v = gammaMax
	}
	if noxVideoGamma == v {
		return
	}
	videoLog.Printf("gamma: %v", v)
	noxVideoGamma = v
	noxClient.SetScreenGamma(v)
}
