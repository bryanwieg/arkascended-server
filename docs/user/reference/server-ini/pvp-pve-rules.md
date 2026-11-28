# PvP / PvE rules

Applies to server version 98.9 (Steam build 26749470). How to read the tables: [Server INI settings](README.md#reading-this-reference).

**GameUserSettings.ini `[ServerSettings]`**

| Key | Conf. | Type = default | Written | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|---|
| `AllowCaveBuildingPvE` [†](#note-gus-allowcavebuildingpve) | ✔ | bool = False |  | switch | PvE: building in caves allowed | PvE: cave building refused |
| `AllowCaveBuildingPvP` [†](#note-gus-allowcavebuildingpvp) | ✔ | bool = True |  | switch | PvP: building in caves allowed | PvP: cave building refused |
| `AllowFlyerCarryPvE` [†](#note-gus-allowflyercarrypve) | ✔ | bool = False |  | switch | Flyer carry PvE allowed | Flyer carry PvE not allowed |
| `AllowRaidDinoFeeding` [†](#note-gus-allowraiddinofeeding) | ✔ | bool = False |  | switch | Raid dino feeding allowed | Raid dino feeding not allowed |
| `AllowTeslaCoilCaveBuildingPVP` [†](#note-gus-allowteslacoilcavebuildingpvp) | ✔ | bool = False |  | switch | Tesla coil cave building PvP allowed | Tesla coil cave building PvP not allowed |
| `DisableDinoDecayPvE` [†](#note-gus-disabledinodecaypve) | ✔ | bool = False |  | switch | PvE: tames never auto-decay | PvE: tames auto-decay |
| `DisablePvEGamma` | ✗ | bool = False |  | switch | PvE gamma off | PvE gamma on |
| `DisableStructureDecayPvE` [†](#note-gus-disablestructuredecaypve) | ✔ | bool = False |  | switch | PvE: structures never auto-decay | PvE: structures auto-decay |
| `EnablePvPGamma` | ✗ | bool = False |  | switch | PvP gamma on | PvP gamma off |
| `IgnorePVPMountedWeaponryRestrictions` [†](#note-gus-ignorepvpmountedweaponryrestrictions) | ◐ | bool = False |  | switch | On: ignore PvP mounted weaponry restrictions | Off |
| `PreventOfflinePvP` | ✗ | bool = False |  | switch | Offline PvP blocked | Offline PvP allowed |
| `PreventOfflinePvPInterval` | ✗ | float = 0 |  | ↑ prevent offline PvP interval | Longer | Shorter |
| `PvEAllowStructuresAtSupplyDrops` | ✗ | bool = False |  | switch | On: PvE allow structures at supply drops | Off |
| `PvEDinoDecayPeriodMultiplier` [†](#note-gus-pvedinodecayperiodmultiplier) | ✔ | float = 1 | yes | ↑ time before decay | Tames take longer to auto-decay | Tames decay sooner |
| `PvEStructureDecayPeriodMultiplier` [†](#note-gus-pvestructuredecayperiodmultiplier) | ✔ | float = 1 |  | ↑ time before decay | Structures take longer to auto-decay | Structures decay sooner |
| `PvPDinoDecay` [†](#note-gus-pvpdinodecay) | ✔ | bool = False |  | switch | PvP: tames auto-decay | PvP: no tame decay |
| `PvPStructureDecay` [†](#note-gus-pvpstructuredecay) | ✔ | bool = False |  | switch | PvP: structures auto-decay | PvP: no structure decay |
| `RaidDinoCharacterFoodDrainMultiplier` [†](#note-gus-raiddinocharacterfooddrainmultiplier) | ✔ | float = 1 | yes | ↑ drain rate | Drains faster | Drains slower |
| `ServerHardcore` [†](#note-gus-serverhardcore) | ✔ | bool = False |  | switch | Hardcore: death resets the survivor | Normal respawn |
| `ServerPVE` [†](#note-gus-serverpve) | ✔ | bool = False |  | switch | PvE server | PvP server |

Notes:

- <a id="note-gus-allowcavebuildingpve"></a>`AllowCaveBuildingPvE`: PvE servers: when off, structures can't be placed inside caves.
- <a id="note-gus-allowcavebuildingpvp"></a>`AllowCaveBuildingPvP`: PvP servers: when off, structures can't be placed inside caves.
- <a id="note-gus-allowflyercarrypve"></a>`AllowFlyerCarryPvE`: When on, flyers may pick up tribe-owned targets on PvE.
- <a id="note-gus-allowraiddinofeeding"></a>`AllowRaidDinoFeeding`: Titanosaur / its inventory and Sweet Veggie Cake: when on, raid creatures can be fed.
- <a id="note-gus-allowteslacoilcavebuildingpvp"></a>`AllowTeslaCoilCaveBuildingPVP`: When off, refused in caves on PvP.
- <a id="note-gus-disabledinodecaypve"></a>`DisableDinoDecayPvE`: PvE only: when on, creature decay timers are reset, so tames never auto-decay.
- <a id="note-gus-disablestructuredecaypve"></a>`DisableStructureDecayPvE`: PvE only: when on, structure decay timers are reset, so structures never auto-decay.
- <a id="note-gus-ignorepvpmountedweaponryrestrictions"></a>`IgnorePVPMountedWeaponryRestrictions`: On = PvP mounted-weapon restrictions ignored.
- <a id="note-gus-pvedinodecayperiodmultiplier"></a>`PvEDinoDecayPeriodMultiplier`: Creature decay period × this.
- <a id="note-gus-pvestructuredecayperiodmultiplier"></a>`PvEStructureDecayPeriodMultiplier`: Structure decay period × this.
- <a id="note-gus-pvpdinodecay"></a>`PvPDinoDecay`: PvP only: tames auto-decay only when this is on.
- <a id="note-gus-pvpstructuredecay"></a>`PvPStructureDecay`: PvP only: structures auto-decay only when this is on.
- <a id="note-gus-raiddinocharacterfooddrainmultiplier"></a>`RaidDinoCharacterFoodDrainMultiplier`: Food drain of raid creatures x this.
- <a id="note-gus-serverhardcore"></a>`ServerHardcore`: When on, hardcore death handling runs.
- <a id="note-gus-serverpve"></a>`ServerPVE`: When on, damage between different tribes/players is blocked (PvE).

**Game.ini `[/Script/ShooterGame.ShooterGameMode]`**

| Key | Conf. | Type = default | Raising changes | Raised / True | Lowered / False |
|---|---|---|---|---|---|
| `bAllowTeslaCoilCaveBuildingPVP` (also GUS) [†](#note-game-ballowteslacoilcavebuildingpvp) | ✔ | bool = False | switch | Tesla coil cave building PvP allowed | Tesla coil cave building PvP not allowed |
| `AutoPvEStartTimeSeconds` | ✔ lim | float = 0 | ↑ auto PvE start time seconds | Longer | Shorter |
| `AutoPvEStopTimeSeconds` | ✔ lim | float = 0 | ↑ auto PvE stop time seconds | Longer | Shorter |
| `bAutoPvETimer` [†](#note-game-bautopvetimer) | ✔ | bool = False | switch | On: auto PvE timer | Off |
| `bAutoPvEUseSystemTime` [†](#note-game-bautopveusesystemtime) | ✔ | bool = False | switch | On: auto PvE use system time | Off |
| `bDisableFriendlyFire` [†](#note-game-bdisablefriendlyfire) | ✔ | bool = False | switch | Friendly fire off | Friendly fire on |
| `bDisableRailgunPVP` [†](#note-game-bdisablerailgunpvp) | ✔ | bool = False | switch | Railgun PvP off | Railgun PvP on |
| `DisableRailgunPVP` [†](#note-game-disablerailgunpvp) | ✔ | bool = False | switch | Railgun PvP off | Railgun PvP on |
| `bIncreasePvPRespawnInterval` [†](#note-game-bincreasepvprespawninterval) | ✔ | bool = True | switch | On: increase PvP respawn interval | Off |
| `IncreasePvPRespawnIntervalBaseAmount` [†](#note-game-increasepvprespawnintervalbaseamount) | ✔ | float = 60 | ↑ first PvP respawn penalty | Longer first respawn penalty | Shorter |
| `IncreasePvPRespawnIntervalCheckPeriod` | ✔ lim | float = 300 | ↑ increase PvP respawn interval check period | Longer | Shorter |
| `IncreasePvPRespawnIntervalMultiplier` | ✔ × | float = 2 | ↑ penalty growth | Respawn penalty grows faster with repeat deaths | Grows slower |
| `MaxAllowedRespawnInterval` [†](#note-game-maxallowedrespawninterval) | ✔ | float = 1800 | ↑ respawn penalty cap | Longer maximum respawn delay | Shorter |
| `PreventOfflinePvPConnectionInvincibleInterval` | ✗ | float = 5 | ↑ prevent offline PvP connection invincible interval | Longer | Shorter |
| `bPvEAllowTribeWar` [†](#note-game-bpveallowtribewar) | ✔ | bool = True | switch | On: PvE allow tribe war | Off |
| `bPvEAllowTribeWarCancel` | ✗ | bool = False | switch | On: PvE allow tribe war cancel | Off |
| `bPvEDisableFriendlyFire` [†](#note-game-bpvedisablefriendlyfire) | ✔ | bool = False | switch | On: PvE disable friendly fire | Off |
| `PvPZoneStructureDamageMultiplier` [†](#note-game-pvpzonestructuredamagemultiplier) | ✔ | float = 6 | ↑ damage dealt | More damage | Less damage |

Notes:

- <a id="note-game-ballowteslacoilcavebuildingpvp"></a>`bAllowTeslaCoilCaveBuildingPVP`: When off, refused in caves on PvP.
- <a id="note-game-bautopvetimer"></a>`bAutoPvETimer`: When on, the server switches between PvE and PvP by time of day (in-game, or real time with bAutoPvEUseSystemTime), using AutoPvEStartTimeSeconds and AutoPvEStopTimeSeconds.
- <a id="note-game-bautopveusesystemtime"></a>`bAutoPvEUseSystemTime`: When on, the auto-PvE window uses the server's real clock; off = in-game time.
- <a id="note-game-bdisablefriendlyfire"></a>`bDisableFriendlyFire`: When on, friendly fire is blocked.
- <a id="note-game-bdisablerailgunpvp"></a>`bDisableRailgunPVP`: When on, it can't fire on PvP.
- <a id="note-game-disablerailgunpvp"></a>`DisableRailgunPVP`: When on, it can't fire on PvP.
- <a id="note-game-bincreasepvprespawninterval"></a>`bIncreasePvPRespawnInterval`: Switches on the PvP respawn penalty that IncreasePvPRespawnInterval* configure.
- <a id="note-game-increasepvprespawnintervalbaseamount"></a>`IncreasePvPRespawnIntervalBaseAmount`: First PvP respawn penalty (seconds); later ones scale by IncreasePvPRespawnIntervalMultiplier, capped at MaxAllowedRespawnInterval.
- <a id="note-game-maxallowedrespawninterval"></a>`MaxAllowedRespawnInterval`: Cap on the PvP respawn delay (seconds).
- <a id="note-game-bpveallowtribewar"></a>`bPvEAllowTribeWar`: Off = no tribe wars on PvE servers.
- <a id="note-game-bpvedisablefriendlyfire"></a>`bPvEDisableFriendlyFire`: When on, members of the same tribe deal no damage to each other (PvE).
- <a id="note-game-pvpzonestructuredamagemultiplier"></a>`PvPZoneStructureDamageMultiplier`: If > 0, damage to structures in PvP zones x this.
