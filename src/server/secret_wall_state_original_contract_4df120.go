package server

// SecretWallPacketRuntime4DF120 follows the live player-unit list at GAME.EXE
// 004DA7C0 and 004DA7F0, then queues the packet through 004E5420.
type SecretWallPacketRuntime4DF120 struct {
	FirstUnit func() *Object
	NextUnit  func(*Object) *Object
	Send      func(int, []byte, *Object, int) int
}
