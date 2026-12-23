package opennox

import (
	"unsafe"

	"github.com/opennox/opennox/v1/client/gui"
	"github.com/opennox/opennox/v1/legacy"
	"github.com/opennox/opennox/v1/legacy/common/alloc"
)

func init() {
	gui.RegisterWindowPointerEvent(&WindowControlHeld{}, func(controlPtr unsafe.Pointer, mousePositionWord uintptr) gui.WindowEvent {
		return &WindowControlHeld{
			Control:             legacy.AsWindowP(controlPtr),
			PackedMousePosition: mousePositionWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowControlMouseEnter{}, func(controlPtr unsafe.Pointer, mousePositionWord uintptr) gui.WindowEvent {
		return &WindowControlMouseEnter{
			Control:             legacy.AsWindowP(controlPtr),
			PackedMousePosition: mousePositionWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowControlActivated{}, func(controlPtr unsafe.Pointer, mousePositionWord uintptr) gui.WindowEvent {
		return &WindowControlActivated{
			Control:             legacy.AsWindowP(controlPtr),
			PackedMousePosition: mousePositionWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowSliderChanged{}, func(sliderPtr unsafe.Pointer, valueWord uintptr) gui.WindowEvent {
		return &WindowSliderChanged{
			Slider: legacy.AsWindowP(sliderPtr),
			Value:  int(valueWord),
		}
	})
	gui.RegisterWindowPointerEvent(&WindowSliderCommitted{}, func(sliderPtr unsafe.Pointer, valueWord uintptr) gui.WindowEvent {
		return &WindowSliderCommitted{
			Slider: legacy.AsWindowP(sliderPtr),
			Value:  valueWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowListAddText{}, func(textPtr unsafe.Pointer, colorIndexWord uintptr) gui.WindowEvent {
		cstr := (*uint16)(textPtr)
		str := alloc.GoString16(cstr)
		return &WindowListAddText{
			Text:       str,
			ColorIndex: int(colorIndexWord),
			cstr:       cstr,
			nullText:   cstr == nil,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowListSelection{}, func(listPtr unsafe.Pointer, rowIndexWord uintptr) gui.WindowEvent {
		return &WindowListSelection{
			List:     legacy.AsWindowP(listPtr),
			RowIndex: rowIndexWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowListSecondaryClick{}, func(listPtr unsafe.Pointer, rowIndexWord uintptr) gui.WindowEvent {
		return &WindowListSecondaryClick{WindowListSelection{List: legacy.AsWindowP(listPtr), RowIndex: rowIndexWord}}
	})
	gui.RegisterWindowEvent(&WindowListGetItemText{}, func(rowIndexWord, forwardedWord uintptr) gui.WindowEvent {
		return &WindowListGetItemText{
			RowIndex: int(rowIndexWord),
			Arg2Word: forwardedWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowListSetItemText{}, func(textPtr unsafe.Pointer, rowIndexWord uintptr) gui.WindowEvent {
		cstr := (*uint16)(textPtr)
		str := alloc.GoString16(cstr)
		return &WindowListSetItemText{
			Text:     str,
			RowIndex: int(rowIndexWord),
			cstr:     cstr,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowListSetScrollUpButton{}, func(buttonPtr unsafe.Pointer, forwardedWord uintptr) gui.WindowEvent {
		return &WindowListSetScrollUpButton{
			Button:   legacy.AsWindowP(buttonPtr),
			Arg2Word: forwardedWord,
		}
	})
	gui.RegisterWindowPointerEvent(&WindowListSetScrollDownButton{}, func(buttonPtr unsafe.Pointer, forwardedWord uintptr) gui.WindowEvent {
		return &WindowListSetScrollDownButton{
			Button:   legacy.AsWindowP(buttonPtr),
			Arg2Word: forwardedWord,
		}
	})
}

func eventRespStr(r gui.WindowEventResp) string {
	switch r := r.(type) {
	case nil:
		return ""
	case *StrEventResp:
		return r.Str
	default:
		return alloc.GoString16((*uint16)(gui.EventRespPtr(r)))
	}
}

var _ gui.WindowEventResp = &StrEventResp{}

type StrEventResp struct {
	Str  string
	cstr *uint16
}

func (r *StrEventResp) EventRespC() uintptr {
	if r.cstr == nil {
		r.cstr = alloc.InternCString16(r.Str)
	}
	return uintptr(unsafe.Pointer(r.cstr))
}

var _ gui.WindowEvent = &WindowControlHeld{}

type WindowControlHeld struct {
	Control             *gui.Window
	PackedMousePosition uintptr
}

func (*WindowControlHeld) EventCode() int { return gui.EventControlHeld }
func (ev *WindowControlHeld) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.Control.C())), ev.PackedMousePosition
}

var _ gui.WindowEvent = &WindowControlMouseEnter{}

type WindowControlMouseEnter struct {
	Control             *gui.Window
	PackedMousePosition uintptr
}

func (*WindowControlMouseEnter) EventCode() int { return gui.EventControlMouseEnter }
func (ev *WindowControlMouseEnter) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.Control.C())), ev.PackedMousePosition
}

var _ gui.WindowEvent = &WindowControlActivated{}

type WindowControlActivated struct {
	Control             *gui.Window
	PackedMousePosition uintptr
}

func (*WindowControlActivated) EventCode() int { return gui.EventControlActivated }
func (ev *WindowControlActivated) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.Control.C())), ev.PackedMousePosition
}

var _ gui.WindowEvent = &WindowSliderChanged{}

type WindowSliderChanged struct {
	Slider *gui.Window
	Value  int
}

func (*WindowSliderChanged) EventCode() int { return gui.EventSliderChanged }
func (ev *WindowSliderChanged) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.Slider.C())), uintptr(ev.Value)
}

var _ gui.WindowEvent = &WindowSliderCommitted{}

type WindowSliderCommitted struct {
	Slider *gui.Window
	Value  uintptr
}

func (*WindowSliderCommitted) EventCode() int { return gui.EventSliderCommitted }
func (ev *WindowSliderCommitted) EventArgsC() (uintptr, uintptr) {
	return uintptr(unsafe.Pointer(ev.Slider.C())), ev.Value
}

var _ gui.WindowEvent = &WindowListAddText{}

type WindowListAddText struct {
	Text       string
	ColorIndex int
	cstr       *uint16
	nullText   bool // the original add message substitutes one space for a null pointer
}

func (*WindowListAddText) EventCode() int { return gui.EventListAddText }
func (ev *WindowListAddText) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.EventArg1Pointer()), uintptr(ev.ColorIndex)
}
func (ev *WindowListAddText) EventArg1Pointer() unsafe.Pointer {
	if ev.cstr == nil && !ev.nullText {
		ev.cstr = alloc.InternCString16(ev.Text)
	}
	return unsafe.Pointer(ev.cstr)
}

var _ gui.WindowEvent = &WindowListSelection{}

type WindowListSelection struct {
	List     *gui.Window
	RowIndex uintptr
}

func (*WindowListSelection) EventCode() int { return gui.EventListSelection }
func (ev *WindowListSelection) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.EventArg1Pointer()), ev.RowIndex
}
func (ev *WindowListSelection) EventArg1Pointer() unsafe.Pointer {
	return ev.List.C()
}

type WindowListSecondaryClick struct{ WindowListSelection }

func (*WindowListSecondaryClick) EventCode() int { return gui.EventListSecondaryClick }

var _ gui.WindowEvent = &WindowListGetItemText{}

type WindowListGetItemText struct {
	RowIndex int
	Arg2Word uintptr
}

func (*WindowListGetItemText) EventCode() int { return gui.EventListGetItemText }
func (ev *WindowListGetItemText) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.RowIndex), ev.Arg2Word
}

var _ gui.WindowEvent = &WindowListSetItemText{}

type WindowListSetItemText struct {
	Text     string
	RowIndex int
	cstr     *uint16
}

func (*WindowListSetItemText) EventCode() int { return gui.EventListSetItemText }
func (ev *WindowListSetItemText) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.EventArg1Pointer()), uintptr(ev.RowIndex)
}
func (ev *WindowListSetItemText) EventArg1Pointer() unsafe.Pointer {
	if ev.cstr == nil {
		ev.cstr = alloc.InternCString16(ev.Text)
	}
	return unsafe.Pointer(ev.cstr)
}

var _ gui.WindowEvent = &WindowListSetScrollUpButton{}

type WindowListSetScrollUpButton struct {
	Button   *gui.Window
	Arg2Word uintptr
}

func (*WindowListSetScrollUpButton) EventCode() int { return gui.EventListSetScrollUpButton }
func (ev *WindowListSetScrollUpButton) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.EventArg1Pointer()), ev.Arg2Word
}
func (ev *WindowListSetScrollUpButton) EventArg1Pointer() unsafe.Pointer {
	return ev.Button.C()
}

var _ gui.WindowEvent = &WindowListSetScrollDownButton{}

type WindowListSetScrollDownButton struct {
	Button   *gui.Window
	Arg2Word uintptr
}

func (*WindowListSetScrollDownButton) EventCode() int { return gui.EventListSetScrollDownButton }
func (ev *WindowListSetScrollDownButton) EventArgsC() (uintptr, uintptr) {
	return uintptr(ev.EventArg1Pointer()), ev.Arg2Word
}
func (ev *WindowListSetScrollDownButton) EventArg1Pointer() unsafe.Pointer {
	return ev.Button.C()
}
