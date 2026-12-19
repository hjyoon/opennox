package legacy

const defaultXferCurrentVersion4F49A0 = uint16(60)

// defaultXfer4F49A0 transfers the common record and inventory without a payload.
func defaultXfer4F49A0[O any](object O, deps mapObjectTransferDeps[O]) int32 {
	savedStateFrame := deps.loadStateFrame(object)
	version, ok := deps.transferObject(object, defaultXferCurrentVersion4F49A0)
	if !ok {
		return 0
	}
	return deps.finish(object, version, savedStateFrame)
}
