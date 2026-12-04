package legacy

func setBookPageMode(mode uint32) uint32 {
	clientBookStateStorage.pageMode = mode
	clientBookStateStorage.guideMode = mode
	return mode
}

func setBookPageAnimation(ref *ImageRef, guide bool) {
	if ref != nil && ref.IndexOrAnimation != nil {
		ref.Animation().OnEnd = bookAnimationCallbackIDs[bool2int(guide)]
	}
}

func CallImageRefAnimationEnd(ref *ImageRef) {
	callback := ref.Animation().OnEnd
	switch callback {
	case nil:
	case bookAnimationCallbackIDs[0]:
		setBookPageMode(0)
	case bookAnimationCallbackIDs[1]:
		setBookPageMode(1)
	default:
		callForeignImageAnimationEnd(callback, ref)
	}
}
