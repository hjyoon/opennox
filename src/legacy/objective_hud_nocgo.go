//go:build !cgo

package legacy

var objectiveHUDDraw objectiveHUDDrawIDs

func ActivateCTFHUD_455A50(count int) int {
	return int(gameSettingsChar4161E0(startCTFHUD455A50(byte(count))))
}
