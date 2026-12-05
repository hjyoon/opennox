package client

// MonsterDrawData is the animation record allocated by GAME.EXE 0044BB80.
type MonsterDrawData struct {
	Size uint32              // PE32 +0x00. Record size 0x304 written by 0044BB99.
	Anim [16]AnimationVector // PE32 +0x04. Index selected at 0044BC01 and 004BC231 with a 48-byte PE32 stride.
}
