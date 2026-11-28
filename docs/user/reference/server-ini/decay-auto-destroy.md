# Decay & auto-destroy

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AutoDestroyDecayedDinos` † | ✔ | bool = False |  | switch | On: auto destroy decayed dinos | Off |
| `AutoDestroyOldStructuresMultiplier` † | ✔ | float = 0 |  | ↑ time before auto-destroy | Old structures are destroyed later | Destroyed sooner |
| `DisableBurrowDecayTimers` † | ✔ | bool = False |  | switch | Burrow decay timers off | Burrow decay timers on |
| `FastDecayUnsnappedCoreStructures` † | ✔ | bool = False |  | switch | On: fast decay unsnapped core structures | Off |
| `OnlyAutoDestroyCoreStructures` † | ✔ | bool = False |  | switch | Only auto destroy core structures | Not restricted |
| `OnlyDecayUnsnappedCoreStructures` † | ✔ | bool = False |  | switch | Only decay unsnapped core structures | Not restricted |
| `PreventPlannedStructureDecayReset` † | ✗ | bool = False |  | switch | Planned structure decay reset blocked | Planned structure decay reset allowed |

Notes:

- `AutoDestroyDecayedDinos`: When on, creatures that have decayed (claimable) are destroyed automatically.
- `AutoDestroyOldStructuresMultiplier`: Used only if > 0 (otherwise default); scales the auto-destroy period.
- `DisableBurrowDecayTimers`: Jackalope burrow structures: when on, their decay timers are skipped.
- `FastDecayUnsnappedCoreStructures`: When on, unsnapped core structures decay after FastDecayInterval.
- `OnlyAutoDestroyCoreStructures`: When on, auto-destroy only targets core structures (foundations, pillars).
- `OnlyDecayUnsnappedCoreStructures`: When on, only unsnapped core structures (foundations, pillars) auto-decay.
- `PreventPlannedStructureDecayReset`: Load not confirmed.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `CropDecaySpeedMultiplier` | ✔ × | float = 1 | ↑ crop decay speed | Crops rot faster | Crops rot slower |
| `bDisableBurrowDecayTimers` (also GUS) † | ✔ | bool = False | switch | Burrow decay timers off | Burrow decay timers on |
| `bDisableDinoDecayClaiming` † | ✔ | bool = False | switch | Dino decay claiming off | Dino decay claiming on |
| `FastDecayInterval` † | ✔ | float = 43200 | ↑ fast decay interval | Longer | Shorter |

Notes:

- `bDisableBurrowDecayTimers`: Jackalope burrow structures: when on, their decay timers are skipped.
- `bDisableDinoDecayClaiming`: When on, decayed creatures can't be claimed.
- `FastDecayInterval`: Seconds; decay time becomes min(this, normal decay) for fast-decaying structures.
