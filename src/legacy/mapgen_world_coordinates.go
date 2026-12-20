package legacy

type mapgenWorldPoint struct {
	x, y float32
}

const (
	mapgenWorldMinimum_583B74       = 80.5
	mapgenWorldMaximum_583B70       = 5853.5
	mapgenWorldOriginX_583B7C       = 2957
	mapgenWorldOriginY_583B78       = 2956
	mapgenWorldInverseOffset_583B84 = 5912
	mapgenWorldRotation_583B80      = float32(0.70710677)
)

func clampMapgenWorldPoint(point *mapgenWorldPoint) {
	// The first x87 comparison clamps unordered coordinates as well.
	if !(point.x > mapgenWorldMinimum_583B74) {
		point.x = 82.5
	}
	if !(point.y > mapgenWorldMinimum_583B74) {
		point.y = 81.5
	}
	if point.x >= mapgenWorldMaximum_583B70 {
		point.x = 5851.5
	}
	if point.y >= mapgenWorldMaximum_583B70 {
		point.y = 5852.5
	}
}

func mapgenFixWorldCoords_4D3D90(input, output *mapgenWorldPoint) bool {
	if input == nil || output == nil {
		return false
	}
	sum := addX87Float32Memory(loadX87Float32(input.y), input.x)
	x := mulX87Float32Memory(sum, mapgenWorldRotation_583B80)
	output.x = storeFloat32TowardZero(addX87Float32Memory(x, mapgenWorldOriginX_583B7C))
	// X is stored before the next two loads, including overlapping pairs.
	difference := subX87Float32Memory(loadX87Float32(input.y), input.x)
	y := mulX87Float32Memory(difference, mapgenWorldRotation_583B80)
	output.y = storeFloat32TowardZero(addX87Float32Memory(y, mapgenWorldOriginY_583B78))
	clampMapgenWorldPoint(output)
	return true
}

func mapgenInvertWorldCoords_4D3E30(input, output *mapgenWorldPoint) bool {
	if input == nil || output == nil {
		return false
	}
	clampMapgenWorldPoint(input)
	x := subX87Float32Memory(loadX87Float32(input.x), 1)
	x = subX87Float32Memory(x, input.y)
	output.x = storeFloat32TowardZero(mulX87Float32Memory(x, mapgenWorldRotation_583B80))
	// Read the clamped input again after writing X, as at GAME.EXE 004D3EB8.
	y := addX87Float32Memory(loadX87Float32(input.y), input.x)
	y = subX87Float32Memory(y, mapgenWorldInverseOffset_583B84)
	output.y = storeFloat32TowardZero(mulX87Float32Memory(y, mapgenWorldRotation_583B80))
	return true
}
