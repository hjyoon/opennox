# Campaign regression replay

Use Python 3.11 or newer, a [client built from this checkout](../../../README.md#supported-platforms),
your Nox data and a `Save` directory earned through normal play. Run commands from the
repository root. Each suite's `seed_contract` describes the starting map, player, enemies,
inventory and key bindings. Choose the checkpoint before running the suite.

```sh
python3 scripts/run-campaign-e2e.py \
  --suite scripts/e2e/campaign/wizard2-north-bookcase.json \
  --binary /path/to/opennox \
  --data /path/to/Nox \
  --seed /path/to/earned/Save \
  --output /path/to/new/report-directory
```

The [runner](../../run-campaign-e2e.py) copies the save for each case. Use a new output
directory outside both the data and the seed. To select a case within a suite, add
`--case NAME`. For example, `--suite scripts/e2e/campaign/wizard2.json --case wizard2-cave-load-save`
runs the rest and save case in isolation. The other case allows poison for a combat diagnostic.
A poisoned player cannot supply a continuation save.

## Suites

Each link opens the JSON that defines the starting checkpoint, the input scenario and the
required outcomes. A row covers the specified segment. Adjacent rows can require different
saves, even on the same map. Use the [sequences](#sequences) for compatible consecutive runs.

### Wizard chapter 2, Swap and cave entry

| Suite | Starting point | What to check |
| --- | --- | --- |
| [Swap escape](wizard2-swap-escape.json) | Wiz02b, 20 HP and 78 MP, Swap on F | Exchange positions with a moving spider across the bars and save |
| [Swap recovery](wizard2-swap-escape-recovery.json) | Successful escape, both spiders alive | Reload, kill both spiders, heal to 20 HP and save with at least 1 MP |
| [Cave entry](wizard2.json) | Wiz02c before the first scene | Run rest and save, or the first Necromancer summon and damage case |
| [First scene](wizard2-progression.json) | Fresh Wiz02c entry | Defeat both summoned spiders, recover and save without poison |
| [Upper landing](wizard2-upper-landing.json) | First scene cleared, 20 HP and 57 MP | Defeat the Urchin and pursuing Bat near Bookcase 5 |
| [Northern spiders](wizard2-north-discrete.json) | Landing cleared, 18 HP and 46 MP | Defeat two spiders, recover at an obelisk and save with 78 MP |

The Swap checkpoint is `wizard2-current-world-flame-quest-port-original-SwapBook-separated-input-v1096-normal`.
Use its `runtime-data/Save`. The player starts at `(2822.5457, 2758.513)` with spell 115
on F. Both SmallAlbinoSpiders (script IDs `1000136506` and `1000138581`) must be alive.
One F press chooses a spider. The verifier compares both positions in adjacent frames,
tracking the chosen spider throughout. Missing frames, movement by just one object or a
different target fail the check. The escape scenario has no movement input after loading.

Swap tests line of sight when the spell resolves. A previous 20-frame wait let the spider
leave sight and the game refused the cast. Aiming one frame after the quickbar check
passed in about 75 seconds with full resources and a manual save.

### Wizard chapter 2, switches and equipment

| Suite | Starting point | What to check |
| --- | --- | --- |
| [Central switch](wizard2-central-east.json) | Northern spiders cleared, 20 HP and 78 MP | Activate the Bookcase 6 switch, follow the roads and defeat Urchin 2349 |
| [Bookcase 6](wizard2-bookcase6.json) | Same northern checkpoint | Follow the complete slide through waypoints 137–139 and clear the passage |
| [Crate gate](wizard2-crate-gate.json) | Central east, Urchin 2349 defeated | Leave the crate on the plate and pass the gate into the four-obelisk room |
| [Golem](wizard2-golem.json) | Four-obelisk room, 20 HP and 78 MP | Defeat FlyingGolem 2277 and recover to 78 MP |
| [Gold key](wizard2-gold-key.json) | Golem defeated, 16 HP and 78 MP | Defeat SmallSpider 1437, open the chest and use the key at the gate |
| [Fireball book](wizard2-fireball-book.json) | Gate cleared, duplicate Chain Lightning on S | Pick up the book and replace the duplicate binding with Fireball |
| [Spike switches](wizard2-spike.json) | Fireball on S | Trigger both buttons, observe the two WallLight movements and exit the hall |

### Wizard chapter 2, eastern obelisks to the upper cave

| Suite | Starting point | What to check |
| --- | --- | --- |
| [North bookcase](wizard2-north-bookcase.json) | Eastern obelisks, 20 HP and 78 MP | Defeat three enemies, observe both bookcases and cross the passage |
| [Remaining spider](wizard2-north-remaining-spider.json) | Passage crossed | Defeat AlbinoSpider 2345 |
| [Northeast](wizard2-northeast.json) | Northern room cleared | Defeat AlbinoSpiders 2346 and 2347 |
| [Flying golem](wizard2-flying-golem.json) | Northeast cleared, 20 HP and 78 MP | Defeat FlyingGolem 2348 and level up to 26 HP and 88 MP |
| [Eastern spiders](wizard2-eastern-spiders.json) | Golem defeated, 26 HP and 88 MP | Defeat Spiders 2341 and 2255 and replenish mana at the obelisks |
| [Necromancer pit](wizard2-necromancer-pit.json) | Eastern spiders cleared | Activate the Necromancer and observe the scripted NecroTemp death |
| [Book of Oblivion](wizard2-book-of-oblivion.json) | Pit scene complete | Defeat Urchin 2362, take the book and save with 26 HP and 53 MP |
| [Book recovery](wizard2-book-recovery.json) | Book acquired, 26 HP and 53 MP | Reload with the book and regenerate to 88 MP |
| [Save and load smoke test](video-book-save-load-smoke.json) | Book recovery, 26 HP and 88 MP | Check bindings and inventory, move to road 99 and save at full resources |
| [Upper Urchins](wizard2-upper-urchins.json) | Book recovery, both Urchins alive | Defeat Urchins 2363 and 2364, retain the book and save with 26 HP |
| [Upper mana recovery](wizard2-upper-mana-recovery.json) | Urchins defeated, 26 HP and 2 MP | Collect BluePotion 1940 and Meat 1939 and 1938, retain the book and save with at least 20 HP and 52 MP |

The recorded upper Urchin run ended at 2 MP. The following recovery took about 30 seconds
on arm64. It used the southern floor before road 154 because a direct approach to road 99
could trap the player among moving Trolls. The potion immediately restores 50 MP at this
checkpoint. The suite checks that no potion remains in inventory. `minimum_health` and
`minimum_mana` set lower bounds. `expected_health` and `expected_mana` require exact values.

### Wizard and Warrior chapter 3

| Suite | Starting point | What to check |
| --- | --- | --- |
| [Magic Missile cellar](wizard3-magic-missile-cellar.json) | Wiz03b lift return, 33 HP and 99 MP | Defeat Swordsman01, check Lesser Heal recovery and save with at least 40 MP |
| [Player stat audit](wizard3-player-stat-audit.json) | Cellar cleared, 33 HP and 49 MP | Compare class, level, four binary32 arrays and maxima, then save without combat |
| [War Cry cemetery](warrior3-warcry-cemetery.json) | War03b after the Mayor's reward, 49 HP and 0 MP | Return to War03c through the map exit, preserving the living shaman |
| [War Cry caster](warrior3-warcry-crypt-caster.json) | War03c cemetery, ShamanBuddy2 alive | Reach the crypt and observe the caster before War Cry, during silence and after expiry |

The Wizard combat case uses `wizard3-original-b-cellar-bandit-lift-return-v516-normal`.
It keeps the 35 aiming and key attempts through the lift cycle, with level 2 Magic Missile
(50) on A and Lesser Heal (41) on S. Swordsman01 (`1000451500`) starts alive and must
finish dead with zero HP. The route allows 3,800 frames of passive recovery.

The historical save loads with 33 HP and 99 MP. The original level 3 Wizard calculation
with PC53/ToZero produced maxima of 32 HP and 98 MP. An unhurt player can retain 33 HP,
while Lesser Heal after an injury restores 32 HP. The separate 28-step stat audit took
about 54 seconds on the recorded run. Use the combat-cleared save so the player can stand
still safely during observation.

The Warrior case follows ShamanBuddy2 (`1000347545`) across three observations.
The S input must produce power 5 and a 120-frame effect, with the native buff bit and
observed casting state in agreement. The [War03d asset diagnostic](warrior3-stock-war03d-asset-diagnostic.yaml)
uses an explicit map switch. Run it separately through the [GUI test driver](../../../README.md#local-gui-regression-tests).
It cannot supply a campaign continuation.

## Sequences

Use `--sequence` to validate the stages and pass the exact save from each successful
stage to the next. For example, start at the eastern obelisks and run four stages.

```sh
python3 scripts/run-campaign-e2e.py \
  --sequence scripts/e2e/campaign/sequences/wizard2-cave-east.json \
  --binary /path/to/opennox \
  --data /path/to/Nox \
  --seed /path/to/earned/Save \
  --output /path/to/new/sequence-report-directory
```

| Sequence | Stages | First checkpoint and final objective |
| --- | ---: | --- |
| [Swap and recovery](wizard2-swap-escape-and-recovery.sequence.json) | 2 | Barred room through the return fight with both spiders |
| [Eastern cave](sequences/wizard2-cave-east.json) | 4 | Eastern obelisks through FlyingGolem 2348 |
| [Northern cave to the book](sequences/wizard2-cave-north-to-book.json) | 8 | Same obelisks through the pit, book pickup and mana recovery |
| [Upper cave](sequences/wizard2-upper-cave.json) | 2 | Book recovery through both Urchins and the potion and food pickups |
| [War Cry](sequences/warrior3-warcry.json) | 2 | Mayor's reward through the crypt and silence expiry |

The runner stops at the first failure, including an unmet objective with a healthy player.
A passing sequence report includes `final_seed` and the file hashes in `final_seed_manifest`. The eight northern
cave stages passed individually. A claim about their consecutive replay requires a
successful sequence report.

## Reports and retries

- Each run retains the executable, inputs, logs, screenshots, read-only observations and
  runtime saves. The runner checks the source save, game data and configuration for changes.
  `failed_checks` includes unmet objectives, resource values and missing enemy IDs.
- To retry a single stage, use `--suite` with that stage's source save from `stages.jsonl`.
  Route edits can reuse the executable.
- To resume a sequence, add `--resume-from /path/to/previous-sequence-report` to the original
  command and supply a fresh `--output` outside the previous report. Keep the original
  `--seed`, executable, data and configuration. The runner verifies completed stages,
  including hashes for the full suite JSON, scenario, saves and observations. Editing even
  the description of a passed suite changes its hash. Only change stages still to run.
- An interrupted run can reuse complete passing entries from `stages.jsonl`. The new report
  counts `reused_stages` and `executed_stages` and sets `fresh_replay` to `false` when
  reusing results. Omit `--resume-from` for a fresh run after rebuilding.

## Input and outcome checks

The [campaign workflow](../../../.github/workflows/campaign-e2e-inputs.yml) validates the
published inputs and the outcome verifier. To run those checks locally, use the following
command. Gameplay replay additionally requires the executable, game data and save.

```sh
python3 -B -m unittest discover -s scripts/tests -p 'test_campaign*.py'
```

`pickup-named-object-input` selects a named drawable. `pickup-map-object-input` uses an
object's `extent` and `item` type. Both wait for the Pickup cursor on that exact object
before pressing and releasing the mouse button. For `required_map_pickups` the verifier
requires the item to be present initially, a matching pickup input on the expected map
and its removal from a final live scene. Missing food or a different target fails the
case even if the player reaches the required health and mana.
