package legacy

import (
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func isNearbyWOLServer(point *uint32, record *Nox_gui_server_ent_t) bool {
	return point != nil && game3NearbyDistance(point, record.Field_11_0, record.Field_11_2, memmap.Float64(0x581450, 9720))
}

func countNearbyWOLServers(point *uint32, head *intrusiveListNode425760) int32 {
	var count int32
	for it := intrusiveListFirstSafe425890(head); it != nil; it = intrusiveListNextSafe4258A0(it) {
		record := &(*wolServerListNode)(unsafe.Pointer(it)).record
		if isNearbyWOLServer(point, record) {
			count++
		}
	}
	return count
}

func showNearbyWOLServers(owner *gui.Window, point *uint32, head *intrusiveListNode425760, abiCallback unsafe.Pointer) *gui.Window {
	count := &worldWordStorage.nearby_server_count
	*count = 0
	for it := intrusiveListFirstSafe425890(head); it != nil; it = intrusiveListNextSafe4258A0(it) {
		record := &(*wolServerListNode)(unsafe.Pointer(it)).record
		if isNearbyWOLServer(point, record) && int(*count) < len(game3NearbyServers) {
			game3NearbyServers[*count] = record
			*count++
		}
	}
	if *count == 0 {
		return game3NearbyWindow
	}
	var callback gui.WindowFunc
	if abiCallback != nil {
		callback = gui.WrapFuncC(abiCallback)
	} else if owner != nil {
		callback = func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp { return owner.Func94(ev) }
	}
	popup := Nox_new_window_from_file("proxlist.wnd", callback)
	game3NearbyWindow = popup
	if popup == nil {
		return nil
	}
	if abiCallback != nil {
		popup.SetFunc94C(abiCallback)
	}
	if point == nil {
		closeWOLNearby()
		return nil
	}
	xy := (*[2]uint32)(unsafe.Pointer(point))
	x, y := game3NearbyPosition(int32(xy[0]+216), int32(xy[1]+27))
	popup.SetPos(image.Pt(int(int32(x)), int(int32(y))))
	popup.DrawData().Window = popup
	if owner != nil {
		popup.DrawData().Window = owner
	}
	slider, up, down, list := popup.ChildByID(10064), popup.ChildByID(10062), popup.ChildByID(10063), popup.ChildByID(10061)
	if slider == nil || up == nil || down == nil || list == nil || list.WidgetData == nil || slider.LastChildPtr == nil {
		closeWOLNearby()
		return nil
	}
	normal, lit := Nox_xxx_gLoadImg("UISlider").C(), Nox_xxx_gLoadImg("UISliderLit").C()
	gui.ButtonSetImage(slider, nil, nil, normal, lit, lit)
	for _, control := range [...]*gui.Window{slider, up, down} {
		control.DrawData().Window = list
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	data.ScrollSlider = unsafe.Pointer(slider)
	data.ScrollUpButton = unsafe.Pointer(up)
	data.ScrollDownButton = unsafe.Pointer(down)
	slider.LastChildPtr.SizeVal = image.Pt(16, 10)
	for i := range int(*count) {
		record := game3NearbyServers[i]
		raw := unsafe.Slice((*byte)(unsafe.Pointer(record)), wolServerRecordBytes)
		var name string
		if raw[120] != 0 {
			name = alloc.GoStringS(raw[120:135])
		} else {
			name = fmt.Sprintf("%s:%d", record.Addr(), uint16(record.Port()))
		}
		text, free := alloc.CString16(fmt.Sprintf("%s   %dms", name, record.PingVal))
		list.Func94(gui.AsWindowPointerEvent(16397, unsafe.Pointer(text), ^uintptr(0)))
		free()
	}
	return popup
}

func game3NearbyPosition(x, y int32) (uint32, uint32) {
	a, b := uint32(x-100), uint32(y-20)
	if x-100+200 > 600 {
		a = 400
	}
	if y-20+200 > 451 {
		b = 251
	}
	if b < 27 {
		b = 27
	}
	if int32(a) < 216 {
		a = 216
	}
	return a, b
}

func nearbyWOLServer(index int32) *Nox_gui_server_ent_t {
	if index < 0 || index >= int32(worldWordStorage.nearby_server_count) || int(index) >= len(game3NearbyServers) {
		return nil
	}
	return game3NearbyServers[index]
}
