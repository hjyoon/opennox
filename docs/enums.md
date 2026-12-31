# Nox enums and flags

The addresses below are virtual addresses in the [reference GAME.EXE](../toolchain/oracle/README.md).
The unit, class and monster tables list names in bit order, starting at bit zero.
Each table describes a separate field. A weapon mask identifies equipment, while
a damage type is a signed integer.

## Unit flags

[Go flags](../src/third_party/opennox-libs/object/flags.go) correspond to the
32 names at `0x00595DA0`. The notes describe selected uses in the
[world object lists](../src/object.go), [collision filter](../src/legacy/server_collision_geometry.go),
[vertical motion](../src/server/object_motion_51b810.go) and [client drawables](../src/client/drawable.go).

| Name | Value | Use |
| --- | ---: | --- |
| `BELOW` | `0x1` | Low object in the airborne collision check |
| `NO_UPDATE` | `0x2` | Excluded from the normal update path |
| `ACTIVE` | `0x4` | Active in the world |
| `ALLOW_OVERLAP` | `0x8` | Allows overlap in the collision filter |
| `SHORT` | `0x10` | Uses the same low-object check as `BELOW` |
| `DESTROYED` | `0x20` | Marked for removal |
| `NO_COLLIDE` | `0x40` | Disables collision processing |
| `MISSILE_HIT` | `0x80` | Missile hit flag |
| `EQUIPPED` | `0x100` | Equipped by a unit |
| `PARTITIONED` | `0x200` | Inserted into the [spatial index](../src/server/map.go) |
| `NO_COLLIDE_OWNER` | `0x400` | Used in owner and team collision checks |
| `OWNER_VISIBLE` | `0x800` | Owner visibility restriction |
| `EDIT_VISIBLE` | `0x1000` | Editor visibility flag |
| `NO_PUSH_CHARACTERS` | `0x2000` | Character push restriction |
| `AIRBORNE` | `0x4000` | Used in aerial movement and collision checks |
| `DEAD` | `0x8000` | Dead unit |
| `SHADOW` | `0x10000` | Registers a shadow for line-of-sight processing |
| `FALLING` | `0x20000` | Set during descent and cleared on landing |
| `IN_HOLE` | `0x40000` | Selects the fall-through-hole path, including elevator shafts |
| `RESPAWN` | `0x80000` | Registers eligible items for respawn outside Quest |
| `ON_OBJECT` | `0x100000` | Skips the ordinary fall step while supported |
| `SIGHT_DESTROY` | `0x200000` | Linked for removal when the drawable leaves the scene |
| `TRANSIENT` | `0x400000` | Temporary object with a decay time |
| `BOUNCY` | `0x800000` | Selects the bouncing fall path |
| `ENABLED` | `0x1000000` | Enabled state for interactive objects |
| `PENDING` | `0x2000000` | Waiting for insertion into the world lists |
| `TRANSLUCENT` | `0x4000000` | [Sprite alpha](../src/legacy/draw_object_native_4c4770.go) of `0x80` or half the current fade alpha for non-ghost sprites |
| `STILL` | `0x8000000` | Set when [motion processing](../src/server_update.go) leaves the unit at rest |
| `NO_AUTO_DROP` | `0x10000000` | Prevents automatic equipment drops |
| `FLICKER` | `0x20000000` | Varies [light intensity and radius](../src/client_world_light.go) |
| `SELECTED` | `0x40000000` | Marks a [selected summon](../src/legacy/client_summon_window.go) |
| `MARKED` | `0x80000000` | Used for marker list membership on the client |

## Class flags

[Go classes](../src/third_party/opennox-libs/object/class.go) correspond to the
32 names at `0x00595E24`. Multiple bits can apply. In the
[network sender](../src/server/object_update_dispatch_native_519410.go),
`IMMOBILE` takes priority over `COMPLEX`, which takes priority over `SIMPLE`.

| Name | Value | Use |
| --- | ---: | --- |
| `MISSILE` | `0x1` | Projectile |
| `MONSTER` | `0x2` | Monster or NPC |
| `PLAYER` | `0x4` | Player character |
| `OBSTACLE` | `0x8` | Movement obstacle |
| `FOOD` | `0x10` | Food, including items sought by monster AI |
| `EXIT` | `0x20` | Map exit |
| `KEY` | `0x40` | Key |
| `DOOR` | `0x80` | Door |
| `INFO_BOOK` | `0x100` | Spell book or field guide |
| `TRIGGER` | `0x200` | Interactive trigger such as a button or lever |
| `TRANSPORTER` | `0x400` | Transporter or teleport pad |
| `HOLE` | `0x800` | Hole or pit |
| `WAND` | `0x1000` | Wand |
| `FIRE` | `0x2000` | Fire object |
| `ELEVATOR` | `0x4000` | Elevator platform |
| `ELEVATOR_SHAFT` | `0x8000` | Elevator shaft |
| `DANGEROUS` | `0x10000` | Hazard for AI pathfinding |
| `MONSTERGENERATOR` | `0x20000` | Monster generator |
| `READABLE` | `0x40000` | Sign or another [readable object](../src/network_object_activation_48ea70.go) |
| `LIGHT` | `0x80000` | Light source |
| `SIMPLE` | `0x100000` | Simple object update |
| `COMPLEX` | `0x200000` | Monster, player or phantom update according to the other class bits |
| `IMMOBILE` | `0x400000` | Immobile object update |
| `VISIBLE_ENABLE` | `0x800000` | Visibility depends on `ENABLED` |
| `WEAPON` | `0x1000000` | Weapon |
| `ARMOR` | `0x2000000` | Armor |
| `NOT_STACKABLE` | `0x4000000` | Separate inventory entries |
| `TREASURE` | `0x8000000` | Scavenger Hunt treasure |
| `FLAG` | `0x10000000` | Capture the Flag objective |
| `CLIENT_PERSIST` | `0x20000000` | Persistent client object |
| `CLIENT_PREDICT` | `0x40000000` | Client prediction |
| `PICKUP` | `0x80000000` | Can be picked up |

## Weapon flags

The [equipment table](../src/server/object_weapon.go) at `0x0058F128` has 26 entries.
Each original 12-byte record stores a name pointer, a type index and a mask.
The table below is sorted by mask. `LesserFireballWand` and `DemonsBreathWand`
share `0x80000`. The spelling `OblivionWierdling` is the original identifier.

| Name | Value |
| --- | ---: |
| `Flag` | `0x1` |
| `Quiver` | `0x2` |
| `Bow` | `0x4` |
| `CrossBow` | `0x8` |
| `RoundChakram` | `0x40` |
| `FanChakram` | `0x80` |
| `Sword` | `0x100` |
| `Longsword` | `0x200` |
| `GreatSword` | `0x400` |
| `MorningStar` | `0x800` |
| `BattleAxe` | `0x1000` |
| `OgreAxe` | `0x2000` |
| `WarHammer` | `0x4000` |
| `StaffWooden` | `0x8000` |
| `SulphorousFlareWand` | `0x10000` |
| `SulphorousShowerWand` | `0x20000` |
| `ForceWand` | `0x40000` |
| `LesserFireballWand` | `0x80000` |
| `DemonsBreathWand` | `0x80000` |
| `FireStormWand` | `0x100000` |
| `InfinitePainWand` | `0x200000` |
| `DeathRayWand` | `0x400000` |
| `OblivionHalberd` | `0x800000` |
| `OblivionHeart` | `0x1000000` |
| `OblivionWierdling` | `0x2000000` |
| `OblivionOrb` | `0x4000000` |

## Damage type

The original tables at `0x005B8018` and `0x005C36A8` contain the same 18 names
with the `DAMAGE_` prefix. [Go damage types](../src/third_party/opennox-libs/object/damage.go)
use the following indices. Examples identify sources that can use each type.

| Name | Value | Use |
| --- | ---: | --- |
| `BLADE` | `0` | Bladed weapons |
| `FLAME` | `1` | Fireball or flame |
| `CRUSH` | `2` | Bear or golem |
| `IMPALE` | `3` | Halberd or wasp |
| `DRAIN` | `4` | Ghost or shade |
| `POISON` | `5` | Toxic Cloud |
| `DISPEL_UNDEAD` | `6` | Dispel Undead |
| `EXPLOSION` | `7` | Black Powder Barrel |
| `BITE` | `8` | Spiders and wolves |
| `ELECTRIC` | `9` | Electrical damage |
| `CLAW` | `10` | Ember Demon |
| `IMPACT` | `11` | Impact damage |
| `LAVA` | `12` | Lava tiles |
| `DEATH_MAGIC` | `13` | Death spell |
| `PLASMA` | `14` | Staff of Oblivion plasma |
| `MANA_BOMB` | `15` | Mana Bomb |
| `ZAP_RAY` | `16` | Death Ray |
| `AIRBORNE_ELECTRIC` | `17` | [Chain Lightning](../src/spells_dur.go) |

OpenNox also defines [`DAMAGE_TRUE` (`-1`)](original-differences.md#c106).
Scripts can apply direct HP damage through this extension.

## Monster status

The 22 names at `0x005C36F0` match the [Go status bits](../src/third_party/opennox-libs/object/subclass_monster.go).
`ON_FIRE` is bit 19 and `STAY_DEAD` is bit 20. The `unused` slot keeps the original bit positions.

| Name | Value |
| --- | ---: |
| `DESTROY_WHEN_DEAD` | `0x1` |
| `CHECK` | `0x2` |
| `CAN_BLOCK` | `0x4` |
| `CAN_DODGE` | `0x8` |
| `unused` | `0x10` |
| `CAN_CAST_SPELLS` | `0x20` |
| `HOLD_YOUR_GROUND` | `0x40` |
| `SUMMONED` | `0x80` |
| `ALERT` | `0x100` |
| `INJURED` | `0x200` |
| `CAN_SEE_FRIENDS` | `0x400` |
| `CAN_HEAL_SELF` | `0x800` |
| `CAN_HEAL_OTHERS` | `0x1000` |
| `CAN_RUN` | `0x2000` |
| `RUNNING` | `0x4000` |
| `ALWAYS_RUN` | `0x8000` |
| `NEVER_RUN` | `0x10000` |
| `BOT` | `0x20000` |
| `MORPHED` | `0x40000` |
| `ON_FIRE` | `0x80000` |
| `STAY_DEAD` | `0x100000` |
| `FRUSTRATED` | `0x200000` |
