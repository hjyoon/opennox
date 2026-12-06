package legacy

func setBookPageMode(mode uint32) uint32 {
	clientBookStateStorage.pageMode = mode
	clientBookStateStorage.guideMode = mode
	return mode
}

func setBookPageAnimation(ref *ImageRef, guide bool) {
	if animation := ref.Animation(); animation != nil {
		animation.OnEnd = bookAnimationCallbackIDs[bool2int(guide)]
	}
}

func CallImageRefAnimationEnd(ref *ImageRef) {
	animation := ref.Animation()
	if animation == nil {
		return
	}
	callback := animation.OnEnd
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
