package legacy

import "github.com/opennox/opennox/v1/common/unit/ai"

const monsterSavedActionCount = 72

type monsterActionArgKind uint32

const (
	monsterActionArgPoint monsterActionArgKind = iota
	monsterActionArgObject
	monsterActionArgWaypoint
	monsterActionArgNumber
	monsterActionArgDistance
	monsterActionArgFrame
	monsterActionArgWord32
	monsterActionArgByte
)

// GAME.EXE 0052A440 and 0052BAF0 use the table at 005C5670. A point
// occupies two 32-bit words, and each argument starts at an even stack slot.
var monsterSavedActionArgs = [monsterSavedActionCount][]monsterActionArgKind{
	ai.ACTION_IDLE:                           {monsterActionArgFrame},
	ai.ACTION_WAIT:                           {monsterActionArgFrame},
	ai.ACTION_WAIT_RELATIVE:                  {monsterActionArgNumber},
	ai.ACTION_ESCORT:                         {monsterActionArgPoint, monsterActionArgObject},
	ai.ACTION_GUARD:                          {monsterActionArgPoint, monsterActionArgNumber},
	ai.ACTION_MOVE_TO:                        {monsterActionArgPoint, monsterActionArgObject},
	ai.ACTION_FAR_MOVE_TO:                    {monsterActionArgPoint, monsterActionArgObject},
	ai.ACTION_DODGE:                          {monsterActionArgPoint},
	ai.ACTION_ROAM:                           {monsterActionArgWaypoint, monsterActionArgByte},
	ai.ACTION_FIGHT:                          {monsterActionArgPoint, monsterActionArgFrame},
	ai.ACTION_MISSILE_ATTACK:                 {monsterActionArgPoint, monsterActionArgObject},
	ai.ACTION_CAST_SPELL_ON_OBJECT:           {monsterActionArgNumber, monsterActionArgObject},
	ai.ACTION_CAST_SPELL_ON_LOCATION:         {monsterActionArgNumber, monsterActionArgPoint},
	ai.ACTION_CAST_DURATION_SPELL:            {monsterActionArgNumber, monsterActionArgObject},
	ai.ACTION_BLOCK_ATTACK:                   {monsterActionArgFrame},
	ai.ACTION_FLEE:                           {monsterActionArgPoint, monsterActionArgObject},
	ai.ACTION_FACE_LOCATION:                  {monsterActionArgPoint},
	ai.ACTION_FACE_OBJECT:                    {monsterActionArgObject},
	ai.ACTION_FACE_ANGLE:                     {monsterActionArgNumber},
	ai.ACTION_SET_ANGLE:                      {monsterActionArgNumber},
	ai.ACTION_REPORT:                         {monsterActionArgNumber},
	ai.ACTION_MOVE_TO_HOME:                   {monsterActionArgPoint, monsterActionArgObject},
	ai.DEPENDENCY_TIME:                       {monsterActionArgFrame},
	ai.DEPENDENCY_ALIVE:                      {monsterActionArgObject},
	ai.DEPENDENCY_UNDER_ATTACK:               {monsterActionArgFrame},
	ai.DEPENDENCY_CAN_SEE:                    {monsterActionArgObject},
	ai.DEPENDENCY_CANNOT_SEE:                 {monsterActionArgObject},
	ai.DEPENDENCY_BLOCKED_LINE_OF_FIRE:       {monsterActionArgObject},
	ai.DEPENDENCY_OBJECT_AT_VISIBLE_LOCATION: {monsterActionArgPoint, monsterActionArgObject},
	ai.DEPENDENCY_OBJECT_FARTHER_THAN:        {monsterActionArgDistance, monsterActionArgObject},
	ai.DEPENDENCY_OBJECT_CLOSER_THAN:         {monsterActionArgDistance, monsterActionArgObject},
	ai.DEPENDENCY_LOCATION_FARTHER_THAN:      {monsterActionArgDistance, monsterActionArgPoint},
	ai.DEPENDENCY_LOCATION_CLOSER_THAN:       {monsterActionArgDistance, monsterActionArgPoint},
	ai.DEPENDENCY_NO_NEW_ENEMY:               {monsterActionArgObject},
	ai.DEPENDENCY_IS_ENCHANTED:               {monsterActionArgNumber},
	ai.DEPENDENCY_ENEMY_CLOSER_THAN:          {monsterActionArgDistance},
	ai.DEPENDENCY_ENEMY_FARTHER_THAN:         {monsterActionArgDistance},
	ai.DEPENDENCY_LOCATION_IS_SAFE:           {monsterActionArgPoint},
}
