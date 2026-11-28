# Decay & auto-destroy

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AutoDestroyDecayedDinos` [†](#note-gus-autodestroydecayeddinos) | ✔ | bool = False |  | switch | On: auto destroy decayed dinos | Off |
| `AutoDestroyOldStructuresMultiplier` [†](#note-gus-autodestroyoldstructuresmultiplier) | ✔ | float = 0 |  | ↑ time before auto-destroy | Old structures are destroyed later | Destroyed sooner |
| `DisableBurrowDecayTimers` [†](#note-gus-disableburrowdecaytimers) | ✔ | bool = False |  | switch | Burrow decay timers off | Burrow decay timers on |
| `FastDecayUnsnappedCoreStructures` [†](#note-gus-fastdecayunsnappedcorestructures) | ✔ | bool = False |  | switch | On: fast decay unsnapped core structures | Off |
| `OnlyAutoDestroyCoreStructures` [†](#note-gus-onlyautodestroycorestructures) | ✔ | bool = False |  | switch | Only auto destroy core structures | Not restricted |
| `OnlyDecayUnsnappedCoreStructures` [†](#note-gus-onlydecayunsnappedcorestructures) | ✔ | bool = False |  | switch | Only decay unsnapped core structures | Not restricted |
| `PreventPlannedStructureDecayReset` [†](#note-gus-preventplannedstructuredecayreset) | ✗ | bool = False |  | switch | Planned structure decay reset blocked | Planned structure decay reset allowed |

Notes:

- <a id="note-gus-autodestroydecayeddinos"></a>`AutoDestroyDecayedDinos`: When on, creatures that have decayed (claimable) are destroyed automatically.
- <a id="note-gus-autodestroyoldstructuresmultiplier"></a>`AutoDestroyOldStructuresMultiplier`: Used only if > 0 (otherwise default); scales the auto-destroy period.
- <a id="note-gus-disableburrowdecaytimers"></a>`DisableBurrowDecayTimers`: Jackalope burrow structures: when on, their decay timers are skipped.
- <a id="note-gus-fastdecayunsnappedcorestructures"></a>`FastDecayUnsnappedCoreStructures`: When on, unsnapped core structures decay after FastDecayInterval.
- <a id="note-gus-onlyautodestroycorestructures"></a>`OnlyAutoDestroyCoreStructures`: When on, auto-destroy only targets core structures (foundations, pillars).
- <a id="note-gus-onlydecayunsnappedcorestructures"></a>`OnlyDecayUnsnappedCoreStructures`: When on, only unsnapped core structures (foundations, pillars) auto-decay.
- <a id="note-gus-preventplannedstructuredecayreset"></a>`PreventPlannedStructureDecayReset`: Load not confirmed.

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `CropDecaySpeedMultiplier` | ✔ × | float = 1 | ↑ crop decay speed | Crops rot faster | Crops rot slower |
| `bDisableBurrowDecayTimers` (also GUS) [†](#note-game-bdisableburrowdecaytimers) | ✔ | bool = False | switch | Burrow decay timers off | Burrow decay timers on |
| `bDisableDinoDecayClaiming` [†](#note-game-bdisabledinodecayclaiming) | ✔ | bool = False | switch | Dino decay claiming off | Dino decay claiming on |
| `FastDecayInterval` [†](#note-game-fastdecayinterval) | ✔ | float = 43200 | ↑ fast decay interval | Longer | Shorter |

Notes:

- <a id="note-game-bdisableburrowdecaytimers"></a>`bDisableBurrowDecayTimers`: Jackalope burrow structures: when on, their decay timers are skipped.
- <a id="note-game-bdisabledinodecayclaiming"></a>`bDisableDinoDecayClaiming`: When on, decayed creatures can't be claimed.
- <a id="note-game-fastdecayinterval"></a>`FastDecayInterval`: Seconds; decay time becomes min(this, normal decay) for fast-decaying structures.
