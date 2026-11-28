# PvP / PvE rules

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowCaveBuildingPvE` † | ✔ | bool = False |  | switch | PvE: building in caves allowed | PvE: cave building refused |
| `AllowCaveBuildingPvP` † | ✔ | bool = True |  | switch | PvP: building in caves allowed | PvP: cave building refused |
| `AllowFlyerCarryPvE` † | ✔ | bool = False |  | switch | Flyer carry PvE allowed | Flyer carry PvE not allowed |
| `AllowRaidDinoFeeding` † | ✔ | bool = False |  | switch | Raid dino feeding allowed | Raid dino feeding not allowed |
| `AllowTeslaCoilCaveBuildingPVP` † | ✔ | bool = False |  | switch | Tesla coil cave building PvP allowed | Tesla coil cave building PvP not allowed |
| `DisableDinoDecayPvE` † | ✔ | bool = False |  | switch | PvE: tames never auto-decay | PvE: tames auto-decay |
| `DisablePvEGamma` | ✗ | bool = False |  | switch | PvE gamma off | PvE gamma on |
| `DisableStructureDecayPvE` † | ✔ | bool = False |  | switch | PvE: structures never auto-decay | PvE: structures auto-decay |
| `EnablePvPGamma` | ✗ | bool = False |  | switch | PvP gamma on | PvP gamma off |
| `IgnorePVPMountedWeaponryRestrictions` † | ◐ | bool = False |  | switch | On: ignore PvP mounted weaponry restrictions | Off |
| `PreventOfflinePvP` | ✗ | bool = False |  | switch | Offline PvP blocked | Offline PvP allowed |
| `PreventOfflinePvPInterval` | ✗ | float = 0 |  | ↑ prevent offline PvP interval | Longer | Shorter |
| `PvEAllowStructuresAtSupplyDrops` | ✗ | bool = False |  | switch | On: PvE allow structures at supply drops | Off |
| `PvEDinoDecayPeriodMultiplier` † | ✔ | float = 1 | yes | ↑ time before decay | Tames take longer to auto-decay | Tames decay sooner |
| `PvEStructureDecayPeriodMultiplier` † | ✔ | float = 1 |  | ↑ time before decay | Structures take longer to auto-decay | Structures decay sooner |
| `PvPDinoDecay` † | ✔ | bool = False |  | switch | PvP: tames auto-decay | PvP: no tame decay |
| `PvPStructureDecay` † | ✔ | bool = False |  | switch | PvP: structures auto-decay | PvP: no structure decay |
| `RaidDinoCharacterFoodDrainMultiplier` † | ✔ | float = 1 | yes | ↑ drain rate | Drains faster | Drains slower |
| `ServerHardcore` † | ✔ | bool = False |  | switch | Hardcore: death resets the survivor | Normal respawn |
| `ServerPVE` † | ✔ | bool = False |  | switch | PvE server | PvP server |

Notes:

- `AllowCaveBuildingPvE`: PvE servers: when off, structures can't be placed inside caves.
- `AllowCaveBuildingPvP`: PvP servers: when off, structures can't be placed inside caves.
- `AllowFlyerCarryPvE`: When on, flyers may pick up tribe-owned targets on PvE.
- `AllowRaidDinoFeeding`: Titanosaur / its inventory and Sweet Veggie Cake: when on, raid creatures can be fed.
- `AllowTeslaCoilCaveBuildingPVP`: When off, refused in caves on PvP.
- `DisableDinoDecayPvE`: PvE only: when on, creature decay timers are reset, so tames never auto-decay.
- `DisableStructureDecayPvE`: PvE only: when on, structure decay timers are reset, so structures never auto-decay.
- `IgnorePVPMountedWeaponryRestrictions`: On = PvP mounted-weapon restrictions ignored.
- `PvEDinoDecayPeriodMultiplier`: Creature decay period × this.
- `PvEStructureDecayPeriodMultiplier`: Structure decay period × this.
- `PvPDinoDecay`: PvP only: tames auto-decay only when this is on.
- `PvPStructureDecay`: PvP only: structures auto-decay only when this is on.
- `RaidDinoCharacterFoodDrainMultiplier`: Food drain of raid creatures x this.
- `ServerHardcore`: When on, hardcore death handling runs.
- `ServerPVE`: When on, damage between different tribes/players is blocked (PvE).

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowTeslaCoilCaveBuildingPVP` (also GUS) † | ✔ | bool = False | switch | Tesla coil cave building PvP allowed | Tesla coil cave building PvP not allowed |
| `AutoPvEStartTimeSeconds` | ✔ lim | float = 0 | ↑ auto PvE start time seconds | Longer | Shorter |
| `AutoPvEStopTimeSeconds` | ✔ lim | float = 0 | ↑ auto PvE stop time seconds | Longer | Shorter |
| `bAutoPvETimer` † | ✔ | bool = False | switch | On: auto PvE timer | Off |
| `bAutoPvEUseSystemTime` † | ✔ | bool = False | switch | On: auto PvE use system time | Off |
| `bDisableFriendlyFire` † | ✔ | bool = False | switch | Friendly fire off | Friendly fire on |
| `bDisableRailgunPVP` † | ✔ | bool = False | switch | Railgun PvP off | Railgun PvP on |
| `DisableRailgunPVP` † | ✔ | bool = False | switch | Railgun PvP off | Railgun PvP on |
| `bIncreasePvPRespawnInterval` † | ✔ | bool = True | switch | On: increase PvP respawn interval | Off |
| `IncreasePvPRespawnIntervalBaseAmount` † | ✔ | float = 60 | ↑ first PvP respawn penalty | Longer first respawn penalty | Shorter |
| `IncreasePvPRespawnIntervalCheckPeriod` | ✔ lim | float = 300 | ↑ increase PvP respawn interval check period | Longer | Shorter |
| `IncreasePvPRespawnIntervalMultiplier` | ✔ × | float = 2 | ↑ penalty growth | Respawn penalty grows faster with repeat deaths | Grows slower |
| `MaxAllowedRespawnInterval` † | ✔ | float = 1800 | ↑ respawn penalty cap | Longer maximum respawn delay | Shorter |
| `PreventOfflinePvPConnectionInvincibleInterval` | ✗ | float = 5 | ↑ prevent offline PvP connection invincible interval | Longer | Shorter |
| `bPvEAllowTribeWar` † | ✔ | bool = True | switch | On: PvE allow tribe war | Off |
| `bPvEAllowTribeWarCancel` | ✗ | bool = False | switch | On: PvE allow tribe war cancel | Off |
| `bPvEDisableFriendlyFire` † | ✔ | bool = False | switch | On: PvE disable friendly fire | Off |
| `PvPZoneStructureDamageMultiplier` † | ✔ | float = 6 | ↑ damage dealt | More damage | Less damage |

Notes:

- `bAllowTeslaCoilCaveBuildingPVP`: When off, refused in caves on PvP.
- `bAutoPvETimer`: When on, the server switches between PvE and PvP by time of day (in-game, or real time with bAutoPvEUseSystemTime), using AutoPvEStartTimeSeconds and AutoPvEStopTimeSeconds.
- `bAutoPvEUseSystemTime`: When on, the auto-PvE window uses the server's real clock; off = in-game time.
- `bDisableFriendlyFire`: When on, friendly fire is blocked.
- `bDisableRailgunPVP`: When on, it can't fire on PvP.
- `DisableRailgunPVP`: When on, it can't fire on PvP.
- `bIncreasePvPRespawnInterval`: Switches on the PvP respawn penalty that IncreasePvPRespawnInterval* configure.
- `IncreasePvPRespawnIntervalBaseAmount`: First PvP respawn penalty (seconds); later ones scale by IncreasePvPRespawnIntervalMultiplier, capped at MaxAllowedRespawnInterval.
- `MaxAllowedRespawnInterval`: Cap on the PvP respawn delay (seconds).
- `bPvEAllowTribeWar`: Off = no tribe wars on PvE servers.
- `bPvEDisableFriendlyFire`: When on, members of the same tribe deal no damage to each other (PvE).
- `PvPZoneStructureDamageMultiplier`: If > 0, damage to structures in PvP zones x this.
