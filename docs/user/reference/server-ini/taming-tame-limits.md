# Taming & tame limits

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `bCheckSoftTameLimitOnTick` † | ✔ | bool = False |  | switch | On: check soft tame limit on tick | Off |
| `CheckSoftTameLimitOnTick` † | ✔ | bool = False |  | switch | On: check soft tame limit on tick | Off |
| `DestroyTamesOverTheSoftTameLimit` † | ✔ | bool = False |  | switch | On: destroy tames over the soft tame limit | Off |
| `bEnableServerDestroyTamesAboveSoftTameLimit` | ○ | bool = False |  | switch | Server destroy tames above soft tame limit on | Server destroy tames above soft tame limit off |
| `ForceExploitedTameDeletion` † | ✔ | bool = False |  | switch | Exploited tame deletion forced | Not forced |
| `MaxPersonalTamedDinos` † | ✔ | int = 250 |  | ↑ personal tame cap | More tames per tribe | Fewer tames per tribe; 0 = no limit |
| `MaxTamedDinos` † | ✔ | float = 5000 | yes | ↑ server tame cap | More tames allowed server-wide | Fewer tames allowed |
| `MaxTamedDinos_SoftTameLimit` | ✔ lim | int = 5000 | yes | ↑ max tamed dinos soft tame limit | Higher limit | Lower limit |
| `MaxTamedDinos_SoftTameLimit_CountdownForDeletionDuration` † | ✔ | int = 604800 | yes | ↑ time before over-limit tames are deleted | Over-limit tames are deleted later | Deleted sooner |
| `PersonalTamedDinosSaddleStructureCost` † | ✔ | int = 0 |  | ↑ tame-limit cost of saddle structures | Saddle structures use more of the personal tame limit | Use less; 0 = free |
| `TamingSpeedMultiplier` | ✔ × | float = 1 |  | ↑ taming speed | Faster taming | Slower taming |

Notes:

- `bCheckSoftTameLimitOnTick`: When on, the soft tame limit is checked continuously instead of only through the deletion countdown.
- `CheckSoftTameLimitOnTick`: When on, the soft tame limit is checked continuously instead of only through the deletion countdown.
- `DestroyTamesOverTheSoftTameLimit`: When on, the soft tame-limit deletion countdown runs (tames over MaxTamedDinos_SoftTameLimit get destroyed).
- `ForceExploitedTameDeletion`: When on, tames flagged as exploited are deleted.
- `MaxPersonalTamedDinos`: 0 = no limit; otherwise per-tribe personal tame cap.
- `MaxTamedDinos`: Server-wide tame cap.
- `MaxTamedDinos_SoftTameLimit_CountdownForDeletionDuration`: Seconds before tames over the soft limit are deleted.
- `PersonalTamedDinosSaddleStructureCost`: Structures on a saddle count toward the personal tame limit at this cost.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowUnclaimDinos` † | ✔ | bool = True | switch | Unclaim dinos allowed | Unclaim dinos not allowed |
| `DestroyTamesOverLevelClamp` | ✔ lim | int = 0 | ↑ destroy tames over level clamp | Higher limit | Lower limit |
| `bDisableDefaultDinoTaming` † | ✔ | bool = False | switch | Default dino taming off | Default dino taming on |
| `bDisableDinoTaming` † | ✔ | bool = False | switch | Dino taming off | Dino taming on |
| `bForceExploitedTameDeletion` (also GUS) † | ✔ | bool = False | switch | Exploited tame deletion forced | Not forced |
| `PassiveTameIntervalMultiplier` | ✔ × | float = 1 | ↑ time between feedings | Passive tames need feeding less often (slower tame) | Feedings come sooner (faster tame) |
| `PreventDinoTameClassNames` |  | list of names = (empty): One creature class name per line, for example `PreventDinoTameClassNames="Rex_Character_BP_C"`: creatures of that class cannot be tamed. |  |  |  |
| `PreventDisableDefaultDinoTameClassNames` |  | list of names = (empty): One creature class name per line, for example `PreventDisableDefaultDinoTameClassNames="Rex_Character_BP_C"`. |  |  |  |
| `bUseTameLimitForStructuresOnly` † | ✔ | bool = False | switch | Use tame limit for structures only | Don't use tame limit for structures only |

Notes:

- `bAllowUnclaimDinos`: Off = creatures cannot be unclaimed.
- `bDisableDefaultDinoTaming`: When on, normal taming is disabled for every creature class except those in PreventDisableDefaultDinoTameClassNames.
- `bDisableDinoTaming`: When on, creatures gain no taming progress: no taming.
- `bForceExploitedTameDeletion`: When on, tames flagged as exploited are deleted.
- `bUseTameLimitForStructuresOnly`: When on, the personal tame limit (MaxPersonalTamedDinos) no longer counts tames; only saddle structures count, at PersonalTamedDinosSaddleStructureCost each.
