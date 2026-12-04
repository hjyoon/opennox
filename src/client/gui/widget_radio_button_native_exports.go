package gui

// These entry points share the ordinary typed implementation with legacy C
// callers. Native window and draw-data pointers never pass through a DWORD.
func RadioButtonProcNative(win *Window, event WindowEvent) WindowEventResp {
	return handleRadioButtonInput_4A84E0(win, event)
}

func RadioButtonDrawNoImageNative(win *Window, draw *WindowData) int {
	return drawRadioButtonWithoutImage_4A8820(win, draw)
}

func RadioButtonDrawImageNative(win *Window, draw *WindowData) int {
	return drawRadioButtonWithImage_4A8A20(win, draw)
}
