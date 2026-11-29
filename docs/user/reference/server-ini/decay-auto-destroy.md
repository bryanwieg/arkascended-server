# Decay & auto-destroy

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`AutoDestroyDecayedDinos`](#autodestroydecayeddinos) | bool = False | On: auto destroy decayed dinos |
| [`AutoDestroyOldStructuresMultiplier`](#autodestroyoldstructuresmultiplier) | float = 0 | ↑ time before auto-destroy |
| [`DisableBurrowDecayTimers`](#disableburrowdecaytimers) | bool = False | Burrow decay timers off |
| [`FastDecayUnsnappedCoreStructures`](#fastdecayunsnappedcorestructures) | bool = False | On: fast decay unsnapped core structures |
| [`OnlyAutoDestroyCoreStructures`](#onlyautodestroycorestructures) | bool = False | Only auto destroy core structures |
| [`OnlyDecayUnsnappedCoreStructures`](#onlydecayunsnappedcorestructures) | bool = False | Only decay unsnapped core structures |
| [`PreventPlannedStructureDecayReset`](#preventplannedstructuredecayreset) | bool = False | Planned structure decay reset blocked |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`CropDecaySpeedMultiplier`](#cropdecayspeedmultiplier) | float = 1 | ↑ crop decay speed |
| [`bDisableBurrowDecayTimers`](#bdisableburrowdecaytimers) (also GUS) | bool = False | Burrow decay timers off |
| [`bDisableDinoDecayClaiming`](#bdisabledinodecayclaiming) | bool = False | Dino decay claiming off |
| [`FastDecayInterval`](#fastdecayinterval) | float = 43200 | ↑ fast decay interval |

## Key details

### `AutoDestroyDecayedDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: auto destroy decayed dinos
- False: Off
- Note: When on, creatures that have decayed (claimable) are destroyed automatically.

### `AutoDestroyOldStructuresMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 0
- Confirmed: ✔
- Raising changes: ↑ time before auto-destroy
- Raised: Old structures are destroyed later
- Lowered: Destroyed sooner
- Note: Used only if > 0 (otherwise default); scales the auto-destroy period.

### `DisableBurrowDecayTimers`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Burrow decay timers off
- False: Burrow decay timers on
- Note: Jackalope burrow structures: when on, their decay timers are skipped.

### `FastDecayUnsnappedCoreStructures`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: fast decay unsnapped core structures
- False: Off
- Note: When on, unsnapped core structures decay after FastDecayInterval.

### `OnlyAutoDestroyCoreStructures`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Only auto destroy core structures
- False: Not restricted
- Note: When on, auto-destroy only targets core structures (foundations, pillars).

### `OnlyDecayUnsnappedCoreStructures`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Only decay unsnapped core structures
- False: Not restricted
- Note: When on, only unsnapped core structures (foundations, pillars) auto-decay.

### `PreventPlannedStructureDecayReset`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✗
- True: Planned structure decay reset blocked
- False: Planned structure decay reset allowed
- Note: Load not confirmed.

### `CropDecaySpeedMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ crop decay speed
- Raised: Crops rot faster
- Lowered: Crops rot slower

### `bDisableBurrowDecayTimers`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Burrow decay timers off
- False: Burrow decay timers on
- Note: Jackalope burrow structures: when on, their decay timers are skipped.

### `bDisableDinoDecayClaiming`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Dino decay claiming off
- False: Dino decay claiming on
- Note: When on, decayed creatures can't be claimed.

### `FastDecayInterval`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 43200
- Confirmed: ✔
- Raising changes: ↑ fast decay interval
- Raised: Longer
- Lowered: Shorter
- Note: Seconds; decay time becomes min(this, normal decay) for fast-decaying structures.
