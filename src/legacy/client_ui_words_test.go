package legacy

import (
	"testing"
	"unsafe"
)

func TestClientUIWordStateSignedABI(t *testing.T) {
	if unsafe.Sizeof(clientUIWordState{}) != 44 ||
		unsafe.Offsetof(clientUIWords.player_gold) != 24 ||
		unsafe.Offsetof(clientUIWords.dialog_active) != 36 {
		t.Fatal("client UI words lost their packed DWORD layout")
	}
	old := *clientUIWords
	t.Cleanup(func() { *clientUIWords = old })
	clientUIWords.player_gold = 0xffffffff
	clientUIWords.shop_active, clientUIWords.shop_mode, clientUIWords.dialog_active = 0xffffffff, 0x80000000, 0x7fffffff
	if Nox_client_gold_4674A0() != 0xffffffff || Sub_478030() != -1 || Sub_479590() != -2147483648 || NPCDialogActive_47A260() != 2147483647 {
		t.Fatal("client UI readers changed the signed or unsigned ABI words")
	}
}
