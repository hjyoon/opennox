package legacy

import "unsafe"

func compareLegacyStringBytes(a, b unsafe.Pointer, count int) int32 {
	if count == 0 {
		return 0
	}
	for i := 0; ; i++ {
		left := *(*uint8)(unsafe.Add(a, i))
		right := *(*uint8)(unsafe.Add(b, i))
		if left != right {
			lowerLeft, lowerRight := foldLegacyStringByte(left), foldLegacyStringByte(right)
			switch {
			case lowerLeft < lowerRight:
				return -1
			case lowerLeft > lowerRight:
				return 1
			}
		}
		if left == 0 || count > 0 && i+1 == count {
			return 0
		}
	}
}
