package opennox

import (
	"slices"
	"testing"

	"github.com/opennox/opennox/v1/client/noxrender"
)

func TestStopScreenFadeDirectionOrder(t *testing.T) {
	r := new(noxrender.NoxRender)
	c := &Client{r: &NoxRender{NoxRender: r}}
	var order []int
	mark := func(i int) func() { return func() { order = append(order, i) } }
	if !r.ScheduleDecreasingAdditiveScreenFade_44DBF0(7, false, mark(0)) ||
		!r.ScheduleIncreasingAdditiveScreenFade_44DBA0(7, false, mark(1)) ||
		!r.FadeInScreen(7, false, mark(2)) || r.FadeOutScreen(7, false, mark(3)) == 0 {
		t.Fatal("could not fill four slots")
	}
	if r.ScheduleIncreasingAdditiveScreenFade_44DBA0(2, false, mark(4)) {
		t.Fatal("replaced active fade in a full queue")
	}
	c.stopScreenFadeOut_44E070()
	c.stopScreenFadeIn_44E090()
	if !slices.Equal(order, []int{3, 0, 2, 1}) {
		t.Fatalf("completion order = %v", order)
	}
}
