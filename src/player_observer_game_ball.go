package opennox

import "github.com/opennox/opennox/v1/server"

// playerObserverFindGameBall_4E6230 scans the world at PE32 offset 0xE6230.
// Each comparison reloads the cache and zero-extends the object's type index.
func playerObserverFindGameBall_4E6230(
	ensureGameBallID func(),
	gameBallID func() uint32,
	firstObject func() *server.Object,
	nextObject func(*server.Object) *server.Object,
) *server.Object {
	ensureGameBallID()
	for worldObject := firstObject(); worldObject != nil; worldObject = nextObject(worldObject) {
		ballTypeIndex := gameBallID()
		if uint32(worldObject.TypeInd) == ballTypeIndex {
			return worldObject
		}
	}
	return nil
}
