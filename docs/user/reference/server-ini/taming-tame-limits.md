# Taming & tame limits

Applies to server version 98.9 (Steam build 26749470). How to read this page: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bCheckSoftTameLimitOnTick`](#bchecksofttamelimitontick) | bool = False | On: check soft tame limit on tick |
| [`CheckSoftTameLimitOnTick`](#checksofttamelimitontick) | bool = False | On: check soft tame limit on tick |
| [`DestroyTamesOverTheSoftTameLimit`](#destroytamesoverthesofttamelimit) | bool = False | On: destroy tames over the soft tame limit |
| [`bEnableServerDestroyTamesAboveSoftTameLimit`](#benableserverdestroytamesabovesofttamelimit) | bool = False | Server destroy tames above soft tame limit on |
| [`ForceExploitedTameDeletion`](#forceexploitedtamedeletion) | bool = False | Exploited tame deletion forced |
| [`MaxPersonalTamedDinos`](#maxpersonaltameddinos) | int = 250 | ↑ personal tame cap |
| [`MaxTamedDinos`](#maxtameddinos) | float = 5000 | ↑ server tame cap |
| [`MaxTamedDinos_SoftTameLimit`](#maxtameddinos_softtamelimit) | int = 5000 | ↑ max tamed dinos soft tame limit |
| [`MaxTamedDinos_SoftTameLimit_CountdownForDeletionDuration`](#maxtameddinos_softtamelimit_countdownfordeletionduration) | int = 604800 | ↑ time before over-limit tames are deleted |
| [`PersonalTamedDinosSaddleStructureCost`](#personaltameddinossaddlestructurecost) | int = 0 | ↑ tame-limit cost of saddle structures |
| [`TamingSpeedMultiplier`](#tamingspeedmultiplier) | float = 1 | ↑ taming speed |

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Type = default | Effect |
|---|---|---|
| [`bAllowUnclaimDinos`](#ballowunclaimdinos) | bool = True | Unclaim dinos allowed |
| [`DestroyTamesOverLevelClamp`](#destroytamesoverlevelclamp) | int = 0 | ↑ destroy tames over level clamp |
| [`bDisableDefaultDinoTaming`](#bdisabledefaultdinotaming) | bool = False | Default dino taming off |
| [`bDisableDinoTaming`](#bdisabledinotaming) | bool = False | Dino taming off |
| [`bForceExploitedTameDeletion`](#bforceexploitedtamedeletion) (also GUS) | bool = False | Exploited tame deletion forced |
| [`PassiveTameIntervalMultiplier`](#passivetameintervalmultiplier) | float = 1 | ↑ time between feedings |
| [`PreventDinoTameClassNames`](#preventdinotameclassnames) | list of names = (empty): One creature class name per line, for example `PreventDinoTameClassNames="Rex_Character_BP_C"`: creatures of that class cannot be tamed. |  |
| [`PreventDisableDefaultDinoTameClassNames`](#preventdisabledefaultdinotameclassnames) | list of names = (empty): One creature class name per line, for example `PreventDisableDefaultDinoTameClassNames="Rex_Character_BP_C"`. |  |
| [`bUseTameLimitForStructuresOnly`](#busetamelimitforstructuresonly) | bool = False | Use tame limit for structures only |

## Key details

### `bCheckSoftTameLimitOnTick`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: check soft tame limit on tick
- False: Off
- Note: When on, the soft tame limit is checked continuously instead of only through the deletion countdown.

### `CheckSoftTameLimitOnTick`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: check soft tame limit on tick
- False: Off
- Note: When on, the soft tame limit is checked continuously instead of only through the deletion countdown.

### `DestroyTamesOverTheSoftTameLimit`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: On: destroy tames over the soft tame limit
- False: Off
- Note: When on, the soft tame-limit deletion countdown runs (tames over MaxTamedDinos_SoftTameLimit get destroyed).

### `bEnableServerDestroyTamesAboveSoftTameLimit`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ○
- True: Server destroy tames above soft tame limit on
- False: Server destroy tames above soft tame limit off

### `ForceExploitedTameDeletion`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Exploited tame deletion forced
- False: Not forced
- Note: When on, tames flagged as exploited are deleted.

### `MaxPersonalTamedDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 250
- Confirmed: ✔
- Raising changes: ↑ personal tame cap
- Raised: More tames per tribe
- Lowered: Fewer tames per tribe; 0 = no limit
- Note: 0 = no limit; otherwise per-tribe personal tame cap.

### `MaxTamedDinos`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 5000 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ server tame cap
- Raised: More tames allowed server-wide
- Lowered: Fewer tames allowed
- Note: Server-wide tame cap.

### `MaxTamedDinos_SoftTameLimit`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 5000 (written by ARK)
- Confirmed: ✔ lim
- Raising changes: ↑ max tamed dinos soft tame limit
- Raised: Higher limit
- Lowered: Lower limit

### `MaxTamedDinos_SoftTameLimit_CountdownForDeletionDuration`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 604800 (written by ARK)
- Confirmed: ✔
- Raising changes: ↑ time before over-limit tames are deleted
- Raised: Over-limit tames are deleted later
- Lowered: Deleted sooner
- Note: Seconds before tames over the soft limit are deleted.

### `PersonalTamedDinosSaddleStructureCost`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: int = 0
- Confirmed: ✔
- Raising changes: ↑ tame-limit cost of saddle structures
- Raised: Saddle structures use more of the personal tame limit
- Lowered: Use less; 0 = free
- Note: Structures on a saddle count toward the personal tame limit at this cost.

### `TamingSpeedMultiplier`

GameUserSettings.ini `[ServerSettings]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ taming speed
- Raised: Faster taming
- Lowered: Slower taming

### `bAllowUnclaimDinos`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = True
- Confirmed: ✔
- True: Unclaim dinos allowed
- False: Unclaim dinos not allowed
- Note: Off = creatures cannot be unclaimed.

### `DestroyTamesOverLevelClamp`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: int = 0
- Confirmed: ✔ lim
- Raising changes: ↑ destroy tames over level clamp
- Raised: Higher limit
- Lowered: Lower limit

### `bDisableDefaultDinoTaming`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Default dino taming off
- False: Default dino taming on
- Note: When on, normal taming is disabled for every creature class except those in PreventDisableDefaultDinoTameClassNames.

### `bDisableDinoTaming`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Dino taming off
- False: Dino taming on
- Note: When on, creatures gain no taming progress: no taming.

### `bForceExploitedTameDeletion`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`; also read from GUS `[ServerSettings]`, where the GUS value wins.

- Type = default: bool = False
- Confirmed: ✔
- True: Exploited tame deletion forced
- False: Not forced
- Note: When on, tames flagged as exploited are deleted.

### `PassiveTameIntervalMultiplier`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: float = 1
- Confirmed: ✔ ×
- Raising changes: ↑ time between feedings
- Raised: Passive tames need feeding less often (slower tame)
- Lowered: Feedings come sooner (faster tame)

### `PreventDinoTameClassNames`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of names = (empty): One creature class name per line, for example `PreventDinoTameClassNames="Rex_Character_BP_C"`: creatures of that class cannot be tamed.

### `PreventDisableDefaultDinoTameClassNames`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: list of names = (empty): One creature class name per line, for example `PreventDisableDefaultDinoTameClassNames="Rex_Character_BP_C"`.

### `bUseTameLimitForStructuresOnly`

Game.ini `[/Script/ShooterGame.ShooterGameMode]`.

- Type = default: bool = False
- Confirmed: ✔
- True: Use tame limit for structures only
- False: Don't use tame limit for structures only
- Note: When on, the personal tame limit (MaxPersonalTamedDinos) no longer counts tames; only saddle structures count, at PersonalTamedDinosSaddleStructureCost each.
