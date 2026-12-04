package client

import "testing"

func TestDrawableSetLightIntensityWithoutLegacyBlobInit(t *testing.T) {
	var dr Drawable
	dr.SetLightIntensity(75.5)
	if dr.LightIntensity != 63 || dr.LightIntensityFixed16 != 63*0x10000 || dr.LightRadius != 181 {
		t.Fatalf("light intensity = %v, fixed %d, radius %d; want 63, %d, 181",
			dr.LightIntensity, dr.LightIntensityFixed16, dr.LightRadius, 63*0x10000)
	}
}
