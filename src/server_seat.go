//go:build server

package opennox

import (
	"errors"
	"image"

	"github.com/opennox/libs/log"

	"github.com/opennox/opennox/v1/client"
	"github.com/opennox/opennox/v1/common/ntype"
)

func (c *Client) initSeat(sz image.Point) error {
	return nil
}

func errorMessage(format string, args ...any) {
	log.Printf(format, args...)
}

func (c *Client) DrawGeneral(bool) error {
	return nil
}

func (c *Client) freeSeat() error {
	return nil
}

func (c *Client) gameResetVideoMode(inMenu, force bool) error {
	return nil
}

func (c *Client) clientDraw() bool { return true }

func (c *Client) drawAndPresent() {}

func (c *Client) beginClientMapDownload_4AB5E0() (bool, error) {
	return false, errors.New("client map downloads are unavailable in the dedicated server")
}

func (c *Client) pollMapDownload_4AB609(firstFrame bool) (bool, error) {
	return true, nil
}

func (c *Client) resetRenderer(sz image.Point, _ bool) error {
	return nil
}

func (c *Client) copyPixBuffer() {
}

func (c *Client) initializeClientPresentation_43C060() bool {
	return true
}

func (c *Client) ClipWallSegment(segmentStart, segmentEnd image.Point, leftClipX, rightClipX int) (int, int, bool) {
	panic("unreachable")
}

func (c *Client) ClipWallSegmentToSight_4C42A0(segmentStart, segmentEnd image.Point, leftClipX, rightClipX *int) int32 {
	panic("unreachable")
}

func (c *Client) SightScanlineIntersects_4C5630(leftX, rightX, screenRow int) int {
	panic("unreachable")
}

func (c *Client) Nox_drawable_find(pt image.Point, r int) *client.Drawable {
	panic("unreachable")
}

func (c *Client) DrawableInSight_4984B0(dr *client.Drawable) bool {
	panic("unreachable")
}

func (c *Client) FindSightCrossings_498C20(segmentStart, segmentEnd *ntype.Point32, enabled int32) int32 {
	panic("unreachable")
}

func (c *Client) SightCrossingAt_499290(crossingIndex int) ntype.Point32 {
	panic("unreachable")
}

func (c *Client) SightContainsPoint_4992B0(screenX, screenY int) int {
	panic("unreachable")
}

func playMovieFile(name string) {}
