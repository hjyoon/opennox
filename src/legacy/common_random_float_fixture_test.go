package legacy

import (
	"math"
	"math/big"
	"testing"

	"github.com/opennox/libs/prand"

	"github.com/opennox/opennox/v1/server"
)

type commonRandomFloatLegacyServer416030 struct {
	Server
	world *server.Server
}

func (s *commonRandomFloatLegacyServer416030) S() *server.Server { return s.world }

func commonRandomFloatFixture416030(t *testing.T, index int) (*server.Server, *int) {
	t.Helper()
	s := new(server.Server)
	s.Rand.Logic, s.Rand.Other = prand.New(index), prand.New(93)
	previous := GetServer
	lookups := 0
	GetServer = func() Server {
		lookups++
		return &commonRandomFloatLegacyServer416030{world: s}
	}
	t.Cleanup(func() { GetServer = previous })
	return s, &lookups
}

// Independent x87 instruction-order reference: binary32 operands and scale,
// 53-bit ToZero intermediate registers, and no binary32 return-value spill.
func commonRandomFloatReferenceOp416030(a, b float64, operation byte) float64 {
	x := new(big.Float).SetPrec(53).SetMode(big.ToZero).SetFloat64(a)
	y := new(big.Float).SetPrec(53).SetMode(big.ToZero).SetFloat64(b)
	switch operation {
	case '-':
		x.Sub(x, y)
	case '*':
		x.Mul(x, y)
	default:
		x.Add(x, y)
	}
	result, _ := x.Float64()
	return result
}

func commonRandomFloatReference416030(min, max float32, word int) float64 {
	delta := commonRandomFloatReferenceOp416030(float64(max), float64(min), '-')
	scaled := commonRandomFloatReferenceOp416030(float64(word), float64(math.Float32frombits(0x38000100)), '*')
	return commonRandomFloatReferenceOp416030(commonRandomFloatReferenceOp416030(delta, scaled, '*'), float64(min), '+')
}
