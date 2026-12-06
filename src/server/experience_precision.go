package server

import "github.com/opennox/opennox/v1/internal/legacycrt"

func experienceAdd53TowardZero(a, b float64) float64 {
	return legacycrt.Add53TowardZero(a, b)
}

func experienceMul53TowardZero(a, b float64) float64 {
	return legacycrt.Mul53TowardZero(a, b)
}

func experienceSpill32TowardZero(value float64) float32 {
	return legacycrt.Float32TowardZero(value)
}
