package legacy

import (
	"fmt"
	"image"
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/common/memmap"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

const (
	nearbyServerRadiusOffset_583A48 = 9720 // GAME.EXE 004A2597 tests the cursor's distance from the advertised map point.
)

func isNearbyWOLServer(point *uint32, record *Nox_gui_server_ent_t) bool {
	return point != nil && withinNearbyServerRadius_4A2560(point, record.MapX, record.MapY, memmap.Float64(0x581450, nearbyServerRadiusOffset_583A48))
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
	count := &worldWordStorage.nearbyServerCount_7139DC
	*count = 0
	for it := intrusiveListFirstSafe425890(head); it != nil; it = intrusiveListNextSafe4258A0(it) {
		record := &(*wolServerListNode)(unsafe.Pointer(it)).record
		if isNearbyWOLServer(point, record) && int(*count) < len(nearbyWOLRecords_713848) {
			nearbyWOLRecords_713848[*count] = record
			*count++
		}
	}
	if *count == 0 {
		return nearbyWOLPopup_7139D8
	}
	var callback gui.WindowFunc
	if abiCallback != nil {
		callback = gui.WrapFuncC(abiCallback)
	} else if owner != nil {
		callback = func(_ *gui.Window, ev gui.WindowEvent) gui.WindowEventResp { return owner.DispatchWindowMessage(ev) }
	}
	popup := Nox_new_window_from_file("proxlist.wnd", callback)
	nearbyWOLPopup_7139D8 = popup
	if popup == nil {
		return nil
	}
	if abiCallback != nil {
		popup.SetMessageProcC(abiCallback)
	}
	if point == nil {
		closeWOLNearby()
		return nil
	}
	xy := (*[2]uint32)(unsafe.Pointer(point))
	x, y := nearbyWOLPopupPosition_4A2830(int32(xy[0]+216), int32(xy[1]+27))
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
	gui.SetChildButtonImages_4B5700(slider, nil, nil, normal, lit, lit)
	for _, control := range [...]*gui.Window{slider, up, down} {
		control.DrawData().Window = list
	}
	data := (*gui.ScrollListBoxData)(list.WidgetData)
	data.ScrollSlider = unsafe.Pointer(slider)
	data.ScrollUpButton = unsafe.Pointer(up)
	data.ScrollDownButton = unsafe.Pointer(down)
	slider.LastChildPtr.SizeVal = image.Pt(16, 10)
	for i := range int(*count) {
		record := nearbyWOLRecords_713848[i]
		raw := unsafe.Slice((*byte)(unsafe.Pointer(record)), wolServerRecordBytes)
		var name string
		if raw[120] != 0 {
			name = alloc.GoStringS(raw[120:135])
		} else {
			name = fmt.Sprintf("%s:%d", record.Addr(), uint16(record.Port()))
		}
		text, free := alloc.CString16(fmt.Sprintf("%s   %dms", name, record.PingMilliseconds))
		list.DispatchWindowMessage(gui.AsWindowPointerEvent(16397, unsafe.Pointer(text), ^uintptr(0)))
		free()
	}
	return popup
}

func nearbyWOLPopupPosition_4A2830(x, y int32) (uint32, uint32) {
	left, top := uint32(x-100), uint32(y-20)
	if x-100+200 > 600 {
		left = 400
	}
	if y-20+200 > 451 {
		top = 251
	}
	if top < 27 {
		top = 27
	}
	if int32(left) < 216 {
		left = 216
	}
	return left, top
}

func nearbyWOLServer(index int32) *Nox_gui_server_ent_t {
	if index < 0 || index >= int32(worldWordStorage.nearbyServerCount_7139DC) || int(index) >= len(nearbyWOLRecords_713848) {
		return nil
	}
	return nearbyWOLRecords_713848[index]
}
