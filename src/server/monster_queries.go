package server

import "strings"

// This independent entry enables the facing test before the villain bonus.
// The regular monster and Pixie queries both leave it disabled.
func (s *Server) findVisibleEnemyInForwardCone_5333F0(searcher *Object) *Object {
	return s.findVisibleEnemyInCircle_533460(searcher, enemySearchRadius(), 10_000_000, true)
}

func insideEnemySearchCone(direction Dir16, dx, dy, score float64) bool {
	index := int32(int16(direction)) * 2
	mul, div := pointOnLineMulChop53_57C8A0, pointOnLineDivChop53_57C8A0
	x := mul(div(dx, score), float64(directionVectorComponent_5B6658(index)))
	y := mul(div(dy, score), float64(directionVectorComponent_5B6658(index+1)))
	return pointOnLineAddChop53_57C8A0(x, y) > 0.5
}

var monsterAggressionLabels = [...]struct {
	value float32
	label string
}{
	{0.83, "HOSTILE"},
	{0.5, "NORMAL"},
	{0.16, "PASSIVE"},
	{0, "LOBOTOMIZED"},
}

func monsterAggressionLabel_534490(value float32) string {
	for _, entry := range monsterAggressionLabels {
		if value == entry.value {
			return entry.label
		}
	}
	return monsterAggressionLabels[0].label
}

func parseMonsterAggressionLabel_5344C0(label string) float32 {
	label, _, _ = strings.Cut(label, "\x00")
	for _, entry := range monsterAggressionLabels {
		if label == entry.label {
			return entry.value
		}
	}
	return 0.5
}

var monsterTacticLabels = [...]string{"INTERRUPT", "DEFENSE", "HARASSMENT", "OFFENSE", "RETREAT"}

func monsterTacticLabel_534530(index int32) string {
	if index < 0 || index >= int32(len(monsterTacticLabels)) {
		return monsterTacticLabels[0]
	}
	return monsterTacticLabels[index]
}

func parseMonsterTacticLabel_534550(label string) int32 {
	label, _, _ = strings.Cut(label, "\x00")
	for i, name := range monsterTacticLabels {
		if label == name {
			return int32(i)
		}
	}
	return 3
}
