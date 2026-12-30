package legacy

import "image"

func spawnQuestBurstSparks_49A150(pos image.Point, typeID int32, intensity byte) {
	value := int32(intensity)
	maxSpeed := 2400*value/255 + 200
	minLifetime := 10*value/255 + 5
	for range 180*value/255 + 10 {
		d := GetClient().LoadAndLinkDrawable_45A360(int(typeID), pos)
		if d == nil {
			continue
		}
		frame := gameFrame()
		angle := byte(drawFXRandom(0, 255, 822))
		speed := uint32(drawFXRandom(1, maxSpeed, 825))
		end := frame + uint32(drawFXRandom(minLifetime, 96, 828))
		setSparkMotion_499610(d, speed, frame, end, angle)
		d.Elevation = uint16(drawFXRandom(5, 15, 834))
		d.SpriteZOffset = 0
		d.VerticalSpeed = int8(drawFXRandom(0, 8, 836))
		GetClient().Cli().Objs.LinkEvictableDrawable_45A110(d)
	}
}
