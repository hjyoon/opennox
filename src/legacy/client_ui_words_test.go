package legacy

import (
	"testing"
	"unsafe"
)

func TestClientUIWordStateSignedABI(t *testing.T) {
	if unsafe.Sizeof(clientUIWordState{}) != 44 ||
		unsafe.Offsetof(clientUIWords.localPlayerGold_6D7C2C) != 24 ||
		unsafe.Offsetof(clientUIWords.npcDialogActive_6E6A54) != 36 {
		t.Fatal("client UI words lost their packed DWORD layout")
	}
	old := *clientUIWords
	t.Cleanup(func() { *clientUIWords = old })
	clientUIWords.localPlayerGold_6D7C2C = 0xffffffff
	clientUIWords.shopActive_6E0914, clientUIWords.shopMode_6E0918, clientUIWords.npcDialogActive_6E6A54 = 0xffffffff, 0x80000000, 0x7fffffff
	if Nox_client_gold_4674A0() != 0xffffffff || ShopWindowActive_478030() != -1 || ShopInteractionMode_479590() != -2147483648 || NPCDialogActive_47A260() != 2147483647 {
		t.Fatal("client UI readers changed the signed or unsigned ABI words")
	}
}
